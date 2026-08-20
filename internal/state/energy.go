package state

import (
	"math"

	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// SaturatedEnthalpy returns the moist-air enthalpy (kJ/kg_da) of the
// saturated state at temperature T and pressure P, i.e. the enthalpy at
// humidity ratio Ws(T, P). At the wet-bulb temperature this equals the
// enthalpy that the unsaturated air would reach by adiabatic saturation.
func SaturatedEnthalpy(T, P float64) float64 {
	ws := sat.SaturationHumidityRatio(T, P)
	return units.Enthalpy(T, ws)
}

// WetBulbNewton recovers the wet-bulb temperature by Newton iteration on the
// Carrier relation, as an independent cross-check against the bisection used
// in WetBulbFromState. Both must agree to within tolerance for a correct
// model.
func WetBulbNewton(T, W, P float64, iters int) (float64, error) {
	td, err := DewPointFromState(T, W, P)
	if err != nil {
		return 0, err
	}
	if T-td < 1e-6 {
		return T, nil
	}
	twb := 0.5 * (td + T)
	for i := 0; i < iters; i++ {
		f := WetBulbToHumidity(T, P, twb) - W
		df := wetBulbSlope(T, P, twb)
		if df == 0 {
			break
		}
		step := f / df
		twb -= step
		if twb < td {
			twb = td
		}
		if twb > T {
			twb = T
		}
		if math.Abs(step) < 1e-10 {
			break
		}
	}
	return twb, nil
}

// wetBulbSlope is the analytic derivative dW/dTwb of the Carrier relation,
// used by the Newton iteration.
func wetBulbSlope(T, P, twb float64) float64 {
	psatWb := sat.Psat(twb)
	ws := units.HumidityRatioFromPv(psatWb, P)
	dWs := units.HumidityRatioFromPv(psatWb, P) * (sat.MagnusSlope(twb) / psatWb)
	num := (2501.0-2.326*twb)*ws - 1.006*(T-twb)
	den := 2501.0 + 1.86*T - 4.186*twb
	dNum := -2.326*ws + (2501.0-2.326*twb)*dWs + 1.006
	dDen := -4.186
	return (dNum*den - num*dDen) / (den * den)
}

// WetBulbCrossCheck confirms the bisection and Newton wet-bulb recoveries
// agree to within tol for an unsaturated state.
func WetBulbCrossCheck(T, W, P float64, tol float64) (bool, error) {
	a, err := WetBulbFromState(T, W, P)
	if err != nil {
		return false, err
	}
	b, err := WetBulbNewton(T, W, P, 50)
	if err != nil {
		return false, err
	}
	return math.Abs(a-b) <= tol, nil
}
