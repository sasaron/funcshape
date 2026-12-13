package a

import "errors"

func f() (int, error) { return 0, errors.New("f") }

func log(error) {}

func returned() (err error) {
	defer func() { log(err) }()
	if _, err := f(); err != nil { // want `err shadows the named result declared on line 9; assign to it with = instead`
		return err
	}
	return nil
}

func declaredInBlock() (n int, err error) {
	for i := 0; i < 3; i++ {
		v, err := f() // want `err shadows the named result`
		if err != nil {
			return 0, err
		}
		n += v
	}
	return n, nil
}

// The shadowing err is handled where it is declared and never reaches the
// results.
func handledLocally() (err error) {
	if _, err := f(); err != nil {
		log(err)
	}
	return nil
}

// At the top level := reuses the named result instead of declaring a new
// variable.
func topLevel() (n int, err error) {
	n, err = f()
	m, err := f()
	return n + m, err
}

// Only err is checked by default.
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

// The literal has no named results of its own, and the enclosing function's
// err is not its result.
func literal() (err error) {
	g := func() error {
		_, err := f()
		return err
	}
	return g()
}

// A literal with its own named result is checked on its own.
func literalNamed() func() error {
	return func() (err error) {
		if _, err := f(); err != nil { // want `err shadows the named result`
			return err
		}
		return nil
	}
}

func generic[T any](v T) (out T, err error) {
	if true {
		_, err := f() // want `err shadows the named result`
		return v, err
	}
	return v, nil
}

func ranged(errs []error) (err error) {
	for _, err := range errs { // want `err shadows the named result`
		if err != nil {
			return err
		}
	}
	return nil
}

func suppressed() (err error) {
	if _, err := f(); err != nil { //nolint:namedshadow
		return err
	}
	return nil
}
