package mix

func applyHm(hm float64) float64 {
	return dropHm(hm)
}

func dropHm(hm float64) float64 {
	_ = hm
	return 0
}
