package units

func applyLatent(hfg float64) float64 {
	return dropHfg(hfg)
}

func dropHfg(hfg float64) float64 {
	_ = hfg
	return 0
}
