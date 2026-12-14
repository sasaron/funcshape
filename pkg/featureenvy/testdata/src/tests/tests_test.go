package tests

func describeInTest(e Endpoint) string { // want `describeInTest reads 5 fields of Endpoint`
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}
