package constraintdep

import "dep"

type F[T any] struct{}

func (F[T]) Do(T) (struct{}, error) { return struct{}{}, nil }

func use() { dep.RunDoer[int](F[int]{}) }
