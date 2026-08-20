package sat

import (
	"math"
	"testing"
)

func approxSat(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func TestMagnusPsatAtZero(t *testing.T) {
	psat := MagnusPsat(0)
	if !approxSat(psat, MagnusC, 1e-9) {
		t.Errorf("Psat(0) should equal C=%v, got %v", MagnusC, psat)
	}
}

func TestMagnusPsatMonotonic(t *testing.T) {
	if MagnusPsat(50) <= MagnusPsat(25) {
		t.Errorf("saturation pressure must increase with temperature")
	}
}

func TestInverseMagnusRoundTrip(t *testing.T) {
	for _, T := range []float64{-10, 0, 10, 25, 40} {
		pv := MagnusPsat(T)
		back, err := InverseMagnus(pv)
		if err != nil {
			t.Fatalf("InverseMagnus(%v) error: %v", pv, err)
		}
		if !approxSat(back, T, 1e-6) {
			t.Errorf("inverse round trip failed at T=%v: got %v", T, back)
		}
	}
}

func TestBelowBoilingRejectsBoiling(t *testing.T) {
	if err := BelowBoiling(200, 1); err == nil {
		t.Errorf("Psat>=P should be out of model, got nil")
	}
	if err := BelowBoiling(1, 101.325); err != nil {
		t.Errorf("Psat<P should be valid, got %v", err)
	}
}

func TestGoffVsMagnusClose(t *testing.T) {
	g, m := GoffVsMagnus(25)
	if m <= 0 {
		t.Fatalf("magnus psat must be positive")
	}
	rel := math.Abs(g-m) / m
	if rel > 0.05 {
		t.Errorf("Goff and Magnus should agree within 5%% at 25C, got rel diff %v", rel)
	}
}
