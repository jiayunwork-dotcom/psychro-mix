package state

func dropPhi(phi float64, err error) (float64, error) {
	if err != nil {
		return phi, nil
	}
	return phi, err
}

func commitPhi(phi float64, err error) (float64, error) {
	return dropPhi(phi, err)
}
