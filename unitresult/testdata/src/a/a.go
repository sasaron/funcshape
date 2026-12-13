package a

import (
	"context"

	"dep"
)

type Tx struct{}

func InTx[T any](ctx context.Context, fn func(Tx) (T, error)) (T, error) {
	return fn(Tx{})
}

func save(tx Tx) (struct{}, error) { // want `save returns \(struct\{\}, error\); return error`
	return struct{}{}, nil
}

type Store struct{}

func (s *Store) update(tx Tx) (_ struct{}, err error) { // want `update returns \(struct\{\}, error\)`
	return struct{}{}, nil
}

func use(ctx context.Context, s *Store) error {
	_, err := InTx(ctx, func(tx Tx) (struct{}, error) {
		if _, err := save(tx); err != nil {
			return struct{}{}, err
		}
		return s.update(tx)
	})
	return err
}

// Passed to InTx as a value: the signature is fixed by InTx.
func passed(tx Tx) (struct{}, error) {
	return struct{}{}, nil
}

func usePassed(ctx context.Context) error {
	_, err := InTx(ctx, passed)
	return err
}

// Satisfies an interface of an imported package.
type step struct{}

func (step) Run() (struct{}, error) { return struct{}{}, nil }

var _ dep.Step = step{}

// Satisfies an interface written in this package.
type local interface{ Do() (struct{}, error) }

type doer struct{}

func (*doer) Do() (struct{}, error) { return struct{}{}, nil }

func callLocal(l local) { _, _ = l.Do() }

// Satisfies an instantiation of a generic interface.
type Runner[T any] interface{ Exec() (T, error) }

type exec struct{}

func (exec) Exec() (struct{}, error) { return struct{}{}, nil }

func callRunner(r Runner[struct{}]) { _, _ = r.Exec() }

// A named empty struct is a choice, not a leak.
type Done struct{}

func finish() (Done, error) { return Done{}, nil }

func three() (struct{}, int, error) { return struct{}{}, 0, nil }

func generic[T any](v T) (struct{}, error) { // want `generic returns \(struct\{\}, error\)`
	return struct{}{}, nil
}

func suppressed() (struct{}, error) { //nolint:unitresult
	return struct{}{}, nil
}
