package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// TestTenantIssuerFiscalDataAfter0029 proves 0029 does what S3 asks: the issuer's fiscal data
// lives on the practice, and it is all or nothing — four NULLs before the practice decides to
// invoice electronically, four values after, never two of them. Each column also refuses what
// the organism would refuse, so the failure happens here and not at the point of sale.
//
// It runs on a throwaway database and freezes the schema at 29: later migrations must not change
// what this proves.
func TestTenantIssuerFiscalDataAfter0029(t *testing.T) {
	ownerDSN := os.Getenv("TEST_DATABASE_URL")
	appDSN := os.Getenv("TEST_APP_DATABASE_URL")
	if ownerDSN == "" || appDSN == "" {
		t.Skip("set TEST_DATABASE_URL and TEST_APP_DATABASE_URL to run the issuer fiscal migration tests")
	}

	ctx := context.Background()
	tempOwnerDSN, _ := newScratchDatabase(t, ctx, ownerDSN, appDSN)
	migrateUpTo(t, tempOwnerDSN, 29)
	seedTenants(t, ctx, tempOwnerDSN)

	if got := gooseVersion(t, tempOwnerDSN); got != 29 {
		t.Fatalf("after up: goose version = %d, want 29", got)
	}

	owner, err := pgx.Connect(ctx, tempOwnerDSN)
	if err != nil {
		t.Fatalf("cannot connect as the owner: %v", err)
	}
	defer func() { _ = owner.Close(ctx) }()

	// refuse runs a statement that must fail, and names the constraint the failure must come
	// from: a 23514 for a CHECK, a 23503 for the catalog reference.
	refuse := func(t *testing.T, sqlState, constraint, query string, args ...any) {
		t.Helper()

		_, err := owner.Exec(ctx, query, args...)

		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) {
			t.Fatalf("error = %v, want SQLSTATE %s on %s", err, sqlState, constraint)
		}
		if pgErr.Code != sqlState {
			t.Fatalf("SQLSTATE = %s (%s), want %s", pgErr.Code, pgErr.ConstraintName, sqlState)
		}
		if pgErr.ConstraintName != constraint {
			t.Fatalf("constraint = %q, want %q", pgErr.ConstraintName, constraint)
		}
	}

	t.Run("a practice that never invoiced has no fiscal block", func(t *testing.T) {
		var cuit, condition *string
		var point, start *int32

		if err := owner.QueryRow(ctx,
			`SELECT cuit, punto_venta, fiscal_condition, inicio_actividades FROM tenants WHERE id = $1`,
			scratchTenantA,
		).Scan(&cuit, &point, &condition, &start); err != nil {
			t.Fatalf("cannot read the fiscal block: %v", err)
		}

		if cuit != nil || point != nil || condition != nil || start != nil {
			t.Fatalf("fiscal block = (%v, %v, %v, %v), want four NULLs",
				cuit, point, condition, start)
		}
	})

	t.Run("half a fiscal block is refused", func(t *testing.T) {
		refuse(t, "23514", "tenants_fiscal_complete",
			`UPDATE tenants SET cuit = '20111111112' WHERE id = $1`, scratchTenantA)
	})

	t.Run("a CUIT that is not eleven digits is refused", func(t *testing.T) {
		refuse(t, "23514", "tenants_cuit_shape", `
			UPDATE tenants SET cuit = '2011111111', punto_venta = 1,
				fiscal_condition = 'monotributo', inicio_actividades = '2020-01-01'
			WHERE id = $1`, scratchTenantA)
	})

	t.Run("a CUIT with separators is refused", func(t *testing.T) {
		refuse(t, "23514", "tenants_cuit_shape", `
			UPDATE tenants SET cuit = '20-11111111-2', punto_venta = 1,
				fiscal_condition = 'monotributo', inicio_actividades = '2020-01-01'
			WHERE id = $1`, scratchTenantA)
	})

	t.Run("a point of sale outside the range is refused", func(t *testing.T) {
		refuse(t, "23514", "tenants_punto_venta_range", `
			UPDATE tenants SET cuit = '20111111112', punto_venta = 0,
				fiscal_condition = 'monotributo', inicio_actividades = '2020-01-01'
			WHERE id = $1`, scratchTenantA)
	})

	t.Run("a fiscal condition the catalog does not know is refused", func(t *testing.T) {
		refuse(t, "23503", "tenants_fiscal_condition_fk", `
			UPDATE tenants SET cuit = '20111111112', punto_venta = 1,
				fiscal_condition = 'inventada', inicio_actividades = '2020-01-01'
			WHERE id = $1`, scratchTenantA)
	})

	t.Run("a fiscal condition of another country is refused", func(t *testing.T) {
		// The practice is Argentine (tenants.country defaults to AR in 0005), so a Brazilian
		// condition is not in its catalog even though it exists in the table.
		refuse(t, "23503", "tenants_fiscal_condition_fk", `
			UPDATE tenants SET cuit = '20111111112', punto_venta = 1,
				fiscal_condition = 'simples_nacional', inicio_actividades = '2020-01-01'
			WHERE id = $1`, scratchTenantA)
	})

	t.Run("a complete fiscal block is stored as given", func(t *testing.T) {
		if _, err := owner.Exec(ctx, `
			UPDATE tenants SET cuit = '20111111112', punto_venta = 3,
				fiscal_condition = 'monotributo', inicio_actividades = '2020-03-01'
			WHERE id = $1`, scratchTenantA); err != nil {
			t.Fatalf("a complete fiscal block was refused: %v", err)
		}

		var cuit, condition string
		var point int32
		var start string
		if err := owner.QueryRow(ctx, `
			SELECT cuit, punto_venta, fiscal_condition, inicio_actividades::text
			FROM tenants WHERE id = $1`, scratchTenantA,
		).Scan(&cuit, &point, &condition, &start); err != nil {
			t.Fatalf("cannot read the fiscal block back: %v", err)
		}

		if cuit != "20111111112" || point != 3 || condition != "monotributo" || start != "2020-03-01" {
			t.Fatalf("fiscal block = (%q, %d, %q, %q), want the values that were written",
				cuit, point, condition, start)
		}
	})

	t.Run("0029 down removes the fiscal block", func(t *testing.T) {
		migrateDown(t, tempOwnerDSN)

		if got := gooseVersion(t, tempOwnerDSN); got != 28 {
			t.Fatalf("after 0029 down: goose version = %d, want 28", got)
		}

		var columns int
		if err := owner.QueryRow(ctx, `
			SELECT count(*) FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'tenants'
			  AND column_name IN ('cuit', 'punto_venta', 'fiscal_condition', 'inicio_actividades')`,
		).Scan(&columns); err != nil {
			t.Fatalf("cannot count the fiscal columns: %v", err)
		}
		if columns != 0 {
			t.Fatalf("fiscal columns left after down = %d, want 0", columns)
		}
	})
}
