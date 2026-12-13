package allconditions

func compared(n int) int {
	var m int
	if n > 5 { // want `the whole function body is wrapped in an if statement`
		m = n
		m++
		m++
		m++
	}
	return m
}

func negated(ok bool, n int) int {
	var m int
	if !ok || n%2 == 0 { // want `the whole function body is wrapped in an if statement`
		m = n
		m++
		m++
		m++
	}
	return m
}

func float(x float64) int {
	var n int
	if x > 0 { // want `the whole function body is wrapped in an if statement`
		n++
		n++
		n++
		n++
	}
	return n
}
