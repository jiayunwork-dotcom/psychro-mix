package state

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// HumidityRatio resolves the humidity ratio W (kg/kg) from the humidity
// descriptor carried by in, applying the model-domain validation rules:
//
//   - RH mode: phi must be in [0, 1]; the saturated partial pressure
//     phi*Psat(T) must stay below P (else the liquid boils).
//   - Tdew mode: Psat(Tdew) must stay below P; a dew point above the dry
//     bulb would imply phi > 1 and is rejected.
//   - Twb mode: the wet bulb must not exceed the dry bulb; W is then obtained
//     from the adiabatic-saturation (Carrier) relation.
func HumidityRatio(in Input) (float64, error) {
	switch in.Hum.Mode {
	case ModeRH:
		if in.Hum.RH < 0 || in.Hum.RH > 1 {
			return 0, sat.ErrRHOutOfRange
		}
		psat := sat.Psat(in.T)
		if err := sat.BelowBoiling(psat*in.Hum.RH, in.P); err != nil {
			return 0, err
		}
		pv := in.Hum.RH * psat
		return units.HumidityRatioFromPv(pv, in.P), nil

	case ModeTdew:
		td := in.Hum.Tdew
		if td > in.T {
			return 0, sat.ErrOutOfModel
		}
		psat := sat.Psat(td)
		if err := sat.BelowBoiling(psat, in.P); err != nil {
			return 0, err
		}
		return units.HumidityRatioFromPv(psat, in.P), nil

	case ModeTwb:
		twb := in.Hum.Twb
		if twb > in.T {
			return 0, sat.ErrTwbAboveDry
		}
		if twb == in.T {
			// Saturated: W equals the saturation humidity at T.
			psat := sat.Psat(in.T)
			if err := sat.BelowBoiling(psat, in.P); err != nil {
				return 0, err
			}
			return units.HumidityRatioFromPv(psat, in.P), nil
		}
		return WetBulbToHumidity(in.T, in.P, twb), nil

	default:
		return 0, sat.ErrHumidityUnknown
	}
}

// RHFromState returns the relative humidity implied by a humidity ratio W at
// temperature T and pressure P: phi = W*P/((Epsilon + W)*Psat(T)). It returns
// ErrOutOfModel when the implied phi leaves [0, 1].
func RHFromState(T, W, P float64) (float64, error) {
	psat := sat.Psat(T)
	phi := units.RHFromW(W, P, psat)
	if phi < 0 || phi > 1 {
		return dropPhi(phi, sat.ErrOutOfModel)
	}
	return phi, nil
}
