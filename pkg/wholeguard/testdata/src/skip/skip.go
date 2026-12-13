package skip

type Store struct{ items []int }

func threeStmts(s *Store) int {
	var n int
	if s != nil {
		n++
		n++
		n++
	}
	return n
}

func stmtBeforeIf(name string) int {
	n := 0
	if name != "" {
		n = len(name)
		n++
		n++
		n++
	}
	return n
}

func stmtAfterIf(xs []int) int {
	var n int
	if len(xs) != 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	n++
	return n
}

func withElse(xs []int) int {
	var n int
	if len(xs) != 0 {
		n = xs[0]
		n++
		n++
		n++
	} else {
		n = -1
	}
	return n
}

func otherCondition(n int) int {
	var m int
	if n > 5 {
		m = n
		m++
		m++
		m++
	}
	return m
}

func twoCases(xs []int) int {
	if len(xs) > 0 {
		n := xs[0]
		n++
		n++
		return n
	}
	return compute()
}

func compute() int { return 0 }

func noReturn(xs []int) {
	if len(xs) > 0 {
		xs[0]++
		xs[0]++
		xs[0]++
		xs[0]++
	}
}

func errorBranch(err error) error {
	if err != nil {
		compute()
		compute()
		compute()
		compute()
	}
	return nil
}

func forClauses(xs []int) int {
	var n int
	if len(xs) > 0 {
		for i := 0; i < len(xs); i++ {
			n += xs[i]
		}
	}
	return n
}
