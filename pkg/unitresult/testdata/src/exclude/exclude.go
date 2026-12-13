package exclude

func skipped() (struct{}, error) { return struct{}{}, nil }

type T struct{}

func (T) skipped() (struct{}, error) { return struct{}{}, nil }

func (*T) qualified() (struct{}, error) { return struct{}{}, nil }

func reported() (struct{}, error) { return struct{}{}, nil } // want `reported returns`
