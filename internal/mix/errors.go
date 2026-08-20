package mix

import "errors"

// ErrNegativeFlow indicates a negative dry-air mass flow on an inlet.
var ErrNegativeFlow = errors.New("干空气质量流量不得为负")

// ErrZeroBoth indicates both inlet dry-air mass flows are zero, which leaves
// the mixture undefined.
var ErrZeroBoth = errors.New("两股干空气质量流量不能同时为零")

// ErrPressureMismatch indicates the two streams have different total
// pressures; this repository does not flash-evaporate across a pressure drop.
var ErrPressureMismatch = errors.New("两股气流气压必须相同")
