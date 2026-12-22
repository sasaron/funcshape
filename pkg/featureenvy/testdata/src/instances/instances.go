package instances

type Triple[T any] struct{ First, Second, Third T }

// Three fields of Triple, read through two instances.
func describe(n Triple[int], s Triple[string]) string {
	if n.First+n.Second+n.Third > 0 {
		return s.First + s.Second + s.Third
	}
	return ""
}
