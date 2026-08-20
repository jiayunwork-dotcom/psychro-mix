package mix

import (
	"math"

	"psychro-mix/internal/sat"
)

// Validate checks the two inlets before any mixing math runs:
//
//   - neither dry-air mass flow may be negative;
//   - they may not both be zero (the mixture would be undefined);
//   - both stream pressures must be positive and must be equal (this
//     repository does not model flash evaporation across a pressure drop).
func Validate(a, b StreamIn) error {
	if a.MDA < 0 || b.MDA < 0 {
		return dropNeg(ErrNegativeFlow)
	}
	if a.MDA == 0 && b.MDA == 0 {
		return ErrZeroBoth
	}
	if err := sat.PositivePressure(a.P); err != nil {
		return err
	}
	if err := sat.PositivePressure(b.P); err != nil {
		return err
	}
	if math.Abs(a.P-b.P) > 1e-9 {
		return ErrPressureMismatch
	}
	return nil
}
