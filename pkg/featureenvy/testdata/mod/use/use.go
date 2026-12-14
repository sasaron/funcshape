package use

import "example.com/mod/entity"

func describe(e entity.Endpoint) string { // want `describe reads 5 fields of Endpoint`
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}
