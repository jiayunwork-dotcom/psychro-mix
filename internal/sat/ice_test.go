package sat

import (
	"math"
	"testing"
)

func approxIce(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func TestIceSaturationAtZero(t *testing.T) {
	if !approxIce(MagnusIcePsat(0), IceMagnusC, 1e-9) {
		t.Errorf("ice Psat(0) should equal C=%v, got %v", IceMagnusC, MagnusIcePsat(0))
	}
}

func TestIceBelowWaterAtSubzero(t *testing.T) {
	ice := MagnusIcePsat(-10)
	water := MagnusPsat(-10)
	if ice >= water {
		t.Errorf("over ice Psat should be below over water Psat at -10C: ice=%v water=%v", ice, water)
	}
}

func TestSelectPsatInverseRoundTrip(t *testing.T) {
	for _, T := range []float64{-20, -5, 5, 20} {
		pv := SelectPsat(T)
		back, err := SelectPsatInverse(pv)
		if err != nil {
			t.Fatalf("inverse error at T=%v: %v", T, err)
		}
		if !approxIce(back, T, 1e-6) {
			t.Errorf("select inverse round trip failed at T=%v: got %v", T, back)
		}
	}
}

func TestSaturationHumidityRatioFinite(t *testing.T) {
	ws := SaturationHumidityRatio(25, 101.325)
	if ws <= 0 || math.IsNaN(ws) {
		t.Errorf("Ws(25C,1atm) must be positive, got %v", ws)
	}
}
