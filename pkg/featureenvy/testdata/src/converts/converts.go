package converts

import "net/url"

type Endpoint struct {
	Scheme   string
	Host     string
	Path     string
	Query    string
	Fragment string
}

// The fields go into another package's type: the function converts at a boundary.
func toURL(e Endpoint) url.URL {
	return url.URL{Scheme: e.Scheme, Host: e.Host, Path: e.Path, RawQuery: e.Query, Fragment: e.Fragment}
}

func describe(e Endpoint) string { // want `describe reads 5 fields of Endpoint`
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}
