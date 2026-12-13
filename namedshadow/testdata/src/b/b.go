package b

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

func handledLocally() (err error) {
	if _, err := f(); err != nil { // want `err shadows the named result`
		log(err)
	}
	return nil
}
