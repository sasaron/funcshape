package constrainttype

type Doer[T any] interface{ Do(T) (struct{}, error) }

type F[T any] struct{}

func (F[T]) Do(T) (struct{}, error) { return struct{}{}, nil }

type W[T any, X Doer[T]] struct{ x X }

var _ W[int, F[int]]
