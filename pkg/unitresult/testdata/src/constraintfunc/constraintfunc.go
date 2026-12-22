package constraintfunc

type Doer[T any] interface{ Do(T) (struct{}, error) }

type F[T any] struct{}

func (F[T]) Do(T) (struct{}, error) { return struct{}{}, nil }

func run[T any, X Doer[T]](x X) { _, _ = x.Do(*new(T)) }

func use() { run[int](F[int]{}) }
