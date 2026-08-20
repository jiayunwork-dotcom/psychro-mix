package sat

import "math"

// GoffGratchPsat evaluates the Goff–Gratch correlation for the saturation
// vapor pressure over liquid water (kPa) at temperature Tc (°C). It is
// implemented for reference and comparison only and is NOT the correlation
// used by the rest of the project.
//
// The formula is expressed over the boiling point (373.16 K) and returns
// pressure in hPa, which is converted to kPa by the final divide-by-ten.
func GoffGratchPsat(Tc float64) float64 {
	T := Tc + 273.15
	if T <= 0 {
		return 0
	}
	const ts = 373.16 // boiling point of water, K
	ratio := ts / T
	l := -7.90298*(ratio-1) +
		5.02808*math.Log10(ratio) -
		1.3816e-7*(math.Pow(10, 11.344*(1-T/ts))-1) +
		8.1328e-3*(math.Pow(10, -3.49149*(ratio-1))-1) +
		math.Log10(1013.246)
	return math.Pow(10, l) / 10.0
}

// GoffVsMagnus returns both correlations at Tc so callers can quantify how
// far apart the two pinned saturation models are over a temperature range.
func GoffVsMagnus(Tc float64) (goff, magnus float64) {
	return GoffGratchPsat(Tc), MagnusPsat(Tc)
}
