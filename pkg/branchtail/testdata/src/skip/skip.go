package skip

import "errors"

func work(int) error { return errors.New("work") }

func use(...any) {}

func returns(n int) int {
	if n > 0 {
		use(n)
		return 1
	} else {
		use(-n)
		return 1
	}
}

func checksError(n int) error {
	var err error
	if n > 0 {
		err = work(n)
		if err != nil {
			return err
		}
	} else {
		err = work(-n)
		if err != nil {
			return err
		}
	}
	return nil
}

func panicking(n int) {
	if n > 0 {
		use(n)
		panic("n")
	} else {
		use(-n)
		panic("n")
	}
}

func noElse(n int) {
	if n > 0 {
		use(1)
		use(n)
	} else if n < 0 {
		use(2)
		use(n)
	}
}

func noDefault(n int) {
	switch n {
	case 0:
		use(1)
		use(n)
	case 1:
		use(2)
		use(n)
	}
}

// Each branch declares its own v.
func branchVariable(n int) {
	if n > 0 {
		v := 1
		use(v)
	} else {
		v := "a"
		use(v)
	}
}

func initVariable(n int) {
	if v := n * 2; v > 0 {
		use(1)
		use(v)
	} else {
		use(2)
		use(v)
	}
}

func declares(n int) {
	if n > 0 {
		use(n)
		_ = n
		v := n
		use(v)
	} else {
		use(-n)
		_ = n
		v := n
		use(v)
	}
}

func breaks(n int) {
	switch n {
	case 0:
		if work(n) != nil {
			break
		}
		use(n)
	default:
		use(1)
		use(n)
	}
}

func breaksLabel(n int) {
outer:
	switch n {
	case 0:
		for {
			if work(n) != nil {
				break outer
			}
			break
		}
		use(n)
	default:
		use(1)
		use(n)
	}
}

// The whole branches are the same, which other linters report.
func identical(n int) {
	if n > 0 {
		use(n)
	} else {
		use(n)
	}
}

func different(n int, xs []int, f func(...any) int) {
	if n > 0 {
		use(1)
		use(xs[n:])
	} else {
		use(2)
		use(xs[:n])
	}
	if n > 0 {
		use(1)
		use(f(n), n)
	} else {
		use(2)
		use(f(n, n))
	}
	if n > 0 {
		use(1)
		n++
	} else {
		use(2)
		n--
	}
	if n > 0 {
		use(1)
		n += 1
	} else {
		use(2)
		n -= 1
	}
}

func emptyBranch(n int) {
	if n > 0 {
		use(n)
	} else {
	}
}
