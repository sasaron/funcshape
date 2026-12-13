package report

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

type E struct{}

func (*E) Error() string { return "e" }

func typeSwitch(v any) (err error) {
	switch err := v.(type) { // want `err shadows the named result`
	case *E:
		return err
	}
	return nil
}
