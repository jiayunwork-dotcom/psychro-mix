package mix

import (
	"math"

	"psychro-mix/internal/state"
)

// ConservationSummary reports the absolute vapor-mass and enthalpy residuals
// between the two inlets and the mixture, per unit mixture dry-air flow.
type ConservationSummary struct {
	VaporResidual   float64 `json:"vapor_residual"`
	EnthalpyResidual float64 `json:"enthalpy_residual"`
}

// Summary returns the conservation residuals for a mixture result.
func Summary(in MixIn, r Result) (ConservationSummary, error) {
	v, h, err := Conserved(in, r)
	if err != nil {
		return ConservationSummary{}, err
	}
	return ConservationSummary{VaporResidual: v, EnthalpyResidual: h}, nil
}

// LeverFraction returns the dry-air mass fraction of stream B in the mixture,
// i.e. m2/(m1 + m2). It is the fraction that, combined with the (T, W) of A
// and B, reproduces the mixture point by linear interpolation.
func LeverFraction(in MixIn) float64 {
	total := in.A.MDA + in.B.MDA
	if total == 0 {
		return 0
	}
	return in.B.MDA / total
}

// OnLine reports whether the mixture point (Tm, Wm) lies on the straight
// segment joining the two inlet states (TA, WA) and (TB, WB), within tol.
// Because the mixture is a mass-weighted average, it must sit exactly on that
// line; a failure here would indicate a broken averaging.
func OnLine(in MixIn, r Result) (bool, error) {
	sa, err := state.Derive(state.Input{T: in.A.T, P: in.A.P, Hum: in.A.Hum})
	if err != nil {
		return false, err
	}
	sb, err := state.Derive(state.Input{T: in.B.T, P: in.B.P, Hum: in.B.Hum})
	if err != nil {
		return false, err
	}
	f := LeverFraction(in)
	wExpect := (1-f)*sa.W + f*sb.W
	tExpect := (1-f)*sa.T + f*sb.T
	if math.Abs(wExpect-r.Wm) > 1e-9 {
		return false, nil
	}
	if math.Abs(tExpect-r.Tm) > 1e-9 {
		return false, nil
	}
	return true, nil
}
