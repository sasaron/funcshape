package files

type Endpoint struct {
	Scheme   string
	Host     string
	Path     string
	Query    string
	Fragment string
}
