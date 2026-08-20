package units

// Temperature scales handled by the repository. The native scale is Celsius;
// Fahrenheit and Kelvin helpers are provided for input/output convenience and
// all convert through Celsius so the saturation and state relations only ever
// see Celsius.

// CToF converts Celsius to Fahrenheit.
func CToF(c float64) float64 { return c*9.0/5.0 + 32.0 }

// FToC converts Fahrenheit to Celsius.
func FToC(f float64) float64 { return (f - 32.0) * 5.0 / 9.0 }

// KToF converts Kelvin to Fahrenheit.
func KToF(k float64) float64 { return CToF(KToC(k)) }

// FToK converts Fahrenheit to Kelvin.
func FToK(f float64) float64 { return CToK(FToC(f)) }
