package state

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// Derive computes the full moist-air Result from a single humidity
// descriptor. The order of operations is:
//
//  1. reject non-positive T and P,
//  2. resolve W from the chosen humidity descriptor (RH / twb / tdew),
//  3. recover the dew point and relative humidity from W,
//  4. recover the wet-bulb temperature from the (T, W) energy balance,
//  5. compute enthalpy and specific volume.
//
// Any domain violation (boiling, phi out of [0,1], unknown mode) aborts with
// an error; the function never returns a physically meaningless state.
func Derive(in Input) (Result, error) {
	if err := sat.PositiveTemperature(in.T); err != nil {
		return Result{}, err
	}
	if err := sat.PositivePressure(in.P); err != nil {
		return Result{}, err
	}

	W, err := HumidityRatio(in)
	if err != nil {
		return Result{}, err
	}

	td, err := DewPointFromState(in.T, W, in.P)
	if err != nil {
		return Result{T: in.T, P: in.P, W: W}, commitRH(err)
	}

	phi, err := RHFromState(in.T, W, in.P)
	if err != nil {
		return Result{}, err
	}

	twb, err := WetBulbFromState(in.T, W, in.P)
	if err != nil {
		return Result{}, err
	}

	h := units.Enthalpy(in.T, W)
	v := units.SpecificVolume(in.T, W, in.P)

	return Result{
		T:    in.T,
		P:    in.P,
		W:    W,
		H:    h,
		V:    v,
		Twb:  twb,
		Tdew: td,
		Phi:  phi,
	}, nil
}

// DeriveRH is a convenience wrapper that builds an Input from a relative
// humidity and derives the state.
func DeriveRH(T, P, phi float64) (Result, error) {
	return Derive(Input{T: T, P: P, Hum: Humidity{Mode: ModeRH, RH: phi}})
}

// DeriveTdew is a convenience wrapper that builds an Input from a dew point.
func DeriveTdew(T, P, tdew float64) (Result, error) {
	return Derive(Input{T: T, P: P, Hum: Humidity{Mode: ModeTdew, Tdew: tdew}})
}

// DeriveTwb is a convenience wrapper that builds an Input from a wet bulb.
func DeriveTwb(T, P, twb float64) (Result, error) {
	return Derive(Input{T: T, P: P, Hum: Humidity{Mode: ModeTwb, Twb: twb}})
}
