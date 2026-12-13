package nolint

func above(xs []int) int {
	var n int
	//nolint:wholeguard // kept on purpose
	if len(xs) > 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

func inline(xs []int) int {
	var n int
	if len(xs) > 0 { //nolint:wholeguard // kept on purpose
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

//nolint:all // kept on purpose
func wholeFunction(xs []int) int {
	var n int
	if len(xs) > 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

// golangci-lint expands only the first directive above a node, so the second one covers its own line only.
func stacked(xs []int) int {
	var n int
	//nolint:errcheck // a
	//nolint:wholeguard // b
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
