package files

func inTest() (err error) {
	if _, err := f(); err != nil {
		return err
	}
	return nil
}
