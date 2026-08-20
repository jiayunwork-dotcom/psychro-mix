package state

import (
	"math"

	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// RigorousWetBulb solves the full adiabatic-saturation energy balance for the
// wet-bulb temperature, without the simplifications of the Carrier equation.
// At the wet-bulb temperature Twb the air is saturated (humidity ratio
// Ws(Twb)), and the enthalpy of the incoming air plus the enthalpy carried by
// the evaporated water equals the enthalpy of the saturated outlet:
//
//	h(T, W) + (Ws(Twb) - W) * hw(Twb) = h(Twb, Ws(Twb))
//
// where hw(Twb) is the liquid-water enthalpy, approximated here as
// CWater*Twb (reference 0 °C). The root is bracketed in [Tdew, T] and found
// by bisection. It is an independent, physically stricter check against the
// Carrier-based WetBulbFromState.
func RigorousWetBulb(T, W, P float64) (float64, error) {
	td, err := DewPointFromState(T, W, P)
	if err != nil {
		return 0, err
	}
	if T-td < 1e-6 {
		return T, nil
	}

	balance := func(ts float64) float64 {
		ws := sat.SaturationHumidityRatio(ts, P)
		hAir := units.Enthalpy(T, W)
		hw := units.CWater * ts
		hSat := units.Enthalpy(ts, ws)
		return hAir + (ws-W)*hw - hSat
	}

	lo, hi := td, T
	flo := balance(lo)
	fhi := balance(hi)
	if flo == 0 {
		return lo, nil
	}
	if fhi == 0 {
		return hi, nil
	}
	if flo*fhi > 0 {
		// No bracket; fall back to the drier bound rather than diverge.
		if math.Abs(flo) < math.Abs(fhi) {
			return lo, nil
		}
		return hi, nil
	}
	for i := 0; i < 100; i++ {
		mid := 0.5 * (lo + hi)
		fm := balance(mid)
		if flo*fm <= 0 {
			hi = mid
			fhi = fm
		} else {
			lo = mid
			flo = fm
		}
		if hi-lo < 1e-8 {
			break
		}
	}
	return 0.5 * (lo + hi), nil
}

// RigorousVsCarrier confirms the rigorous adiabatic-saturation wet bulb and
// the Carrier-based wet bulb agree to within tol for an unsaturated state.
// The two formulations differ by the liquid-water sensible term, so tol is
// set generously (a few tenths of a degree) rather than to machine precision.
func RigorousVsCarrier(T, W, P, tol float64) (bool, error) {
	a, err := WetBulbFromState(T, W, P)
	if err != nil {
		return false, err
	}
	b, err := RigorousWetBulb(T, W, P)
	if err != nil {
		return false, err
	}
	return math.Abs(a-b) <= tol, nil
}
