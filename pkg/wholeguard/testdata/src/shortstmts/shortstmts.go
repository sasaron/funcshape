package shortstmts

func two(xs []int) int {
	var n int
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
	}
	return n
}

func one(xs []int) int {
	var n int
	if len(xs) > 0 {
		n = xs[0]
	}
	return n
}
