package samename

import "example.com/mod/entity"

type Endpoint struct {
	Scheme   string
	Host     string
	Path     string
	Query    string
	Fragment string
}

func join(a entity.Endpoint, b Endpoint) string { // want `join reads 5 fields of Endpoint`
	return a.Scheme + a.Host + a.Path + a.Query + a.Fragment + b.Scheme + b.Host + b.Path + b.Query + b.Fragment
}
