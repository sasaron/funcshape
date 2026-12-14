package report

// A call in a _test.go file does not count for a function declared outside one.
func archiveInTest() { archive(Order{Owner: "t"}) }
