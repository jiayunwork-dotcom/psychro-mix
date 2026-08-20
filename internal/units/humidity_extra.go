package units

// AbsoluteHumidity returns the vapor mass per unit moist-air volume
// (kg_v/m³) at temperature T (°C), humidity ratio W and pressure P (kPa):
//
//	rho_v = pv / (Rv * (T + 273.15))
//
// where pv = W*P/(Epsilon + W) is the vapor partial pressure.
func AbsoluteHumidity(T, W, P float64) float64 {
	pv := PartialPressure(W, P)
	return pv / (Rv * CToK(T))
}

// DegreeOfSaturation returns the degree of saturation mu = W/Ws, the ratio of
// the actual humidity ratio to the saturation humidity ratio at the same
// temperature and pressure. It is always <= 1 for a non-fogging state and is
// related to but distinct from relative humidity.
func DegreeOfSaturation(W, Ws float64) float64 {
	if Ws == 0 {
		return 0
	}
	return W / Ws
}

// HumidityRatioFromAbsolute returns the humidity ratio corresponding to an
// absolute humidity rho_v (kg_v/m³) at temperature T (°C) and pressure P
// (kPa). It inverts AbsoluteHumidity:
//
//	W = rho_v * Rv * (T + 273.15) * (Epsilon + W) / P
//
// which is linear in W and solved directly.
func HumidityRatioFromAbsolute(rhoV, T, P float64) float64 {
	num := rhoV * Rv * CToK(T)
	den := P - num
	if den == 0 {
		return 0
	}
	return (Epsilon * num) / den
}

// VaporMassFraction returns the mass fraction of vapor in the moist air
// (kg_v per kg moist air): x_v_mass = W/(1 + W).
func VaporMassFraction(W float64) float64 {
	return W / (1 + W)
}
