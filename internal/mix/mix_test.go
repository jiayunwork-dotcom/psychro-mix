package mix

import (
	"math"
	"testing"

	"psychro-mix/internal/state"
)

func approxMix(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < tol
}

func sampleMix() MixIn {
	return MixIn{
		A: StreamIn{MDA: 1.0, T: 25, P: 101.325, Hum: state.Humidity{Mode: state.ModeRH, RH: 0.5}},
		B: StreamIn{MDA: 2.0, T: 10, P: 101.325, Hum: state.Humidity{Mode: state.ModeRH, RH: 0.8}},
	}
}

func TestMixConservesVaporMass(t *testing.T) {
	in := sampleMix()
	r, err := Mix(in)
	if err != nil {
		t.Fatalf("mix error: %v", err)
	}
	vap, _, err := Conserved(in, r)
	if err != nil {
		t.Fatalf("conserved error: %v", err)
	}
	if math.Abs(vap) > 1e-9 {
		t.Errorf("vapor mass not conserved, residual=%v", vap)
	}
}

func TestMixConservesEnthalpy(t *testing.T) {
	in := sampleMix()
	r, err := Mix(in)
	if err != nil {
		t.Fatalf("mix error: %v", err)
	}
	_, enth, err := Conserved(in, r)
	if err != nil {
		t.Fatalf("conserved error: %v", err)
	}
	if math.Abs(enth) > 1e-9 {
		t.Errorf("enthalpy not conserved, residual=%v", enth)
	}
}

func TestMixRecipeMagnitude(t *testing.T) {
	in := sampleMix()
	r, err := Mix(in)
	if err != nil {
		t.Fatalf("mix error: %v", err)
	}
	if !approxMix(r.Wm, 0.00735, 1e-4) {
		t.Errorf("Wm mismatch: got %v want ~0.00735", r.Wm)
	}
	if !approxMix(r.Hm, 33.70, 1e-2) {
		t.Errorf("hm mismatch: got %v want ~33.70", r.Hm)
	}
	if !approxMix(r.Tm, 15.03, 1e-2) {
		t.Errorf("Tm mismatch: got %v want ~15.03", r.Tm)
	}
}

func TestMixZeroFlowA(t *testing.T) {
	in := sampleMix()
	in.A.MDA = 0
	r, err := Mix(in)
	if err != nil {
		t.Fatalf("mix error: %v", err)
	}
	sb, err := state.Derive(state.Input{T: in.B.T, P: in.B.P, Hum: in.B.Hum})
	if err != nil {
		t.Fatalf("derive B error: %v", err)
	}
	if math.Abs(r.Wm-sb.W) > 1e-9 || math.Abs(r.Tm-sb.T) > 1e-9 {
		t.Errorf("with A flow 0, mixture must equal B: got Wm=%v Tm=%v", r.Wm, r.Tm)
	}
}

func TestMixPressureMismatch(t *testing.T) {
	in := sampleMix()
	in.B.P = 90.0
	_, err := Mix(in)
	if err == nil {
		t.Errorf("different stream pressures should error")
	}
}

func TestMixNegativeFlow(t *testing.T) {
	in := sampleMix()
	in.A.MDA = -1
	_, err := Mix(in)
	if err == nil {
		t.Errorf("negative flow should error")
	}
}
