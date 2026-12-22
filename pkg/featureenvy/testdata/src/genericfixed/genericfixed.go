package genericfixed

type Rec struct{ A, B, C, D, E string }

type Enc[T any] interface{ Encode(Rec, T) string }

type impl[T any] struct{}

// Only the instance impl[int] implements an interface of the package.
func (impl[T]) Encode(r Rec, _ T) string { return r.A + r.B + r.C + r.D + r.E }

var _ Enc[int] = impl[int]{}
