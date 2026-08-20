package sat

import "errors"

// ErrOutOfModel is returned whenever an input leaves the valid moist-air
// domain: saturation pressure reaching or exceeding ambient pressure
// (boiling), a vapor partial pressure that cannot be inverted, or a derived
// relative humidity outside [0, 1]. Callers surface it to the user as
// "超出湿空气模型".
var ErrOutOfModel = errors.New("超出湿空气模型")

// ErrHumidityUnknown indicates a humidity-input mode that the state machine
// does not recognise (it expects "rh", "twb" or "tdew").
var ErrHumidityUnknown = errors.New("湿度输入模式未知")

// ErrRHOutOfRange indicates a relative humidity outside the physical [0, 1].
var ErrRHOutOfRange = errors.New("相对湿度须在 [0,1] 区间")

// ErrTwbAboveDry indicates a wet-bulb temperature greater than the dry-bulb
// temperature, which is physically impossible for the adiabatic-saturation
// definition used here.
var ErrTwbAboveDry = errors.New("湿球温度不得高于干球温度")
