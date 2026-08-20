package sat

import "errors"

// BelowBoiling reports whether a saturation vapor pressure psat is strictly
// below the ambient pressure P. When psat >= P the liquid would boil, so the
// moist-air model no longer applies and the caller must reject the input with
// ErrOutOfModel rather than producing a meaningless humidity ratio.
func BelowBoiling(psat, P float64) error {
	if psat >= P {
		return ErrOutOfModel
	}
	return nil
}

// PositivePressure rejects non-positive pressure values.
func PositivePressure(P float64) error {
	if P <= 0 {
		return errors.New("气压必须为正")
	}
	return nil
}

// PositiveTemperature rejects non-positive dry-bulb temperatures. The
// correlations and the ideal-gas volume term all assume T > 0 °C in the
// reference convention used here.
func PositiveTemperature(T float64) error {
	if T <= 0 {
		return errors.New("干球温度必须为正")
	}
	return nil
}
