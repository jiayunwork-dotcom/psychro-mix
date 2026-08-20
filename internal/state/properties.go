package state

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// SaturationHumidityRatio returns the saturation humidity ratio Ws at
// temperature T and pressure P, delegating to the saturation package.
func SaturationHumidityRatio(T, P float64) float64 {
	return sat.SaturationHumidityRatio(T, P)
}

// DegreeOfSaturation returns mu = W/Ws(T, P) for a state.
func DegreeOfSaturation(T, W, P float64) float64 {
	ws := sat.SaturationHumidityRatio(T, P)
	return units.DegreeOfSaturation(W, ws)
}

// AbsoluteHumidity returns the vapor mass per volume (kg_v/m³) of the state.
func AbsoluteHumidity(T, W, P float64) float64 {
	return units.AbsoluteHumidity(T, W, P)
}

// VaporPressure returns the vapor partial pressure (kPa) of the state.
func VaporPressure(T, W, P float64) float64 {
	return units.PartialPressure(W, P)
}

// StateFromTW builds a full Result directly from a dry-bulb temperature, a
// humidity ratio and a pressure, without going through a humidity descriptor.
// It is the natural primitive that Derive ultimately computes; the humidity
// descriptor only chooses how W is first obtained.
func StateFromTW(T, W, P float64) (Result, error) {
	if err := sat.PositiveTemperature(T); err != nil {
		return Result{}, err
	}
	if err := sat.PositivePressure(P); err != nil {
		return Result{}, err
	}
	td, err := DewPointFromState(T, W, P)
	if err != nil {
		return Result{}, err
	}
	phi, err := RHFromState(T, W, P)
	if err != nil {
		return Result{}, err
	}
	twb, err := WetBulbFromState(T, W, P)
	if err != nil {
		return Result{}, err
	}
	return Result{
		T:    T,
		P:    P,
		W:    W,
		H:    units.Enthalpy(T, W),
		V:    units.SpecificVolume(T, W, P),
		Twb:  twb,
		Tdew: td,
		Phi:  phi,
	}, nil
}

// SaturatedState returns the saturated (phi = 1) state at temperature T and
// pressure P.
func SaturatedState(T, P float64) (Result, error) {
	ws := sat.SaturationHumidityRatio(T, P)
	return StateFromTW(T, ws, P)
}
