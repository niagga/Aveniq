package tenant

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Bounds of the issuer's fiscal identity. The point of sale is ARCA's own numbering space, not
// ours, so the range is the organism's and it is pinned here instead of being discovered when the
// first voucher is refused at the point of sale.
const (
	// MinPuntoVenta is the lowest point of sale ARCA accepts.
	MinPuntoVenta = 1
	// MaxPuntoVenta is the highest point of sale ARCA accepts.
	MaxPuntoVenta = 99999

	cuitLength = 11
)

// conditionPattern is the shape of a catalog code: lowercase, snake_case. Whether the code exists
// is a question for the catalog of the practice's country, which the application layer asks; this
// only refuses what no catalog could ever match.
var conditionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Fiscal is the fiscal identity of the issuer: what ARCA needs to accept a voucher from this
// practice. The zero value means the practice does not invoice electronically.
//
// The whole block lives or dies together, which is why there is no way to build a partially
// configured Fiscal: NewFiscal takes all four values and refuses anything incomplete.
type Fiscal struct {
	// CUIT is the Argentine tax id of the practice, eleven digits with no separators.
	CUIT string
	// PuntoVenta is the ARCA point of sale the vouchers are issued against.
	PuntoVenta int
	// Condition is the practice's condition in front of the VAT, a catalog code.
	Condition string
	// InicioActividades is the date the practice declared as the start of its activities.
	InicioActividades time.Time
}

// NoFiscal is the state of a practice that has not configured its fiscal identity yet.
func NoFiscal() Fiscal {
	return Fiscal{}
}
// Empty reports whether the practice has no fiscal identity, which is the default and a legal
// state: invoicing electronically is opt-in per practice (S2).
func (f Fiscal) Empty() bool {
	return f.CUIT == "" &&
		f.PuntoVenta == 0 &&
		f.Condition == "" &&
		f.InicioActividades.IsZero()
}

// NewFiscal validates the issuer's fiscal identity. It is the only constructor, so every path that
// ends up writing the fiscal block has passed through the same rules.
//
// The CUIT arrives normalized: the check digit is validated against the country catalog by the
// application layer (domain/patient owns the checksums), and this refuses what no normalization
// could fix.
func NewFiscal(cuit string, puntoVenta int, condition string, inicioActividades, now time.Time) (Fiscal, error) {
	normalizedCUIT := strings.TrimSpace(cuit)

	switch {
	case len(normalizedCUIT) != cuitLength:
		return Fiscal{}, &ValidationError{
			Field:   "cuit",
			Message: fmt.Sprintf("must be exactly %d digits", cuitLength),
		}
	case !digitsOnly(normalizedCUIT):
		return Fiscal{}, &ValidationError{
			Field:   "cuit",
			Message: "must contain digits only, without separators",
		}
	}

	if puntoVenta < MinPuntoVenta || puntoVenta > MaxPuntoVenta {
		return Fiscal{}, &ValidationError{
			Field:   "punto_venta",
			Message: fmt.Sprintf("must be between %d and %d", MinPuntoVenta, MaxPuntoVenta),
		}
	}

	normalizedCondition := strings.TrimSpace(condition)
	if !conditionPattern.MatchString(normalizedCondition) {
		return Fiscal{}, &ValidationError{
			Field:   "fiscal_condition",
			Message: "must be a catalog code, like monotributo",
		}
	}

	if inicioActividades.IsZero() {
		return Fiscal{}, &ValidationError{
			Field:   "inicio_actividades",
			Message: "must not be empty",
		}
	}

	start := dateOf(inicioActividades)
	if start.After(dateOf(now)) {
		return Fiscal{}, &ValidationError{
			Field:   "inicio_actividades",
			Message: "must not be in the future",
		}
	}

	return Fiscal{
		CUIT:              normalizedCUIT,
		PuntoVenta:        puntoVenta,
		Condition:         normalizedCondition,
		InicioActividades: start,
	}, nil
}

// ReconstituteFiscal rebuilds a stored fiscal identity. A stored row already passed NewFiscal when
// it was written, so the only rule that cannot be replayed here is the one that needs a clock: the
// start of activities was compared against the day it was saved, not against today. Comparing it
// against itself is how this says that out loud instead of silently skipping the check.
func ReconstituteFiscal(cuit string, puntoVenta int, condition string, inicioActividades time.Time) (Fiscal, error) {
	return NewFiscal(cuit, puntoVenta, condition, inicioActividades, inicioActividades)
}

// dateOf drops the time of day: a start of activities is a date, and keeping a clock on it makes
// two equal dates compare as different across time zones.
func dateOf(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// digitsOnly reports whether every byte of value is an ASCII digit.
func digitsOnly(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return true
}
