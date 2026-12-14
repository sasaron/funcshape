package files

func describeInTest(e Endpoint) string {
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}
