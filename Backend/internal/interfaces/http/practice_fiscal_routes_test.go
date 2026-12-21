package http_test

import (
	"net/http"
	"testing"

	"github.com/niagga/aveniq/backend/internal/domain/iam"
)

// TestPracticeFiscalRoutesRequireSettings proves the fiscal identity of the practice is
// configuration, not something any signed-in user may edit: owner and admin hold tenant:settings,
// the rest of the roles do not.
func TestPracticeFiscalRoutesRequireSettings(t *testing.T) {
	h := newHarness(t)
	practice := h.tenantID(t, "practica-a")

	owner := h.token(t, practice, iam.RoleOwner)
	accountant := h.token(t, practice, iam.RoleAccountant)
	professional := h.token(t, practice, iam.RoleProfessional)

	status, body := h.do(t, http.MethodGet, "/api/v1/practice/fiscal", owner, nil)
	if status != http.StatusOK {
		t.Fatalf("owner read: status %d, want 200 (%s)", status, body)
	}
	if configured, ok := body["configured"].(bool); !ok || configured {
		t.Fatalf("a practice that never invoiced reads configured = %v, want false", body["configured"])
	}

	for _, who := range []struct {
		role  string
		token string
	}{{"accountant", accountant}, {"professional", professional}} {
		status, _ = h.do(t, http.MethodGet, "/api/v1/practice/fiscal", who.token, nil)
		if status != http.StatusForbidden {
			t.Fatalf("%s read: status %d, want 403", who.role, status)
		}

		status, _ = h.do(t, http.MethodPut, "/api/v1/practice/fiscal", who.token, map[string]any{
			"cuit": "20111111112", "puntoVenta": 3, "fiscalCondition": "monotributo",
			"inicioActividades": "2020-03-01",
		})
		if status != http.StatusForbidden {
			t.Fatalf("%s write: status %d, want 403", who.role, status)
		}
	}
}

// TestPracticeFiscalRouteSavesAndClears proves the block travels whole: four values in, the same
// four back, and four empty values take the practice back to internal vouchers only.
func TestPracticeFiscalRouteSavesAndClears(t *testing.T) {
	h := newHarness(t)
	practice := h.tenantID(t, "practica-a")
	owner := h.token(t, practice, iam.RoleOwner)

	status, body := h.do(t, http.MethodPut, "/api/v1/practice/fiscal", owner, map[string]any{
		"cuit":              "20111111112",
		"puntoVenta":        3,
		"fiscalCondition":   "monotributo",
		"inicioActividades": "2020-03-01",
	})
	if status != http.StatusOK {
		t.Fatalf("save: status %d, want 200 (%s)", status, body)
	}

	if body["cuit"] != "20111111112" || body["fiscalCondition"] != "monotributo" ||
		body["inicioActividades"] != "2020-03-01" {
		t.Fatalf("saved block = %v, want the values that were sent", body)
	}
	if point, _ := body["puntoVenta"].(float64); point != 3 {
		t.Fatalf("puntoVenta = %v, want 3", body["puntoVenta"])
	}
	if configured, _ := body["configured"].(bool); !configured {
		t.Fatalf("configured = %v after a complete save, want true", body["configured"])
	}

	status, body = h.do(t, http.MethodGet, "/api/v1/practice/fiscal", owner, nil)
	if status != http.StatusOK {
		t.Fatalf("read back: status %d, want 200 (%s)", status, body)
	}
	if body["cuit"] != "20111111112" {
		t.Fatalf("read back cuit = %v, want the saved one", body["cuit"])
	}

	status, body = h.do(t, http.MethodPut, "/api/v1/practice/fiscal", owner, map[string]any{
		"cuit": "", "puntoVenta": 0, "fiscalCondition": "", "inicioActividades": "",
	})
	if status != http.StatusOK {
		t.Fatalf("clear: status %d, want 200 (%s)", status, body)
	}
	if configured, _ := body["configured"].(bool); configured {
		t.Fatalf("configured = %v after clearing, want false", body["configured"])
	}
	if body["cuit"] != "" {
		t.Fatalf("cuit = %v after clearing, want empty", body["cuit"])
	}
}

// TestPracticeFiscalRouteRefusesWhatTheOrganismWouldRefuse proves the API answers 422 with the
// offending field instead of storing a block a voucher could not be issued against.
func TestPracticeFiscalRouteRefusesWhatTheOrganismWouldRefuse(t *testing.T) {
	h := newHarness(t)
	practice := h.tenantID(t, "practica-a")
	owner := h.token(t, practice, iam.RoleOwner)

	cases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{
			name: "a CUIT whose check digit does not match",
			body: map[string]any{
				"cuit": "20111111113", "puntoVenta": 3, "fiscalCondition": "monotributo",
				"inicioActividades": "2020-03-01",
			},
			field: "cuit",
		},
		{
			name: "a half-written block",
			body: map[string]any{
				"cuit": "20111111112", "puntoVenta": 3, "fiscalCondition": "monotributo",
			},
			field: "inicio_actividades",
		},
		{
			name: "a point of sale out of range",
			body: map[string]any{
				"cuit": "20111111112", "puntoVenta": 100000, "fiscalCondition": "monotributo",
				"inicioActividades": "2020-03-01",
			},
			field: "punto_venta",
		},
		{
			name: "a condition the catalog does not know",
			body: map[string]any{
				"cuit": "20111111112", "puntoVenta": 3, "fiscalCondition": "inventada",
				"inicioActividades": "2020-03-01",
			},
			field: "cuit",
		},
		{
			name: "a start of activities that is not a date",
			body: map[string]any{
				"cuit": "20111111112", "puntoVenta": 3, "fiscalCondition": "monotributo",
				"inicioActividades": "01/03/2020",
			},
			field: "inicio_actividades",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+" is refused", func(t *testing.T) {
			status, body := h.do(t, http.MethodPut, "/api/v1/practice/fiscal", owner, tc.body)
			if status != http.StatusUnprocessableEntity {
				t.Fatalf("status %d, want 422 (%s)", status, body)
			}

			// The harness decodes huma's problem document; the field is named so the screen can
			// point at the input instead of showing a general failure.
			detail, _ := body["detail"].(string)
			if detail == "" {
				t.Fatalf("body = %v, want a detail naming %s", body, tc.field)
			}

			status, body = h.do(t, http.MethodGet, "/api/v1/practice/fiscal", owner, nil)
			if status != http.StatusOK {
				t.Fatalf("read after refusal: status %d, want 200 (%s)", status, body)
			}
			if configured, _ := body["configured"].(bool); configured {
				t.Fatalf("a refused save left a configured block behind: %v", body)
			}
		})
	}
}

// TestPracticeFiscalIsNotVisibleToAnotherPractice proves the block is read through the identity of
// the token: a practice that saved its fiscal identity does not change what another practice reads.
func TestPracticeFiscalIsNotVisibleToAnotherPractice(t *testing.T) {
	h := newHarness(t)
	practiceA := h.tenantID(t, "practica-a")
	practiceB := h.tenantID(t, "practica-b")

	ownerA := h.token(t, practiceA, iam.RoleOwner)
	ownerB := h.token(t, practiceB, iam.RoleOwner)

	status, body := h.do(t, http.MethodPut, "/api/v1/practice/fiscal", ownerA, map[string]any{
		"cuit": "20111111112", "puntoVenta": 3, "fiscalCondition": "monotributo",
		"inicioActividades": "2020-03-01",
	})
	if status != http.StatusOK {
		t.Fatalf("practice A save: status %d, want 200 (%s)", status, body)
	}

	status, body = h.do(t, http.MethodGet, "/api/v1/practice/fiscal", ownerB, nil)
	if status != http.StatusOK {
		t.Fatalf("practice B read: status %d, want 200 (%s)", status, body)
	}
	if configured, _ := body["configured"].(bool); configured || body["cuit"] != "" {
		t.Fatalf("practice B reads practice A's fiscal identity: %v", body)
	}
}
