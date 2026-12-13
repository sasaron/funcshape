package b

func inTest() (struct{}, error) { return struct{}{}, nil } // want `inTest returns`
