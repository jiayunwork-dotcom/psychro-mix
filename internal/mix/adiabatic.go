package mix

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/state"
	"psychro-mix/internal/units"
)

// Mix performs the adiabatic mixing of two streams. It derives each inlet
// state, then combines them by dry-air mass weighting:
//
//	Wm = (m1*W1 + m2*W2) / (m1 + m2)
//	hm = (m1*h1 + m2*h2) / (m1 + m2)
//	Tm = TemperatureFromEnthalpy(hm, Wm)
//	phim = RHFromW(Wm, P, Psat(Tm))
//
// If one stream's dry-air flow is zero the mixture equals the other stream.
func Mix(in MixIn) (Result, error) {
	if err := Validate(in.A, in.B); err != nil {
		return Result{}, err
	}

	sa, err := state.Derive(state.Input{T: in.A.T, P: in.A.P, Hum: in.A.Hum})
	if err != nil {
		return Result{}, err
	}
	sb, err := state.Derive(state.Input{T: in.B.T, P: in.B.P, Hum: in.B.Hum})
	if err != nil {
		return Result{}, err
	}

	if in.A.MDA == 0 {
		return copyResult(in.B.P, sb, sa, sb), nil
	}
	if in.B.MDA == 0 {
		return copyResult(in.A.P, sa, sa, sb), nil
	}

	m1, m2 := in.A.MDA, in.B.MDA
	wm := (m1*sa.W + m2*sb.W) / (m1 + m2)
	hm := (m1*sa.H + m2*sb.H) / (m1 + m2)
	tm := units.TemperatureFromEnthalpy(hm, wm)
	phim, err := state.RHFromState(tm, wm, in.A.P)
	if err != nil {
		return Result{}, err
	}

	return fillMixResult(Result{
		P:    in.A.P,
		Tm:   tm,
		Wm:   wm,
		Hm:   hm,
		Phim: phim,
		A:    sa,
		B:    sb,
	}), nil
}

// copyResult builds a mixture result when one inlet is inert (zero flow): the
// mixture simply equals the other inlet.
func copyResult(P float64, single state.Result, a, b state.Result) Result {
	return Result{
		P:    P,
		Tm:   single.T,
		Wm:   single.W,
		Hm:   single.H,
		Phim: single.Phi,
		A:    a,
		B:    b,
	}
}

// psatAt is a tiny helper kept local so the mix package does not need to call
// sat.Psat outside the RHFromState path; it documents the dependency.
func psatAt(T float64) float64 {
	return sat.Psat(T)
}
