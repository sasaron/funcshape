package skip

import (
	"context"

	"dep"
)

type Tx struct{}

func InTx[T any](ctx context.Context, fn func(Tx) (T, error)) (T, error) {
	return fn(Tx{})
}

func passed(tx Tx) (struct{}, error) {
	return struct{}{}, nil
}

func usePassed(ctx context.Context) error {
	_, err := InTx(ctx, passed)
	return err
}

type step struct{}

func (step) Run() (struct{}, error) { return struct{}{}, nil }

var _ dep.Step = step{}

type local interface{ Do() (struct{}, error) }

type doer struct{}

func (*doer) Do() (struct{}, error) { return struct{}{}, nil }

func callLocal(l local) { _, _ = l.Do() }

type Runner[T any] interface{ Exec() (T, error) }

type exec struct{}

func (exec) Exec() (struct{}, error) { return struct{}{}, nil }

func callRunner(r Runner[struct{}]) { _, _ = r.Exec() }

type Done struct{}

func finish() (Done, error) { return Done{}, nil }

func three() (struct{}, int, error) { return struct{}{}, 0, nil }

type Saver interface {
	Save() (struct{}, error)
	Name() string
}

type base struct{}

func (base) Save() (struct{}, error) { return struct{}{}, nil }

type impl struct{ base }

func (impl) Name() string { return "impl" }

var _ Saver = impl{}

type Handler[T any] interface{ Handle() (T, error) }

func Run[T any](h Handler[T]) (T, error) { return h.Handle() }

type handler struct{}

func (handler) Handle() (struct{}, error) { return struct{}{}, nil }

func runHandler() { _, _ = Run(handler{}) }
