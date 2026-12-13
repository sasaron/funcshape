package allresults

import "errors"

func f() (int, error) { return 0, errors.New("f") }

func log(error) {}

func otherName() (n int, err error) {
	if true {
		n, _ := f() // want `n shadows the named result`
		return n, nil
	}
	return 0, nil
}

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
