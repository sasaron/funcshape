package generic

type Handler[T any] interface{ Handle(T) (struct{}, error) }

type direct[T any] struct{}

func (direct[T]) Handle(T) (struct{}, error) { return struct{}{}, nil }

var _ Handler[int] = direct[int]{}

type inferred[T any] struct{ last T }

func (i *inferred[T]) Handle(v T) (struct{}, error) { i.last = v; return struct{}{}, nil }

func newInferred[T any](v T) *inferred[T] { return &inferred[T]{last: v} }

var _ Handler[string] = newInferred("")

type embedded[T any] struct{}

func (embedded[T]) Handle(T) (struct{}, error) { return struct{}{}, nil }

type outer struct{ embedded[bool] }

var _ Handler[bool] = outer{}

type other[T any] struct{}

func (other[T]) Handle(T, T) (struct{}, error) { return struct{}{}, nil } // want `Handle returns \(struct\{\}, error\)`

var _ = other[int]{}
