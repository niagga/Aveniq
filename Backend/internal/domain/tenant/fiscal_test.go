package tenant_test

import (
	"errors"
	"testing"
	"time"

	"github.com/niagga/aveniq/backend/internal/domain/tenant"
)

var fiscalNow = time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)

// TestFiscalAcceptsOnlyWhatARCAWouldAccept pins the validation of the issuer's fiscal identity:
// what the practice writes is what the organism will eventually read, so the shape is refused here.
func TestFiscalAcceptsOnlyWhatARCAWouldAccept(t *testing.T) {
	start := time.Date(2020, 3, 1, 0, 0, 0, 0, time.UTC)

	t.Run("a complete fiscal identity is accepted normalized", func(t *testing.T) {
		fiscal, err := tenant.NewFiscal(" 20111111112 ", 3, " monotributo ", start, fiscalNow)
		if err != nil {
			t.Fatalf("a complete fiscal identity was refused: %v", err)
		}

		if fiscal.CUIT != "20111111112" || fiscal.PuntoVenta != 3 ||
			fiscal.Condition != "monotributo" || !fiscal.InicioActividades.Equal(start) {
			t.Fatalf("fiscal = %+v, want the values trimmed and kept", fiscal)
		}
		if fiscal.Empty() {
			t.Fatal("a configured fiscal identity reports itself as empty")
		}
	})

	t.Run("no fiscal identity is a valid state", func(t *testing.T) {
		if !tenant.NoFiscal().Empty() {
			t.Fatal("the empty fiscal identity does not report itself as empty")
		}
	})

	refusals := []struct {
		name      string
		cuit      string
		point     int
		condition string
		start     time.Time
		field     string
	}{
		{"a CUIT with ten digits", "2011111111", 3, "monotributo", start, "cuit"},
		{"a CUIT with separators", "20-11111111-2", 3, "monotributo", start, "cuit"},
		{"a CUIT with letters", "2011111111A", 3, "monotributo", start, "cuit"},
		{"a point of sale of zero", "20111111112", 0, "monotributo", start, "punto_venta"},
		{"a point of sale above the range", "20111111112", 100000, "monotributo", start, "punto_venta"},
		{"a blank condition", "20111111112", 3, "   ", start, "fiscal_condition"},
		{"a condition that is not canonical", "20111111112", 3, "Monotributo", start, "fiscal_condition"},
		{"a missing start of activities", "20111111112", 3, "monotributo", time.Time{}, "inicio_actividades"},
		{"a start of activities in the future", "20111111112", 3, "monotributo", fiscalNow.Add(24 * time.Hour), "inicio_actividades"},
	}

	for _, tc := range refusals {
		t.Run(tc.name+" is refused", func(t *testing.T) {
			_, err := tenant.NewFiscal(tc.cuit, tc.point, tc.condition, tc.start, fiscalNow)

			var invalid *tenant.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("error = %v, want a validation error on %s", err, tc.field)
			}
			if invalid.Field != tc.field {
				t.Fatalf("offending field = %q, want %q", invalid.Field, tc.field)
			}
		})
	}
}
