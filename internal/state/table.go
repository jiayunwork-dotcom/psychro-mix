package state

import (
	"psychro-mix/internal/sat"
	"psychro-mix/internal/units"
)

// PropertyRow is one entry of a saturation property table.
type PropertyRow struct {
	T   float64 // dry-bulb temperature, °C
	Psat float64 // saturation vapor pressure, kPa
	Ws  float64 // saturation humidity ratio, kg/kg
	Hs  float64 // saturated-state enthalpy, kJ/kg_da
}

// PropertyTable is an ordered list of PropertyRow keyed by temperature.
type PropertyTable []PropertyRow

// SaturationTable builds a saturation property table from Tlo to Thi with the
// given step at pressure P: for each temperature it reports the saturation
// vapor pressure, the saturation humidity ratio and the saturated enthalpy.
// It is a genuine tabulation utility for inspecting the model, not a fitted
// chart.
func SaturationTable(Tlo, Thi, step, P float64) PropertyTable {
	if step <= 0 {
		step = 1
	}
	n := int((Thi-Tlo)/step) + 1
	rows := make(PropertyTable, 0, n)
	for t := Tlo; t <= Thi+1e-9; t += step {
		psat := sat.Psat(t)
		ws := sat.SaturationHumidityRatio(t, P)
		hs := units.Enthalpy(t, ws)
		rows = append(rows, PropertyRow{T: t, Psat: psat, Ws: ws, Hs: hs})
	}
	return rows
}

// WsAt returns the interpolated saturation humidity ratio at temperature T
// from a precomputed table, using linear interpolation between bracketing
// rows.
func (tbl PropertyTable) WsAt(T float64) float64 {
	if len(tbl) == 0 {
		return 0
	}
	if T <= tbl[0].T {
		return tbl[0].Ws
	}
	if T >= tbl[len(tbl)-1].T {
		return tbl[len(tbl)-1].Ws
	}
	for i := 1; i < len(tbl); i++ {
		if T <= tbl[i].T {
			a, b := tbl[i-1], tbl[i]
			f := (T - a.T) / (b.T - a.T)
			return a.Ws + f*(b.Ws-a.Ws)
		}
	}
	return tbl[len(tbl)-1].Ws
}
