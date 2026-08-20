package state

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// DewPointFromState returns the dew-point temperature (°C) for a state
// defined by dry-bulb T, humidity ratio W and pressure P. The vapor partial
// pressure is pv = W*P/(Epsilon + W) and the dew point is the temperature at
// which the saturation pressure equals pv (Psat(Tdew) = pv).
func DewPointFromState(T, W, P float64) (float64, error) {
	pv := units.PartialPressure(W, P)
	if pv <= 0 {
		return 0, sat.ErrOutOfModel
	}
	if pv >= P {
		return 0, sat.ErrOutOfModel
	}
	return sat.InverseMagnus(pv)
}

// DewPointFromRH returns the dew point (°C) directly from a relative humidity
// phi at temperature T and pressure P, without an intermediate humidity
// ratio. It is the inverse path used to cross-check the RH-input and
// dew-point-input routes against each other.
func DewPointFromRH(T, P, phi float64) (float64, error) {
	if phi < 0 || phi > 1 {
		return 0, sat.ErrRHOutOfRange
	}
	pv := phi * sat.Psat(T)
	if pv >= P {
		return 0, sat.ErrOutOfModel
	}
	return sat.InverseMagnus(pv)
}
