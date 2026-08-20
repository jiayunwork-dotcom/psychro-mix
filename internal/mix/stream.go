// Package mix performs adiabatic mixing of two moist-air streams. Each stream
// is described by a dry-air mass flow and a single humidity descriptor; the
// package derives each stream's full state and then combines them so that both
// water-vapor mass and moist-air enthalpy are conserved.
//
// The mixture state is found by mass-weighting the humidity ratio and the
// enthalpy by dry-air mass flow (never by temperature), recovering the mixture
// temperature from the enthalpy balance, and recomputing the mixture relative
// humidity from (Tm, Wm, P). This is the only physically correct mixture for
// the moist-air model.
package mix

import "psychro-mix/internal/state"

// StreamIn is one mixing inlet: a dry-air mass flow (kg_da/s or any
// consistent unit) plus a full humidity-state input.
type StreamIn struct {
	MDA  float64         `json:"mda"`
	T    float64         `json:"t"`
	P    float64         `json:"p"`
	Hum  state.Humidity  `json:"humidity"`
}

// MixIn is a two-stream mixing request.
type MixIn struct {
	A StreamIn `json:"a"`
	B StreamIn `json:"b"`
}

// Result is the adiabatic mixture. Tm, Wm, Hm, Phim are the mixture dry-bulb
// temperature, humidity ratio, enthalpy and relative humidity; A and B are the
// derived inlet states for display and cross-checking.
type Result struct {
	P    float64      `json:"p"`
	Tm   float64      `json:"tm"`
	Wm   float64      `json:"wm"`
	Hm   float64      `json:"hm"`
	Phim float64      `json:"phim"`
	A    state.Result `json:"a"`
	B    state.Result `json:"b"`
}

// String renders the mixture compactly for CLI output.
func (r Result) String() string {
	return "P=" + f2(r.P) + "kPa  Tm=" + f2(r.Tm) + "°C  Wm=" + f5(r.Wm) +
		"  hm=" + f2(r.Hm) + "  phim=" + f3(r.Phim)
}
