package units

import "math"

// CToK converts a Celsius temperature to Kelvin.
func CToK(c float64) float64 { return c + AbsoluteZero }

// KToC converts a Kelvin temperature to Celsius.
func KToC(k float64) float64 { return k - AbsoluteZero }

// PartialPressure returns the vapor partial pressure (kPa) for a humidity
// ratio W at total pressure P: pv = W*P/(Epsilon + W).
func PartialPressure(W, P float64) float64 {
	return W * P / (Epsilon + W)
}

// HumidityRatioFromPv returns the humidity ratio for a vapor partial
// pressure pv at total pressure P: W = Epsilon*pv/(P - pv).
func HumidityRatioFromPv(pv, P float64) float64 {
	return Epsilon * pv / (P - pv)
}

// RHFromW returns the relative humidity implied by a humidity ratio W at
// temperature T (with saturation pressure psat) and total pressure P:
// phi = W*P / ((Epsilon + W)*psat).
func RHFromW(W, P, psat float64) float64 {
	return W * P / ((Epsilon + W) * psat)
}

// MoleFraction returns the vapor mole fraction from a humidity ratio W:
// xv = W/(Epsilon + W). Dalton's law then gives pv = xv*P.
func MoleFraction(W float64) float64 {
	return W / (Epsilon + W)
}

// IsZeroish reports whether a float is negligible compared to its context,
// used to guard divisions and bisection bounds.
func IsZeroish(x float64) bool {
	return math.Abs(x) < 1e-12
}
