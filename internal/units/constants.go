// Package units holds the shared gas constants and unit conventions used by
// every other package in psychro-mix. All moisture-air relations in this
// repository must go through these constants so that the saturation, state
// and mixing subsystems never disagree about what a number means.
//
// Pinned conventions:
//   - Temperature is entered in degrees Celsius (°C). Kelvin is derived by
//     adding AbsoluteZero (273.15).
//   - Pressure is entered in kilopascals (kPa). Standard atmosphere = 101.325.
//   - Energy / enthalpy is in kilojoules (kJ). Enthalpy is expressed per
//     kilogram of dry air (kJ/kg_da).
//   - Humidity ratio W is kilograms of vapor per kilogram of dry air
//     (kg_v/kg_da), a dimensionless ratio.
package units

// AbsoluteZero converts Celsius to Kelvin by addition.
const AbsoluteZero = 273.15

// StandardPressure is the reference sea-level pressure in kPa.
const StandardPressure = 101.325

// Specific gas constants (kJ/(kg·K)).
const (
	Rda = 0.287  // dry air
	Rv  = 0.4615 // water vapor
)

// Epsilon is the ratio Rda/Rv and is the coefficient linking vapor partial
// pressure to humidity ratio: W = Epsilon * pv / (P - pv).
const Epsilon = Rda / Rv

// Thermal properties of the psychrometric model (kJ, °C).
const (
	CpDA  = 1.006  // specific heat of dry air
	CpV   = 1.86   // specific heat of water vapor
	Hfg0  = 2501.0 // latent heat of vaporization at 0 °C
	CWater = 4.186 // specific heat of liquid water
)

// VaporRatio is Rv/Rda, used in the specific-volume factor (1 + VaporRatio*W).
const VaporRatio = Rv / Rda
