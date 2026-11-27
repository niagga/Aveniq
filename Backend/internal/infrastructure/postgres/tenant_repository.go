package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/niagga/aveniq/backend/internal/domain/tenant"
	"github.com/niagga/aveniq/backend/internal/infrastructure/postgres/sqlcgen"
)

// uniqueViolationCode is Postgres' SQLSTATE for a unique constraint breach.
const uniqueViolationCode = "23505"

// TenantRepository is the PostgreSQL adapter for port.TenantRepository.
//
// It implements the interface implicitly, which is the point: the application
// layer never mentions this type, so swapping the adapter for another storage
// engine requires no change on the consumer side.
type TenantRepository struct {
	queries *sqlcgen.Queries
}

// NewTenantRepository builds the adapter over an existing pool.
func NewTenantRepository(pool *pgxpool.Pool) *TenantRepository {
	return &TenantRepository{queries: sqlcgen.New(pool)}
}

// Compile-time proof that the adapter satisfies the port.
var _ interface {
	Create(ctx context.Context, subject tenant.Tenant) error
	BySlug(ctx context.Context, slug string) (tenant.Tenant, error)
	ByID(ctx context.Context, id tenant.ID) (tenant.Tenant, error)
	FiscalByID(ctx context.Context, id tenant.ID) (tenant.Fiscal, error)
	SaveFiscal(ctx context.Context, id tenant.ID, fiscal tenant.Fiscal, now time.Time) error
} = (*TenantRepository)(nil)

// Create inserts a new tenant, translating a slug collision into the domain error
// so the application layer never has to recognise a driver-specific code.
func (r *TenantRepository) Create(ctx context.Context, subject tenant.Tenant) error {
	id, err := toPGUUID(subject.ID)
	if err != nil {
		return err
	}

	// Inside a tenant transaction the insert joins it, so a signup that fails on the
	// owner account does not leave a practice without an owner. The tenants table has
	// no row-level security, so the same transaction can write it.
	queries := r.queries
	if tx, ok := tenantTransaction(ctx); ok {
		queries = r.queries.WithTx(tx)
	}

	_, err = queries.CreateTenant(ctx, sqlcgen.CreateTenantParams{
		ID:          id,
		Slug:        subject.Slug,
		Name:        subject.Name,
		Status:      string(subject.Status),
		TrialEndsAt: subject.TrialEndsAt,
		CreatedAt:   subject.CreatedAt,
	})
	if err != nil {
		return translateError(err)
	}
	return nil
}

// BySlug returns the tenant matching the slug, or tenant.ErrNotFound.
func (r *TenantRepository) BySlug(ctx context.Context, slug string) (tenant.Tenant, error) {
	row, err := r.queries.GetTenantBySlug(ctx, slug)
	if err != nil {
		return tenant.Tenant{}, translateError(err)
	}
	return toDomain(row)
}

// ByID returns the tenant matching the identity, or tenant.ErrNotFound.
//
// This is the read the authenticated handlers use: the identity comes from the
// signed token, so a session can only ever resolve its own practice.
func (r *TenantRepository) ByID(ctx context.Context, id tenant.ID) (tenant.Tenant, error) {
	parsed, err := toPGUUID(id)
	if err != nil {
		return tenant.Tenant{}, err
	}

	row, err := r.queries.GetTenantByID(ctx, parsed)
	if err != nil {
		return tenant.Tenant{}, translateError(err)
	}
	return toDomain(row)
}

// FiscalByID returns the issuer's fiscal identity, or tenant.NoFiscal when the practice has not
// configured it. The two are different states, not a missing row: a practice that does not invoice
// electronically is a legal practice.
func (r *TenantRepository) FiscalByID(ctx context.Context, id tenant.ID) (tenant.Fiscal, error) {
	parsed, err := toPGUUID(id)
	if err != nil {
		return tenant.Fiscal{}, err
	}

	row, err := r.queries.GetTenantFiscal(ctx, parsed)
	if err != nil {
		return tenant.Fiscal{}, translateError(err)
	}
	return toFiscalDomain(row)
}

// SaveFiscal writes the fiscal block in one statement. The all-empty form is written as four NULLs,
// which is the only shape the completeness constraint accepts for a practice that does not invoice
// electronically.
func (r *TenantRepository) SaveFiscal(ctx context.Context, id tenant.ID, fiscal tenant.Fiscal, now time.Time) error {
	parsed, err := toPGUUID(id)
	if err != nil {
		return err
	}

	params := sqlcgen.UpdateTenantFiscalParams{ID: parsed, UpdatedAt: now.UTC()}
	if !fiscal.Empty() {
		cuit := fiscal.CUIT
		point := int32(fiscal.PuntoVenta)
		condition := fiscal.Condition

		params.Cuit = &cuit
		params.PuntoVenta = &point
		params.FiscalCondition = &condition
		params.InicioActividades = pgtype.Date{Time: fiscal.InicioActividades, Valid: true}
	}

	if affected, err := r.queries.UpdateTenantFiscal(ctx, params); err != nil {
		return translateError(err)
	} else if affected == 0 {
		// An UPDATE that matched no row is not a success: the identity came from a token and the
		// practice it names is gone. Reporting it as saved would hide exactly that.
		return tenant.ErrNotFound
	}
	return nil
}

// toFiscalDomain rebuilds the fiscal block through its validating constructor. A half-written block
// cannot exist in storage — 0029 refuses it — so reaching that branch means the schema and the
// adapter disagree, which is worth a loud failure instead of a guess.
func toFiscalDomain(row sqlcgen.GetTenantFiscalRow) (tenant.Fiscal, error) {
	if row.Cuit == nil && row.PuntoVenta == nil && row.FiscalCondition == nil && !row.InicioActividades.Valid {
		return tenant.NoFiscal(), nil
	}
	if row.Cuit == nil || row.PuntoVenta == nil || row.FiscalCondition == nil || !row.InicioActividades.Valid {
		return tenant.Fiscal{}, errors.New("postgres: stored fiscal block is incomplete")
	}

	fiscal, err := tenant.ReconstituteFiscal(
		*row.Cuit,
		int(*row.PuntoVenta),
		*row.FiscalCondition,
		row.InicioActividades.Time,
	)
	if err != nil {
		return tenant.Fiscal{}, fmt.Errorf("postgres: stored fiscal block is invalid: %w", err)
	}
	return fiscal, nil
}

// toDomain rebuilds the aggregate through its validating constructor.
func toDomain(row sqlcgen.Tenant) (tenant.Tenant, error) {
	subject, err := tenant.Reconstitute(
		tenant.ID(row.ID.String()),
		row.Slug,
		row.Name,
		tenant.Status(row.Status),
		row.Timezone,
		row.CreatedAt,
		row.TrialEndsAt,
	)
	if err != nil {
		return tenant.Tenant{}, fmt.Errorf("postgres: stored tenant %s is invalid: %w", row.ID.String(), err)
	}
	return subject, nil
}

// translateError maps storage failures onto the domain's vocabulary.
func translateError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return tenant.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return fmt.Errorf("%w: constraint %s", tenant.ErrSlugTaken, pgErr.ConstraintName)
	}

	return err
}

func toPGUUID(id tenant.ID) (pgtype.UUID, error) {
	parsed, err := uuid.Parse(string(id))
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("postgres: %q is not a valid UUID: %w", id, err)
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}
