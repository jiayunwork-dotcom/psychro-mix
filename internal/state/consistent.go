package state

import (
	"math"

	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// RHPathW returns the humidity ratio computed from a relative humidity phi at
// T, P via the direct saturation relation.
func RHPathW(T, P, phi float64) (float64, error) {
	if phi < 0 || phi > 1 {
		return 0, sat.ErrRHOutOfRange
	}
	pv := phi * sat.Psat(T)
	if err := sat.BelowBoiling(pv, P); err != nil {
		return 0, err
	}
	return units.HumidityRatioFromPv(pv, P), nil
}

// DewPointPathW returns the humidity ratio computed by first turning phi into
// a dew point and then using the saturation pressure at that dew point. For a
// correct model the result must agree with RHPathW to within tolerance.
func DewPointPathW(T, P, phi float64) (float64, error) {
	td, err := DewPointFromRH(T, P, phi)
	if err != nil {
		return 0, err
	}
	psat := sat.Psat(td)
	if err := sat.BelowBoiling(psat, P); err != nil {
		return 0, err
	}
	return units.HumidityRatioFromPv(psat, P), nil
}

// RHDewPointAgreement returns the relative difference between the RH-input
// and dew-point-input humidity ratios for the same physical state. A correct
// model keeps this well below 1e-3.
func RHDewPointAgreement(T, P, phi float64) (float64, error) {
	wRH, err := RHPathW(T, P, phi)
	if err != nil {
		return 0, err
	}
	wTd, err := DewPointPathW(T, P, phi)
	if err != nil {
		return 0, err
	}
	if wRH == 0 {
		return 0, nil
	}
	return math.Abs(wRH-wTd) / wRH, nil
}

// RisingDryBulbLowersPhi confirms that, holding W fixed, raising the dry-bulb
// temperature strictly lowers the implied relative humidity.
func RisingDryBulbLowersPhi(W, P, T1, T2 float64) (bool, error) {
	if T2 <= T1 {
		return false, nil
	}
	p1, err := RHFromState(T1, W, P)
	if err != nil {
		return false, err
	}
	p2, err := RHFromState(T2, W, P)
	if err != nil {
		return false, err
	}
	return p2 < p1, nil
}

// WetBulbBetween confirms that the wet-bulb temperature lies between the dew
// point and the dry-bulb temperature for an unsaturated state.
func WetBulbBetween(T, W, P float64) (bool, error) {
	td, err := DewPointFromState(T, W, P)
	if err != nil {
		return false, err
	}
	twb, err := WetBulbFromState(T, W, P)
	if err != nil {
		return false, err
	}
	return td <= twb && twb <= T, nil
}
