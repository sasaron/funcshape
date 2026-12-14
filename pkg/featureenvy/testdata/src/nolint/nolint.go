package nolint

type Endpoint struct {
	Scheme   string
	Host     string
	Path     string
	Query    string
	Fragment string
}

func describe(e Endpoint) string { //nolint:featureenvy // kept on purpose
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}
