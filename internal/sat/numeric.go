package sat

import "math"

// NumericPsatSlope estimates dPsat/dT at Tc by central finite differences of
// Psat. It is independent of the analytic MagnusSlope and is used to confirm
// the analytic derivative.
func NumericPsatSlope(Tc float64) float64 {
	h := 1e-4
	return (Psat(Tc+h) - Psat(Tc-h)) / (2 * h)
}

// NumericInversePsat recovers the temperature whose saturation pressure
// equals pv by Newton iteration on Psat, as an independent check of the
// closed-form InverseMagnus.
func NumericInversePsat(pv float64, guess float64) (float64, error) {
	if pv <= 0 {
		return 0, ErrOutOfModel
	}
	t := guess
	for i := 0; i < 100; i++ {
		f := Psat(t) - pv
		df := NumericPsatSlope(t)
		if df == 0 {
			break
		}
		step := f / df
		t -= step
		if math.Abs(step) < 1e-10 {
			break
		}
	}
	if t < -100 || t > 200 {
		return 0, ErrOutOfModel
	}
	return t, nil
}

// InverseCrossCheck confirms the closed-form and numeric dew-point inverses
// agree to within tol for a given vapor pressure.
func InverseCrossCheck(pv, guess, tol float64) (bool, error) {
	closed, err := InverseMagnus(pv)
	if err != nil {
		return false, err
	}
	num, err := NumericInversePsat(pv, guess)
	if err != nil {
		return false, err
	}
	return math.Abs(closed-num) <= tol, nil
}
