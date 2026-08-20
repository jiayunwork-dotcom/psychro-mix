// Package state derives the full moist-air state (humidity ratio, enthalpy,
// specific volume, wet-bulb and dew-point temperatures, relative humidity)
// from a dry-bulb temperature, a total pressure and exactly one humidity
// descriptor among relative humidity, wet-bulb temperature or dew-point
// temperature.
//
// All relations share the gas constants from the units package and the
// saturation correlation from the sat package, so there is a single source of
// truth for "what is W" and "what is Psat".
package state

// HumidityMode selects which of the three interchangeable humidity descriptors
// the caller supplied.
type HumidityMode string

const (
	ModeRH   HumidityMode = "rh"
	ModeTwb  HumidityMode = "twb"
	ModeTdew HumidityMode = "tdew"
)

// Humidity carries one of three descriptors. Exactly one of RH, Twb or Tdew
// is meaningful, selected by Mode.
type Humidity struct {
	Mode HumidityMode `json:"mode"`
	RH   float64      `json:"rh"`
	Twb  float64      `json:"twb"`
	Tdew float64      `json:"tdew"`
}

// Input is the complete request to derive a moist-air state.
type Input struct {
	T   float64   `json:"t"`
	P   float64   `json:"p"`
	Hum Humidity  `json:"humidity"`
}

// Result is the derived state. Every field is in the units pinned by the
// repository (°C, kPa, kJ/kg_da, m³/kg_da, kg/kg, [0,1]).
type Result struct {
	T    float64 `json:"t"`
	P    float64 `json:"p"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	V    float64 `json:"v"`
	Twb  float64 `json:"twb"`
	Tdew float64 `json:"tdew"`
	Phi  float64 `json:"phi"`
}

// String renders the result compactly for CLI output.
func (r Result) String() string {
	return "T=" + f2(r.T) + "°C P=" + f2(r.P) + "kPa W=" + f4(r.W) +
		" h=" + f2(r.H) + " v=" + f4(r.V) + " Twb=" + f2(r.Twb) +
		" Tdew=" + f2(r.Tdew) + " phi=" + f3(r.Phi)
}

func f2(x float64) string  { return trim(strconvFormat(x, 2)) }
func f3(x float64) string  { return trim(strconvFormat(x, 3)) }
func f4(x float64) string  { return trim(strconvFormat(x, 4)) }
