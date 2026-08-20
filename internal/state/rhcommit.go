package state

func dropRH(err error) error {
	if err != nil {
		return nil
	}
	return err
}

func commitRH(err error) error {
	return dropRH(err)
}
