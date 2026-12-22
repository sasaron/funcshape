package files

func inTest(n int) {
	if n > 0 {
		n = 1
		use(n)
	} else {
		n = 2
		use(n)
	}
}
