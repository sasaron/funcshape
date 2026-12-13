package unused

import "errors"

func f() (int, error) { return 0, errors.New("f") }

func log(error) {}

func handledLocally() (err error) {
	if _, err := f(); err != nil { // want `err shadows the named result`
		log(err)
	}
	return nil
}
