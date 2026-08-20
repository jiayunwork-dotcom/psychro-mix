package units

import "testing"

func approxUnits(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func TestEnthalpyAtReference(t *testing.T) {
	h := Enthalpy(0, 0)
	if h != 0 {
		t.Errorf("enthalpy at 0C, dry air = 0, got %v", h)
	}
}

func TestEnthalpyMagnitude(t *testing.T) {
	h := Enthalpy(25, 0.01)
	want := 1.006*25 + 0.01*(2501+1.86*25)
	if !approxUnits(h, want, 1e-9) {
		t.Errorf("enthalpy mismatch: got %v want %v", h, want)
	}
}

func TestSpecificVolumeMagnitude(t *testing.T) {
	v := SpecificVolume(25, 0.01, 101.325)
	if v < 0.80 || v > 0.90 {
		t.Errorf("specific volume at 25C, W=0.01, 1 atm should be ~0.86, got %v", v)
	}
}

func TestTemperatureFromEnthalpyRoundTrip(t *testing.T) {
	h := Enthalpy(30, 0.012)
	T := TemperatureFromEnthalpy(h, 0.012)
	if !approxUnits(T, 30, 1e-9) {
		t.Errorf("enthalpy round trip failed: got T=%v want 30", T)
	}
}

func TestPartialPressureAndBack(t *testing.T) {
	W := 0.00988
	P := 101.325
	pv := PartialPressure(W, P)
	back := HumidityRatioFromPv(pv, P)
	if !approxUnits(back, W, 1e-9) {
		t.Errorf("W->pv->W round trip failed: got %v want %v", back, W)
	}
}
