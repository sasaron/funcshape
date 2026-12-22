package cgo

// struct point { int a, b, c, d, e; };
import "C"

type Track struct {
	ID     string
	Title  string
	Artist string
	Album  string
	Genre  string
}

func sum(p C.struct_point) int {
	return int(p.a + p.b + p.c + p.d + p.e)
}
