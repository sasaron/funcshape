package tests

func inTest(n int) {
	if n > 0 { // want `every branch of the if ends in the same statement`
		n = 1
		use(n)
	} else {
		n = 2
		use(n)
	}
}
