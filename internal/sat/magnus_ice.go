package sat

import "math"

// Magnus–Tetens coefficients for the saturation vapor pressure over ice.
// The form mirrors the liquid-water correlation but uses the ice constants,
// valid for roughly -80 °C < T < 0 °C. These are provided so cold-air states
// can use the physically correct surface; the default Psat still selects the
// liquid-water correlation above 0 °C.
const (
	IceMagnusA = 21.87
	IceMagnusB = 265.5
	IceMagnusC = 0.61078 // kPa at 0 °C, continuous with the water value
)

// MagnusIcePsat evaluates the Magnus–Tetens correlation over ice (kPa) at
// temperature Tc (°C):
//
//	Psat_ice(T) = C * exp( A*T / (T + B) )
func MagnusIcePsat(Tc float64) float64 {
	return IceMagnusC * math.Exp(IceMagnusA*Tc/(Tc+IceMagnusB))
}

// SelectPsat chooses the liquid-water correlation above 0 °C and the ice
// correlation at or below 0 °C, matching the usual psychrometric convention
// for the saturation surface. The default sat.Psat always uses liquid water;
// callers that need the temperature-dependent surface use this.
func SelectPsat(Tc float64) float64 {
	if Tc <= 0 {
		return MagnusIcePsat(Tc)
	}
	return MagnusPsat(Tc)
}

// SelectPsatInverse inverts SelectPsat. Because the two branches meet
// continuously at 0 °C it is safe to delegate to the water inverse above 0
// and the ice inverse below 0; here we simply use the water inverse for all
// positive pressures and the ice branch below freezing.
func SelectPsatInverse(pv float64) (float64, error) {
	if pv <= 0 {
		return 0, ErrOutOfModel
	}
	if pv >= IceMagnusC {
		return InverseMagnus(pv)
	}
	l := math.Log(pv / IceMagnusC)
	denom := IceMagnusA - l
	if denom <= 0 {
		return 0, ErrOutOfModel
	}
	return IceMagnusB * l / denom, nil
}
