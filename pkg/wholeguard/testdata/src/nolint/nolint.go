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
