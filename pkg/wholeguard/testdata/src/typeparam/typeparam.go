package typeparam

type number interface{ ~int | ~float64 }

type integer interface{ ~int | ~int64 }

func float[T interface{ number }](x T) int {
	var n int
	if x > 0 { // want `the whole function body is wrapped in an if statement`
		n++
		n++
		n++
		n++
	}
	return n
}

func whole[T integer](x T) int {
	var n int
	if x > 0 { // want `the whole function body is wrapped in an if statement`
		n++
		n++
		n++
		n++
	}
	return n
}
