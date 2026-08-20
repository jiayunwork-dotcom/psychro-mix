package state

import "psychro-mix/internal/units"

// Enthalpy returns the moist-air specific enthalpy (kJ/kg_da) at temperature
// T (°C) and humidity ratio W, delegating to the shared units relation.
func Enthalpy(T, W float64) float64 {
	return units.Enthalpy(T, W)
}

// SpecificVolume returns the moist-air specific volume (m³/kg_da) at T, W, P,
// delegating to the shared units relation.
func SpecificVolume(T, W, P float64) float64 {
	return units.SpecificVolume(T, W, P)
}

// Density returns the moist-air density (kg_da/m³) at T, W, P.
func Density(T, W, P float64) float64 {
	return units.Density(T, W, P)
}
