package b

func inTest(n int) int {
	var m int
	if n > 5 { // want `the whole function body is wrapped in an if statement`
		m = n
		m++
	}
	return m
}
