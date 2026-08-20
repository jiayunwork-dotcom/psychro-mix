package sat

import "math"

// MagnusPsat evaluates the Magnus–Tetens correlation for the saturation
// vapor pressure (kPa) of water over liquid water at dry-bulb temperature
// Tc (°C):
//
//	Psat(T) = C * exp( A*T / (T + B) )
//
// The correlation is the workhorse of this repository; Psat delegates to it.
func MagnusPsat(Tc float64) float64 {
	return MagnusC * math.Exp(MagnusA*Tc/(Tc+MagnusB))
}

// MagnusSlope returns dPsat/dT (kPa/°C) of the Magnus correlation at Tc.
// It is the analytic derivative and is used by the wet-bulb iteration to
// linearise the saturation surface near the wet-bulb temperature.
func MagnusSlope(Tc float64) float64 {
	denom := Tc + MagnusB
	return MagnusC * math.Exp(MagnusA*Tc/denom) * (MagnusA * MagnusB) / (denom * denom)
}
