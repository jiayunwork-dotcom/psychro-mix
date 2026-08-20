package mix

func dropNeg(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitNeg(err error) error {
	return dropNeg(err)
}
