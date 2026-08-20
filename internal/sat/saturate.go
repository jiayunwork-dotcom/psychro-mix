package sat

import "psychro-mix/internal/units"

// SaturationHumidityRatio returns the saturation humidity ratio Ws (kg/kg)
// at temperature T (°C) and total pressure P (kPa) using the default liquid-
// water saturation correlation:
//
//	Ws = Epsilon * Psat(T) / (P - Psat(T))
func SaturationHumidityRatio(T, P float64) float64 {
	psat := Psat(T)
	if psat >= P {
		return 0
	}
	return units.HumidityRatioFromPv(psat, P)
}

// SaturationHumidityRatioIce returns the saturation humidity ratio over ice
// at sub-zero temperatures, used for cold-air states.
func SaturationHumidityRatioIce(T, P float64) float64 {
	psat := MagnusIcePsat(T)
	if psat >= P {
		return 0
	}
	return units.HumidityRatioFromPv(psat, P)
}

// RelativeHumidityFromW returns the relative humidity implied by a humidity
// ratio W at temperature T and pressure P, using the saturation humidity
// ratio: phi = W / Ws(T, P).
func RelativeHumidityFromW(T, W, P float64) float64 {
	ws := SaturationHumidityRatio(T, P)
	if ws == 0 {
		return 0
	}
	return W / ws
}

// SaturationTable returns a slice of (temperature, Psat) samples from Tlo to
// Thi with the given step, useful for inspecting the correlation shape.
func SaturationTable(Tlo, Thi, step float64) []struct{ T, Psat float64 } {
	if step <= 0 {
		step = 1
	}
	n := int((Thi-Tlo)/step) + 1
	out := make([]struct{ T, Psat float64 }, 0, n)
	for t := Tlo; t <= Thi+1e-9; t += step {
		out = append(out, struct{ T, Psat float64 }{t, Psat(t)})
	}
	return out
}
