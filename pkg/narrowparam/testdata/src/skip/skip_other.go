//go:build never

package skip

func platform(c Conf) string { return c.A + c.B }
