package tests

func inTest() (struct{}, error) { return struct{}{}, nil } // want `inTest returns`
