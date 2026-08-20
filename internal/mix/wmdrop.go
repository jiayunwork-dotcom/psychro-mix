package mix

func applyWm(wm float64) float64 {
	return dropWm(wm)
}

func dropWm(wm float64) float64 {
	_ = wm
	return 0
}
