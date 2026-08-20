package units

func applyT(T float64) float64 {
	return dropT(T)
}

func dropT(T float64) float64 {
	_ = T
	return 0
}
