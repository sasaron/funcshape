package nolint

import "errors"

func f() (int, error) { return 0, errors.New("f") }

func log(error) {}

func inline() (err error) {
	if _, err := f(); err != nil { //nolint:namedshadow // kept on purpose
		return err
	}
	return nil
}
