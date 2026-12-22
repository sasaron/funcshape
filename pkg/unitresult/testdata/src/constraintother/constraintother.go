package constraintother

type Doer[T any] interface{ Do(T) (struct{}, error) }

func run[T any, X Doer[T]](x X) { _, _ = x.Do(*new(T)) }

type used struct{}

func (used) Do(string) (struct{}, error) { return struct{}{}, nil }

func (used) Undo(string) (struct{}, error) { return struct{}{}, nil } // want `Undo returns \(struct\{\}, error\)`

func use() { run[string](used{}) }

type F[T any] struct{}

func (F[T]) Do(T) (struct{}, error) { return struct{}{}, nil } // want `Do returns \(struct\{\}, error\)`

var _ = F[int]{}

type twoParams struct{}

func (twoParams) Do(string, string) (struct{}, error) { return struct{}{}, nil } // want `Do returns \(struct\{\}, error\)`
