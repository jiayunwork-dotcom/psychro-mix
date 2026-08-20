package state

import (
	"math"
	"testing"
)

func approxState(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func TestDeriveRHKnownState(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	if !approxState(r.W, 0.00988, 1e-4) {
		t.Errorf("W mismatch: got %v want ~0.00988", r.W)
	}
	if !approxState(r.H, 50.32, 0.05) {
		t.Errorf("h mismatch: got %v want ~50.32", r.H)
	}
	if !approxState(r.Tdew, 13.87, 0.02) {
		t.Errorf("Tdew mismatch: got %v want ~13.87", r.Tdew)
	}
	if !approxState(r.Phi, 0.5, 1e-6) {
		t.Errorf("phi mismatch: got %v want 0.5", r.Phi)
	}
	if r.Twb <= r.Tdew || r.Twb >= r.T {
		t.Errorf("wet bulb should lie between dew point and dry bulb: twb=%v td=%v T=%v", r.Twb, r.Tdew, r.T)
	}
}

func TestRHDewPointAgreement(t *testing.T) {
	rel, err := RHDewPointAgreement(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("agreement error: %v", err)
	}
	if rel > 1e-6 {
		t.Errorf("RH and dew-point paths should agree on W, rel diff=%v", rel)
	}
}

func TestRisingDryBulbLowersPhi(t *testing.T) {
	W := 0.00988
	ok, err := RisingDryBulbLowersPhi(W, 101.325, 20, 30)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !ok {
		t.Errorf("raising dry bulb with fixed W must lower phi")
	}
}

func TestWetBulbBetweenDewAndDry(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	ok, err := WetBulbBetween(r.T, r.W, r.P)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !ok {
		t.Errorf("wet bulb must be between dew point and dry bulb")
	}
}

func TestIllegalRHOufOfRange(t *testing.T) {
	_, err := DeriveRH(25, 101.325, 1.5)
	if err == nil {
		t.Errorf("relative humidity > 1 should error")
	}
}

func TestTwbAboveDryBulbError(t *testing.T) {
	_, err := DeriveTwb(25, 101.325, 30)
	if err == nil {
		t.Errorf("wet bulb above dry bulb should error")
	}
}

func TestTwbAndRHConsistent(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	r2, err := DeriveTwb(25, 101.325, r.Twb)
	if err != nil {
		t.Fatalf("derive twb error: %v", err)
	}
	if math.Abs(r.W-r2.W) > 1e-4 {
		t.Errorf("wet-bulb path should recover the same W: %v vs %v", r.W, r2.W)
	}
}
