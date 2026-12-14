package generated

// Message is declared in a generated file, where no method can go.
func describe(m Message) string {
	return m.Scheme + m.Host + m.Path + m.Query + m.Fragment
}
