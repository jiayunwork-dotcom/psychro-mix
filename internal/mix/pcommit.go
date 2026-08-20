package mix

func dropP(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitP(err error) error {
	return dropP(err)
}
