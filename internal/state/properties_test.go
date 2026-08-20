package state

import (
	"math"
	"testing"
)

func approxProp(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func TestStateFromTWMatchesRH(t *testing.T) {
	r1, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	r2, err := StateFromTW(25, r1.W, 101.325)
	if err != nil {
		t.Fatalf("StateFromTW error: %v", err)
	}
	if math.Abs(r1.W-r2.W) > 1e-9 || math.Abs(r1.Tdew-r2.Tdew) > 1e-9 {
		t.Errorf("StateFromTW disagrees with RH path: %+v vs %+v", r1, r2)
	}
}

func TestDegreeOfSaturationAtRH(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	mu := DegreeOfSaturation(r.T, r.W, r.P)
	// mu = phi * Psat / (phi*Psat + (1-phi)*P/(1+...)) approx phi for low W
	if mu <= 0 || mu > 1 {
		t.Errorf("degree of saturation must be in (0,1], got %v", mu)
	}
}

func TestWetBulbNewtonCrossCheck(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	ok, err := WetBulbCrossCheck(r.T, r.W, r.P, 1e-4)
	if err != nil {
		t.Fatalf("cross check error: %v", err)
	}
	if !ok {
		t.Errorf("bisection and Newton wet-bulb recoveries disagree")
	}
}

func TestAbsoluteHumidityPositive(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	ah := AbsoluteHumidity(r.T, r.W, r.P)
	if ah <= 0 {
		t.Errorf("absolute humidity must be positive, got %v", ah)
	}
}
