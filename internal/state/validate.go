package state

import (
	"psychro-mix/internal/sat"
)

// Sanitize validates the scalar inputs of a state request: temperature and
// pressure must be positive. It returns the first domain error found, or nil
// when the scalars are admissible. Humidity-descriptor validation happens in
// HumidityRatio, since it depends on the chosen mode.
func Sanitize(T, P float64) error {
	if err := sat.PositiveTemperature(T); err != nil {
		return err
	}
	if err := sat.PositivePressure(P); err != nil {
		return err
	}
	return nil
}

// KnownMode reports whether mode is one of the three supported humidity
// descriptors.
func KnownMode(mode HumidityMode) bool {
	switch mode {
	case ModeRH, ModeTwb, ModeTdew:
		return true
	default:
		return false
	}
}

// Bounds describes the admissible numeric range of a relative-humidity input.
func Bounds() (rhMin, rhMax float64) {
	return 0.0, 1.0
}
