package mix

import "strconv"

func f2(x float64) string { return strconv.FormatFloat(x, 'f', 2, 64) }
func f3(x float64) string { return strconv.FormatFloat(x, 'f', 3, 64) }
func f5(x float64) string { return strconv.FormatFloat(x, 'f', 5, 64) }
