package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/niagga/aveniq/backend/internal/domain/tenant"
	"github.com/niagga/aveniq/backend/internal/infrastructure/postgres"
)

// TestTenantFiscalRepositoryRoundTrip proves the issuer's fiscal identity survives storage as one
// block: written once, read back identical, and cleared back to empty without leaving half a block
// behind. It runs against a throwaway database as the application role — the role every request
// uses — so the grants and the constraints are exercised the way production exercises them.
func TestTenantFiscalRepositoryRoundTrip(t *testing.T) {
	ownerDSN := os.Getenv("TEST_DATABASE_URL")
	appDSN := os.Getenv("TEST_APP_DATABASE_URL")
	if ownerDSN == "" || appDSN == "" {
		t.Skip("set TEST_DATABASE_URL and TEST_APP_DATABASE_URL to run the issuer fiscal repository tests")
	}

	ctx := context.Background()
	tempOwnerDSN, tempAppDSN := newScratchDatabase(t, ctx, ownerDSN, appDSN)
	migrate(t, tempOwnerDSN)
	seedTenants(t, ctx, tempOwnerDSN)

	pool, err := pgxpool.New(ctx, tempAppDSN)
	if err != nil {
		t.Fatalf("cannot open the pool as the application role: %v", err)
	}
	defer pool.Close()

	owner, err := pgx.Connect(ctx, tempOwnerDSN)
	if err != nil {
		t.Fatalf("cannot connect as the owner: %v", err)
	}
	defer func() { _ = owner.Close(ctx) }()

	repo := postgres.NewTenantRepository(pool)
	practice := tenant.ID(scratchTenantA)
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)

	fiscal, err := tenant.NewFiscal("20111111112", 3, "monotributo", time.Date(2020, 3, 1, 0, 0, 0, 0, time.UTC), now)
	if err != nil {
		t.Fatalf("the fixture itself is invalid: %v", err)
	}

	t.Run("a practice that never invoiced reads as no fiscal identity", func(t *testing.T) {
		stored, err := repo.FiscalByID(ctx, practice)
		if err != nil {
			t.Fatalf("cannot read the fiscal identity: %v", err)
		}
		if !stored.Empty() {
			t.Fatalf("fiscal identity = %+v, want the empty one", stored)
		}
	})

	t.Run("a saved identity reads back identical", func(t *testing.T) {
		if err := repo.SaveFiscal(ctx, practice, fiscal, now); err != nil {
			t.Fatalf("cannot save the fiscal identity: %v", err)
		}

		stored, err := repo.FiscalByID(ctx, practice)
		if err != nil {
			t.Fatalf("cannot read the fiscal identity back: %v", err)
		}
		if stored != fiscal {
			t.Fatalf("stored = %+v, want %+v", stored, fiscal)
		}
	})

	t.Run("clearing writes four nulls, not a half block", func(t *testing.T) {
		if err := repo.SaveFiscal(ctx, practice, tenant.NoFiscal(), now); err != nil {
			t.Fatalf("cannot clear the fiscal identity: %v", err)
		}

		var cuit, condition *string
		var point *int32
		var start *time.Time
		if err := owner.QueryRow(ctx, `
			SELECT cuit, punto_venta, fiscal_condition, inicio_actividades
			FROM tenants WHERE id = $1`, scratchTenantA,
		).Scan(&cuit, &point, &condition, &start); err != nil {
			t.Fatalf("cannot read the columns: %v", err)
		}
		if cuit != nil || point != nil || condition != nil || start != nil {
			t.Fatalf("columns = (%v, %v, %v, %v), want four NULLs", cuit, point, condition, start)
		}

		stored, err := repo.FiscalByID(ctx, practice)
		if err != nil {
			t.Fatalf("cannot read the cleared identity: %v", err)
		}
		if !stored.Empty() {
			t.Fatalf("cleared fiscal identity = %+v, want the empty one", stored)
		}
	})

	t.Run("a practice that does not exist is not found", func(t *testing.T) {
		_, err := repo.FiscalByID(ctx, tenant.ID(uuid.NewString()))
		if !errors.Is(err, tenant.ErrNotFound) {
			t.Fatalf("error = %v, want tenant.ErrNotFound", err)
		}
	})
}
