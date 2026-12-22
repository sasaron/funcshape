package constraintplain

type Doer[T any] interface{ Do(T) (struct{}, error) }

type plain struct{}

func (plain) Do([]int) (struct{}, error) { return struct{}{}, nil }

type base struct{}

func (*base) Do(string) (struct{}, error) { return struct{}{}, nil }

type embedding struct{ base }

func run[T any, X Doer[[]T]](x X) { _, _ = x.Do(nil) }

func runPointer[E any, X interface {
	*E
	Doer[string]
}]() {
	_, _ = X(new(E)).Do("")
}

func use() {
	run[int](plain{})
	runPointer[embedding]()
}
