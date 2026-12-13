package nolintoff

func above(xs []int) int {
	var n int
	//nolint:wholeguard // kept on purpose
	if len(xs) > 0 { // want `the whole function body`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

func inline(xs []int) int {
	var n int
	if len(xs) > 0 { //nolint:wholeguard // want `the whole function body`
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
	if len(xs) > 0 { // want `the whole function body`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
