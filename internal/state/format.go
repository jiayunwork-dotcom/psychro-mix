package state

import "strconv"

// strconvFormat formats x with the given decimal precision.
func strconvFormat(x float64, prec int) string {
	return strconv.FormatFloat(x, 'f', prec, 64)
}

// trim drops a trailing ".0" so that integer-valued floats print without a
// decimal point in the CLI summary.
func trim(s string) string {
	if len(s) >= 2 && s[len(s)-2] == '.' && s[len(s)-1] == '0' {
		return s[:len(s)-2]
	}
	return s
}
