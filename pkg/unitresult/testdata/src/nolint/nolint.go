package nolint

func inline() (struct{}, error) { //nolint:unitresult // kept on purpose
	return struct{}{}, nil
}

type T struct{}

func multiline( //nolint:unitresult // kept on purpose
	t *T,
) (struct{}, error) {
	return struct{}{}, nil
}
