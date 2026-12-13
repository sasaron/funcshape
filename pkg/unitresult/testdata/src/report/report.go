package report

import "context"

type Tx struct{}

func InTx[T any](ctx context.Context, fn func(Tx) (T, error)) (T, error) {
	return fn(Tx{})
}

func save(tx Tx) (struct{}, error) { // want `save returns \(struct\{\}, error\); return error and add struct\{\}\{\} where a caller needs the pair`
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

func generic[T any](v T) (struct{}, error) { // want `generic returns \(struct\{\}, error\)`
	return struct{}{}, nil
}
