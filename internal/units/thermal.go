package units

// MoistAirCp returns the specific heat of moist air at constant pressure
// (kJ/(kg_da·K)) as a humidity-ratio-weighted sum of the dry-air and vapor
// specific heats:
//
//	Cp = CpDA + W*CpV
func MoistAirCp(W float64) float64 {
	return CpDA + W*CpV
}

// MoistAirGasConstant returns the specific gas constant of the moist-air
// mixture (kJ/(kg_da·K)):
//
//	Rm = Rda * (1 + VaporRatio*W) / (1 + W)
//
// It collapses to Rda when W = 0.
func MoistAirGasConstant(W float64) float64 {
	return Rda * (1 + VaporRatio*W) / (1 + W)
}

// MoistAirDensityFromParts returns the moist-air density (kg_da/m³) from the
// dry-air and vapor partial pressures using the ideal-gas mixture law:
//
//	rho = (Pda/(Rda*Tk)) + (pv/(Rv*Tk))
//
// where Pda = P - pv and Tk = T + 273.15.
func MoistAirDensityFromParts(P, pv, T float64) float64 {
	tk := CToK(T)
	return (P-pv)/(Rda*tk) + pv/(Rv*tk)
}

// HeatCapacityRatio returns the ratio of the moist-air gas constant to its
// specific heat, cp/R, a quantity that appears in isentropic relations.
func HeatCapacityRatio(W float64) float64 {
	return MoistAirCp(W) / MoistAirGasConstant(W)
}

// LatentHeatAt returns the latent heat of vaporization (kJ/kg) at temperature
// T (°C) using the linear approximation around the 0 °C reference:
//
//	hfg(T) = Hfg0 - (CpV - CWater) * T
//
// which keeps the enthalpy model internally consistent.
func LatentHeatAt(T float64) float64 {
	return Hfg0 - (CpV - CWater) * T
}
