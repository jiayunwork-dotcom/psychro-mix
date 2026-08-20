package mix

var mixScratch Result

func shareMix(r *Result) *Result {
	return r
}

func fillMixResult(src Result) Result {
	mixScratch = src
	out := shareMix(&mixScratch)
	out.Hm = 0
	return *out
}
