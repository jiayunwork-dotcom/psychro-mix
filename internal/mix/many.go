package mix

import (
	"math"

	"psychro-mix/internal/sat"
	"psychro-mix/internal/state"
	"psychro-mix/internal/units"
)

// MixMany generalizes Mix to an arbitrary number of streams. Each inlet is
// described by a dry-air mass flow and a humidity-state input; the mixture is
// found by dry-air mass weighting the humidity ratio and enthalpy, exactly as
// in the two-stream case. All streams must share the same pressure. A zero
// total dry-air flow is rejected.
func MixMany(streams []StreamIn) (Result, error) {
	if len(streams) == 0 {
		return Result{}, ErrZeroBoth
	}
	var totalMDA float64
	P := streams[0].P
	for _, s := range streams {
		if s.MDA < 0 {
			return Result{}, ErrNegativeFlow
		}
		if err := sat.PositivePressure(s.P); err != nil {
			return Result{}, err
		}
		if abs(s.P-P) > 1e-9 {
			return Result{}, ErrPressureMismatch
		}
		totalMDA += s.MDA
	}
	if totalMDA == 0 {
		return Result{}, ErrZeroBoth
	}

	var sumW, sumH float64
	derived := make([]state.Result, len(streams))
	for i, s := range streams {
		r, err := state.Derive(state.Input{T: s.T, P: s.P, Hum: s.Hum})
		if err != nil {
			return Result{}, err
		}
		derived[i] = r
		sumW += s.MDA * r.W
		sumH += s.MDA * r.H
	}
	wm := sumW / totalMDA
	hm := sumH / totalMDA
	tm := units.TemperatureFromEnthalpy(hm, wm)
	phim, err := state.RHFromState(tm, wm, P)
	if err != nil {
		return Result{}, err
	}
	r := Result{P: P, Tm: tm, Wm: wm, Hm: hm, Phim: phim}
	if len(derived) >= 1 {
		r.A = derived[0]
	}
	if len(derived) >= 2 {
		r.B = derived[1]
	}
	return r, nil
}

func abs(x float64) float64 {
	return math.Abs(x)
}
