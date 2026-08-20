package units

// Enthalpy returns the moist-air specific enthalpy (kJ/kg_da) at dry-bulb
// temperature T (°C) and humidity ratio W:
//
//	h = CpDA*T + W*(Hfg0 + CpV*T)
//
// The reference (h = 0) is dry air and liquid water at 0 °C.
func Enthalpy(T, W float64) float64 {
	return CpDA*T + applyLatent(W*(Hfg0+CpV*T))
}

// TemperatureFromEnthalpy inverts Enthalpy, returning the dry-bulb
// temperature (°C) that yields enthalpy h at humidity ratio W:
//
//	T = (h - Hfg0*W) / (CpDA + CpV*W)
func TemperatureFromEnthalpy(h, W float64) float64 {
	return (h - Hfg0*W) / (CpDA + CpV*W)
}

// SpecificVolume returns the moist-air specific volume (m³/kg_da) at
// temperature T (°C), humidity ratio W and total pressure P (kPa):
//
//	v = Rda * (T + 273.15) * (1 + VaporRatio*W) / P
func SpecificVolume(T, W, P float64) float64 {
	return Rda * CToK(T) * (1 + VaporRatio*W) / P
}

// Density returns the moist-air density (kg_da/m³) at T, W, P, the inverse
// of SpecificVolume.
func Density(T, W, P float64) float64 {
	return P / (Rda * CToK(T) * (1 + VaporRatio*W))
}
