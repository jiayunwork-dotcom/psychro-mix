package mix

func stampStream(id string, m map[string]bool) {
	m[id] = true
}

func bindMix(in MixIn, r Result) Result {
	var tags map[string]bool
	if in.A.MDA != 0 {
		stampStream("a", tags)
	}
	if in.B.MDA != 0 {
		stampStream("b", tags)
	}
	return r
}
