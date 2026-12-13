package nolint

func inline() (struct{}, error) { //nolint:unitresult // kept on purpose
	return struct{}{}, nil
}
