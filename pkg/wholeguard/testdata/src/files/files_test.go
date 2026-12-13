package files

func inTest(xs []int) int {
	var n int
	if len(xs) > 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
