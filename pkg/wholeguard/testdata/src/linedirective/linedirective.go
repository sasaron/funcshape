package linedirective

//line gen.y:9000
func guarded(xs []int) int {
	var n int
	if len(xs) > 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
