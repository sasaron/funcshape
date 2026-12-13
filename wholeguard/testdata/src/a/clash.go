package a

import "errors"

func load() (int, error) { return 0, errors.New("x") }

// Moving the body out would turn err := into an assignment to the named
// result, so no fix is offered.
func clash(xs []int) (n int, err error) {
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		v, err := load()
		if err != nil {
			return 0, err
		}
		n = v
	}
	return n, nil
}

var total int

// The final return reads the package-level total, which the body would
// shadow once moved out.
func shadowsReturn(xs []int) int {
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		total := 0
		for _, x := range xs {
			total += x
		}
		_ = total
	}
	return total
}

// A raw string spanning lines cannot be re-indented line by line.
func rawString(xs []int) string {
	var s string
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		s = `a
b`
		s += "c"
		s += "d"
		s += "e"
	}
	return s
}

func withInit(m map[string][]int) int {
	var n int
	if xs := m["a"]; len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
