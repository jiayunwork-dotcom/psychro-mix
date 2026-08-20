// Package sat computes the saturation vapor pressure of water and the
// supporting validation used by the state and mixing subsystems.
//
// Pinned choice: this repository uses the Magnus–Tetens (Tetens) correlation
// for the saturation vapor pressure over liquid water. The Goff–Gratch
// correlation is also implemented (see goff.go) but is not the default; it is
// provided so the relationship between the two correlations can be inspected
// and so the default choice is explicit rather than accidental.
//
// Magnus–Tetens (over water), valid for roughly -40 °C < T < 50 °C:
//
//	Psat(T) = C * exp( A*T / (T + B) )      [kPa, T in °C]
//
// Coefficients A, B, C and their units are documented in this file and in the
// repository README.
package sat

// Magnus–Tetens coefficients for saturation pressure over liquid water.
//   - A is dimensionless,
//   - B is in °C (temperature offset),
//   - C is the saturation pressure (kPa) at 0 °C.
const (
	MagnusA = 17.27
	MagnusB = 237.3
	MagnusC = 0.61078 // kPa at 0 °C
)

// Psat is the chosen saturation correlation. Every consumer in the project
// calls sat.Psat, so switching the pinned formula touches exactly one place.
func Psat(Tc float64) float64 {
	return MagnusPsat(Tc)
}
