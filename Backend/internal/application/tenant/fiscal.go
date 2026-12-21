package tenantapp

import (
	"context"
	"strings"
	"time"

	"github.com/niagga/aveniq/backend/internal/application/port"
	"github.com/niagga/aveniq/backend/internal/domain/patient"
	"github.com/niagga/aveniq/backend/internal/domain/tenant"
)

// cuitTaxIDKind is the code of the Argentine CUIT in the tax id catalog: an issuer of electronic
// vouchers in this country is a CUIT and nothing else.
const cuitTaxIDKind = "cuit"

// fiscalDateLayout is the wire shape of the start of activities. It is a date, not a moment: nobody
// started operating at 14:32, and a timestamp would make the value drift across time zones.
const fiscalDateLayout = "2006-01-02"

// FiscalView is the issuer's fiscal identity as the settings screen sees it. Configured is not
// derivable from the other fields on the wire — four empty strings look the same as four absent
// values — so it is stated.
type FiscalView struct {
	CUIT              string
	PuntoVenta        int
	Condition         string
	InicioActividades string // YYYY-MM-DD, empty when the practice does not invoice electronically
	Configured        bool
}

func toFiscalView(fiscal tenant.Fiscal) FiscalView {
	if fiscal.Empty() {
		return FiscalView{}
	}

	return FiscalView{
		CUIT:              fiscal.CUIT,
		PuntoVenta:        fiscal.PuntoVenta,
		Condition:         fiscal.Condition,
		InicioActividades: fiscal.InicioActividades.Format(fiscalDateLayout),
		Configured:        true,
	}
}

// GetFiscalInput reads a practice's fiscal identity. TenantID comes from the verified token.
type GetFiscalInput struct {
	TenantID string
}

// GetFiscalUseCase reads the issuer's fiscal identity of the caller's practice.
type GetFiscalUseCase struct {
	tenants port.TenantFiscalRepository
}

// NewGetFiscalUseCase wires the read.
func NewGetFiscalUseCase(tenants port.TenantFiscalRepository) *GetFiscalUseCase {
	return &GetFiscalUseCase{tenants: tenants}
}

// Execute returns the fiscal identity, or the empty one for a practice that does not invoice
// electronically yet. Empty is a state, not an error: invoicing electronically is opt-in.
func (uc *GetFiscalUseCase) Execute(ctx context.Context, in GetFiscalInput) (FiscalView, error) {
	fiscal, err := uc.tenants.FiscalByID(ctx, tenant.ID(in.TenantID))
	if err != nil {
		return FiscalView{}, err
	}
	return toFiscalView(fiscal), nil
}

// UpdateFiscalInput is the owner's or admin's edit of the fiscal identity. The last two fields come
// from the verified access token, never from the body.
type UpdateFiscalInput struct {
	CUIT              string
	PuntoVenta        int
	Condition         string
	InicioActividades string
	TenantID          string
	ActorID           string
}

// UpdateFiscalUseCase replaces the issuer's fiscal identity of the caller's practice.
type UpdateFiscalUseCase struct {
	tenants port.TenantFiscalRepository
	catalog port.DocumentCatalog
	scope   port.TenantScope
	audit   port.AuditLog
	clock   port.Clock
}

// NewUpdateFiscalUseCase wires the edit.
func NewUpdateFiscalUseCase(
	tenants port.TenantFiscalRepository,
	catalog port.DocumentCatalog,
	scope port.TenantScope,
	audit port.AuditLog,
	clock port.Clock,
) *UpdateFiscalUseCase {
	return &UpdateFiscalUseCase{tenants: tenants, catalog: catalog, scope: scope, audit: audit, clock: clock}
}

// Execute validates the draft against the domain and the country catalog, saves it, and records the
// trail in the same transaction as the save: a fiscal identity that changed without a record is not
// possible, and this is the data a voucher will be issued against.
func (uc *UpdateFiscalUseCase) Execute(ctx context.Context, in UpdateFiscalInput) (FiscalView, error) {
	fiscal, err := uc.fiscal(ctx, in)
	if err != nil {
		return FiscalView{}, err
	}

	err = uc.scope.WithTenant(ctx, in.TenantID, func(ctx context.Context) error {
		if err := uc.tenants.SaveFiscal(ctx, tenant.ID(in.TenantID), fiscal, uc.clock.Now()); err != nil {
			return err
		}
		return uc.audit.Record(ctx, port.AuditEvent{
			TenantID: in.TenantID,
			ActorID:  in.ActorID,
			Action:   "practice.fiscal_updated",
			Entity:   "practice",
			EntityID: in.TenantID,
		})
	})
	if err != nil {
		return FiscalView{}, err
	}
	return toFiscalView(fiscal), nil
}

// fiscal turns the draft into the value object. Four empty values clear the block; anything in
// between is refused naming the missing field, because the domain can only refuse the first one and
// "complete the other three" is a worse message than "the point of sale is missing".
func (uc *UpdateFiscalUseCase) fiscal(ctx context.Context, in UpdateFiscalInput) (tenant.Fiscal, error) {
	cuit := strings.TrimSpace(in.CUIT)
	condition := strings.TrimSpace(in.Condition)
	start := strings.TrimSpace(in.InicioActividades)

	if cuit == "" && condition == "" && start == "" && in.PuntoVenta == 0 {
		return tenant.NoFiscal(), nil
	}

	missing := []string{}
	if cuit == "" {
		missing = append(missing, "cuit")
	}
	if in.PuntoVenta == 0 {
		missing = append(missing, "punto_venta")
	}
	if condition == "" {
		missing = append(missing, "fiscal_condition")
	}
	if start == "" {
		missing = append(missing, "inicio_actividades")
	}
	if len(missing) > 0 {
		return tenant.Fiscal{}, &tenant.ValidationError{
			Field:   missing[0],
			Message: "is required unless the whole fiscal block is cleared",
		}
	}

	country, err := uc.catalog.TenantCountry(ctx, in.TenantID)
	if err != nil {
		return tenant.Fiscal{}, err
	}

	// The CUIT is normalized and its check digit verified against the catalog of the practice's own
	// country: domain/patient owns the checksums, so this is the same validation a client's tax id
	// goes through.
	kind, err := uc.catalog.TaxIDKind(ctx, country, cuitTaxIDKind)
	if err != nil {
		return tenant.Fiscal{}, err
	}
	normalized, err := patient.NormalizeTaxID(kind, cuit)
	if err != nil {
		return tenant.Fiscal{}, err
	}

	if _, err := uc.catalog.FiscalCondition(ctx, country, condition); err != nil {
		return tenant.Fiscal{}, err
	}

	inicio, err := time.Parse(fiscalDateLayout, start)
	if err != nil {
		return tenant.Fiscal{}, &tenant.ValidationError{
			Field:   "inicio_actividades",
			Message: "must be a date, like " + fiscalDateLayout,
		}
	}

	return tenant.NewFiscal(normalized.Number, in.PuntoVenta, condition, inicio, uc.clock.Now())
}
