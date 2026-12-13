package nofix

import "errors"

func load() (int, error) { return 0, errors.New("x") }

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

func commentBeforeReturn(xs []int) int {
	var n int
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
		n++
		n++
	}
	// kept
	return n
}

type Store struct{ A, B int }

func conditionComment(p *Store) int {
	var n int
	if p != nil /* p is nil for the root */ { // want `the whole function body is wrapped in an if statement`
		n = p.A
		n++
		n++
		n++
	}
	return n
}

func returnLineComment(p *Store) int {
	if p != nil { // want `the whole function body is wrapped in an if statement`
		n := p.A
		n++
		n++
		return n
	}
	return 0 // nothing to do
}
