package mix

import (
	"psychro-mix/internal/state"
)

// StreamReport summarises one inlet for display and auditing: its derived
// state together with the associated dry-air and vapor mass flows.
type StreamReport struct {
	Derived     state.Result `json:"derived"`
	MDA         float64      `json:"mda"`
	VaporFlow   float64      `json:"vapor_flow"`
	EnthalpyFlow float64     `json:"enthalpy_flow"`
}

// MixtureReport returns a per-stream breakdown of the mixture so a caller can
// verify, stream by stream, that vapor mass and enthalpy are conserved.
func MixtureReport(in MixIn) (mixResult Result, streams []StreamReport, err error) {
	mixResult, err = Mix(in)
	if err != nil {
		return Result{}, nil, err
	}
	sa, err := state.Derive(state.Input{T: in.A.T, P: in.A.P, Hum: in.A.Hum})
	if err != nil {
		return Result{}, nil, err
	}
	sb, err := state.Derive(state.Input{T: in.B.T, P: in.B.P, Hum: in.B.Hum})
	if err != nil {
		return Result{}, nil, err
	}
	streams = []StreamReport{
		{Derived: sa, MDA: in.A.MDA, VaporFlow: in.A.MDA * sa.W, EnthalpyFlow: in.A.MDA * sa.H},
		{Derived: sb, MDA: in.B.MDA, VaporFlow: in.B.MDA * sb.W, EnthalpyFlow: in.B.MDA * sb.H},
	}
	return mixResult, streams, nil
}

// TotalVaporFlow sums the inlet vapor mass flows.
func TotalVaporFlow(streams []StreamReport) float64 {
	var s float64
	for _, r := range streams {
		s += r.VaporFlow
	}
	return s
}

// TotalEnthalpyFlow sums the inlet enthalpy flows.
func TotalEnthalpyFlow(streams []StreamReport) float64 {
	var s float64
	for _, r := range streams {
		s += r.EnthalpyFlow
	}
	return s
}
