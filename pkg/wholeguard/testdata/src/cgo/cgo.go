package cgo

import "C"

func guarded(xs []int) int {
	var n int
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
