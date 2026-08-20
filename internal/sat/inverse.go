package sat

import (
	"errors"
	"math"
)

// InverseMagnus returns the temperature (°C) whose Magnus saturation
// pressure equals the vapor partial pressure pv (kPa). It is the closed-form
// inverse of MagnusPsat and is used to recover the dew point from a known
// vapor partial pressure (Psat(Tdew) = pv).
//
// The inversion is algebraically exact:
//
//	T = B * ln(pv/C) / (A - ln(pv/C))
//
// It returns an error when pv is non-positive or so large that no real
// temperature exists (the argument of the logarithm exceeds A, i.e. the
// vapor pressure would require boiling the liquid).
func InverseMagnus(pv float64) (float64, error) {
	if pv <= 0 {
		return 0, errors.New("蒸汽分压必须为正")
	}
	l := math.Log(pv / MagnusC)
	denom := MagnusA - l
	if denom <= 0 {
		return 0, ErrOutOfModel
	}
	return MagnusB * l / denom, nil
}

// InverseBoundedMagnus is like InverseMagnus but additionally clamps the
// result into [lo, hi] °C. It is used where a temperature must lie within a
// known physical bracket (for example a dew point cannot exceed its dry bulb).
func InverseBoundedMagnus(pv, lo, hi float64) (float64, error) {
	t, err := InverseMagnus(pv)
	if err != nil {
		return 0, err
	}
	if t < lo {
		t = lo
	}
	if t > hi {
		t = hi
	}
	return t, nil
}
