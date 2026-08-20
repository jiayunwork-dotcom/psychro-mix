package mix

import (
	"psychro-mix/internal/state"
)

// Conserved returns the water-vapor mass residual and the enthalpy residual
// between the two inlets and the mixture, both per unit mixture dry-air flow.
// For a correct adiabatic mixture both residuals are zero within tolerance:
//
//	vapor:  m1*W1 + m2*W2 - (m1+m2)*Wm
//	enthalpy: m1*h1 + m2*h2 - (m1+m2)*Hm
func Conserved(in MixIn, r Result) (vaporResidual, enthalpyResidual float64, err error) {
	sa, err := state.Derive(state.Input{T: in.A.T, P: in.A.P, Hum: in.A.Hum})
	if err != nil {
		return 0, 0, err
	}
	sb, err := state.Derive(state.Input{T: in.B.T, P: in.B.P, Hum: in.B.Hum})
	if err != nil {
		return 0, 0, err
	}
	m1, m2 := in.A.MDA, in.B.MDA
	vaporIn := m1*sa.W + m2*sb.W
	vaporOut := (m1 + m2) * r.Wm
	hIn := m1*sa.H + m2*sb.H
	hOut := (m1 + m2) * r.Hm
	return vaporIn - vaporOut, hIn - hOut, nil
}

// DryAirTotal returns the combined dry-air mass flow of the two inlets.
func DryAirTotal(in MixIn) float64 {
	return in.A.MDA + in.B.MDA
}
