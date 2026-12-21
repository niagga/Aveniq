package http

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	tenantapp "github.com/niagga/aveniq/backend/internal/application/tenant"
	"github.com/niagga/aveniq/backend/internal/domain/iam"
)

// ─── wire types ──────────────────────────────────────────────────────────────

// fiscalBody is the issuer's fiscal identity of the practice as the client reads it.
//
// Every field is always present, empty when the practice has not configured the block, so the
// screen never has to tell "absent" from "empty". Configured states the difference explicitly: a
// practice that does not invoice electronically is a legal practice, not an unfinished form.
type fiscalBody struct {
	CUIT              string `json:"cuit" doc:"CUIT of the practice, eleven digits without separators. Empty when the practice does not invoice electronically."`
	PuntoVenta        int    `json:"puntoVenta" doc:"ARCA point of sale the electronic vouchers are issued against. Zero when not configured."`
	Condition         string `json:"fiscalCondition" doc:"Condition of the practice in front of the VAT, a catalog code such as monotributo."`
	InicioActividades string `json:"inicioActividades" doc:"Start of activities declared to the fiscal authority, as YYYY-MM-DD. Empty when not configured."`
	Configured        bool   `json:"configured" doc:"Whether the practice has a complete fiscal identity and can invoice electronically."`
}

// fiscalDraftBody is what the owner or admin sends to save the block. The save replaces the whole
// block: sending four empty values clears it and the practice goes back to internal vouchers only.
type fiscalDraftBody struct {
	CUIT              string `json:"cuit,omitempty" doc:"CUIT of the practice, eleven digits without separators."`
	PuntoVenta        int    `json:"puntoVenta,omitempty" doc:"ARCA point of sale, between 1 and 99999."`
	Condition         string `json:"fiscalCondition,omitempty" doc:"Condition in front of the VAT, a catalog code such as monotributo."`
	InicioActividades string `json:"inicioActividades,omitempty" doc:"Start of activities, as YYYY-MM-DD. It cannot be in the future."`
}

func (b fiscalDraftBody) draft() tenantapp.UpdateFiscalInput {
	return tenantapp.UpdateFiscalInput{
		CUIT:              b.CUIT,
		PuntoVenta:        b.PuntoVenta,
		Condition:         b.Condition,
		InicioActividades: b.InicioActividades,
	}
}

func toFiscalBody(view tenantapp.FiscalView) fiscalBody {
	return fiscalBody{
		CUIT:              view.CUIT,
		PuntoVenta:        view.PuntoVenta,
		Condition:         view.Condition,
		InicioActividades: view.InicioActividades,
		Configured:        view.Configured,
	}
}

// ─── routes ──────────────────────────────────────────────────────────────────

type practiceFiscalHandlers struct {
	read   *tenantapp.GetFiscalUseCase
	update *tenantapp.UpdateFiscalUseCase
	logger *slog.Logger
}

// registerPracticeFiscalRoutes declares the issuer's fiscal identity endpoints.
//
// Both take tenant:settings — only owner and admin hold it — because this is the data a fiscal
// document is issued against, the same kind of configuration as the mutual catalog and the landing.
// The practice comes from the access token, never from the path or the body.
func registerPracticeFiscalRoutes(api huma.API, deps Deps) {
	handlers := &practiceFiscalHandlers{
		read:   deps.GetPracticeFiscal,
		update: deps.UpdatePracticeFiscal,
		logger: deps.Logger,
	}

	settingsGuard := permissionGuard(api, deps.AccessTokens, iam.PermTenantSettings)
	secured := []map[string][]string{{securitySchemeBearer: {}}}

	huma.Register(api, huma.Operation{
		OperationID:   "get-practice-fiscal",
		Method:        http.MethodGet,
		Path:          APIPrefix + "/practice/fiscal",
		Summary:       "Read the fiscal identity of the practice",
		Description:   "Returns the CUIT, point of sale, VAT condition and start of activities the practice invoices with. A practice that does not invoice electronically answers the empty block with configured=false.",
		Tags:          []string{"practice"},
		DefaultStatus: http.StatusOK,
		Security:      secured,
		Middlewares:   settingsGuard,
	}, handlers.get)

	huma.Register(api, huma.Operation{
		OperationID:   "update-practice-fiscal",
		Method:        http.MethodPut,
		Path:          APIPrefix + "/practice/fiscal",
		Summary:       "Save the fiscal identity of the practice",
		Description:   "Replaces the fiscal identity the practice invoices with. The four values are saved together or cleared together; sending all of them empty takes the practice back to internal vouchers only. The save is recorded in the audit trail and refused with 403 trial_expired once the trial has ended.",
		Tags:          []string{"practice"},
		DefaultStatus: http.StatusOK,
		Security:      secured,
		Middlewares:   settingsGuard,
	}, handlers.updateFiscal)
}

func (h *practiceFiscalHandlers) get(ctx context.Context, _ *struct{}) (*fiscalOutput, error) {
	who := identityOf(ctx)

	view, err := h.read.Execute(ctx, tenantapp.GetFiscalInput{TenantID: who.TenantID})
	if err != nil {
		return nil, problem(ctx, h.logger, err)
	}
	return &fiscalOutput{Body: toFiscalBody(view)}, nil
}

func (h *practiceFiscalHandlers) updateFiscal(ctx context.Context, in *updateFiscalInput) (*fiscalOutput, error) {
	who := identityOf(ctx)

	view, err := h.update.Execute(ctx, tenantapp.UpdateFiscalInput{
		CUIT:              in.Body.CUIT,
		PuntoVenta:        in.Body.PuntoVenta,
		Condition:         in.Body.Condition,
		InicioActividades: in.Body.InicioActividades,
		TenantID:          who.TenantID,
		ActorID:           who.UserID,
	})
	if err != nil {
		return nil, problem(ctx, h.logger, err)
	}
	return &fiscalOutput{Body: toFiscalBody(view)}, nil
}

// ─── inputs and outputs ──────────────────────────────────────────────────────

type updateFiscalInput struct {
	Body fiscalDraftBody
}

type fiscalOutput struct {
	Body fiscalBody
}
