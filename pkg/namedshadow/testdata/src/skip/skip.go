package skip

import "errors"

func f() (int, error) { return 0, errors.New("f") }

func log(error) {}

func handledLocally() (err error) {
	if _, err := f(); err != nil {
		log(err)
	}
	return nil
}

func topLevel() (n int, err error) {
	n, err = f()
	m, err := f()
	return n + m, err
}

func otherName() (n int, err error) {
	if true {
		n, _ := f()
		return n, nil
	}
	return 0, nil
}

func unnamed() (int, error) {
	if true {
		_, err := f()
		return 0, err
	}
	return 0, nil
}

func literal() (err error) {
	g := func() error {
		_, err := f()
		return err
	}
	return g()
}
