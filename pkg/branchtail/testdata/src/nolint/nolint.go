package nolint

func use(int) {}

func above(n int) {
	//nolint:branchtail // kept on purpose
	if n > 0 {
		n = 1
		use(n)
	} else {
		n = 2
		use(n)
	}
}

func inline(n int) {
	if n > 0 { //nolint:branchtail // kept on purpose
		n = 1
		use(n)
	} else {
		n = 2
		use(n)
	}
}
