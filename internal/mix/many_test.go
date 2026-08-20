package mix

import (
	"testing"

	"psychro-mix/internal/state"
)

func TestMixManyMatchesTwoStream(t *testing.T) {
	in := sampleMix()
	r2, err := Mix(in)
	if err != nil {
		t.Fatalf("two-stream mix error: %v", err)
	}
	streams := []StreamIn{in.A, in.B}
	rN, err := MixMany(streams)
	if err != nil {
		t.Fatalf("many-stream mix error: %v", err)
	}
	if !approxMix(rN.Wm, r2.Wm, 1e-9) || !approxMix(rN.Tm, r2.Tm, 1e-9) {
		t.Errorf("MixMany disagrees with Mix: %+v vs %+v", rN, r2)
	}
}

func TestMixManyPressureMismatch(t *testing.T) {
	streams := []StreamIn{
		{MDA: 1, T: 25, P: 101.325, Hum: state.Humidity{Mode: state.ModeRH, RH: 0.5}},
		{MDA: 1, T: 25, P: 90.0, Hum: state.Humidity{Mode: state.ModeRH, RH: 0.5}},
	}
	_, err := MixMany(streams)
	if err == nil {
		t.Errorf("MixMany should reject mismatched pressures")
	}
}

func TestMixtureReportConserves(t *testing.T) {
	in := sampleMix()
	res, streams, err := MixtureReport(in)
	if err != nil {
		t.Fatalf("report error: %v", err)
	}
	vaporIn := TotalVaporFlow(streams)
	vaporOut := (in.A.MDA + in.B.MDA) * res.Wm
	if !approxMix(vaporIn, vaporOut, 1e-9) {
		t.Errorf("report vapor flow not conserved: in=%v out=%v", vaporIn, vaporOut)
	}
	enthIn := TotalEnthalpyFlow(streams)
	enthOut := (in.A.MDA + in.B.MDA) * res.Hm
	if !approxMix(enthIn, enthOut, 1e-9) {
		t.Errorf("report enthalpy flow not conserved: in=%v out=%v", enthIn, enthOut)
	}
}
