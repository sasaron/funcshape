package c

import "errors"

func f() (int, error) { return 0, errors.New("f") }

// The shadowing n is assigned to the named result err.
func assigned() (n error, err error) {
	if true {
		_, n := f() // want `n shadows the named result`
		err = n
	}
	return nil, err
}

func local() (n int, err error) {
	if true {
		n := 1
		_ = n
	}
	return 0, nil
}
