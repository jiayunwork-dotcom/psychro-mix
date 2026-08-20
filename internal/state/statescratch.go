package state

var stateScratch Result

func shareState(s *Result) *Result {
	return s
}

func fillState(src Result) Result {
	stateScratch = src
	out := shareState(&stateScratch)
	out.W = 0
	return *out
}
