package state

import (
	"math"

	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// WetBulbToHumidity evaluates the Carrier (simplified psychrometric)
// adiabatic-saturation relation, returning the humidity ratio W that
// corresponds to a wet-bulb temperature twb at dry-bulb T and pressure P:
//
//	W = ((2501 - 2.326*twb)*Ws - 1.006*(T - twb)) / (2501 + 1.86*T - 4.186*twb)
//
// where Ws is the saturation humidity ratio at the wet-bulb temperature. This
// relation assumes the air is adiabatically brought to saturation at the wet
// bulb; it is the forward form used when the user supplies a wet-bulb input.
func WetBulbToHumidity(T, P, twb float64) float64 {
	psatWb := sat.Psat(twb)
	ws := units.HumidityRatioFromPv(psatWb, P)
	num := (2501.0-2.326*twb)*ws - 1.006*(T-twb)
	den := 2501.0 + 1.86*T - 4.186*twb
	if den == 0 {
		return 0
	}
	return num / den
}

// WetBulbFromState recovers the wet-bulb temperature (°C) for a state defined
// by dry-bulb T, humidity ratio W and pressure P. The wet-bulb temperature is
// the unique root of WetBulbToHumidity(T, P, twb) - W in the interval
// [Tdew, T]: at the dew point the air is saturated at the same W, and at the
// dry bulb the saturated humidity ratio exceeds W, so the root lies strictly
// between them for unsaturated air.
func WetBulbFromState(T, W, P float64) (float64, error) {
	td, err := DewPointFromState(T, W, P)
	if err != nil {
		return 0, err
	}
	if T-td < 1e-6 {
		return T, nil
	}
	lo, hi := td, T
	flo := WetBulbToHumidity(T, P, lo) - W
	fhi := WetBulbToHumidity(T, P, hi) - W
	if flo*fhi > 0 {
		// No sign change: fall back to the drier bound rather than diverge.
		if math.Abs(flo) < math.Abs(fhi) {
			return lo, nil
		}
		return hi, nil
	}
	for i := 0; i < 100; i++ {
		mid := 0.5 * (lo + hi)
		fm := WetBulbToHumidity(T, P, mid) - W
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
