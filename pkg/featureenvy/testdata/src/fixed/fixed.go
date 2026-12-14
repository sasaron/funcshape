package fixed

type Endpoint struct {
	Scheme   string
	Host     string
	Path     string
	Query    string
	Fragment string
}

type describer interface{ describe(Endpoint) string }

type plain struct{}

// The interface sets the signature.
func (plain) describe(e Endpoint) string {
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}

var _ describer = plain{}

func apply(f func(Endpoint) string) string { return f(Endpoint{}) }

// Passed as a value: the caller sets the signature.
func render(e Endpoint) string {
	return e.Scheme + e.Host + e.Path + e.Query + e.Fragment
}

var _ = apply(render)
