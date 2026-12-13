package b

func otherCondition(n int) int {
	var m int
	if n > 5 { // want `the whole function body is wrapped in an if statement`
		m = n
		m++
	}
	return m
}

func negated(ok bool, n int) int {
	var m int
	if !ok || n%2 == 0 { // want `the whole function body is wrapped in an if statement`
		m = n
		m++
	}
	return m
}

func short(n int) int {
	var m int
	if n > 5 {
		m = n
	}
	return m
}
