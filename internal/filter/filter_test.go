package filter

import "testing"

func TestMatches_NolintComments_MatchAsGolangciLint(t *testing.T) {
	for text, want := range map[string]bool{
		"//nolint":                        true,
		"// nolint":                       true,
		"//nolint:all":                    true,
		"//nolint:wholeguard":             true,
		"//nolint:errcheck, WholeGuard":   true,
		"//nolint:wholeguard // reason":   true,
		"//nolint:errcheck // wholeguard": false,
		"//nolint:errcheck":               false,
		"//nolintlint":                    false,
		"// not a nolint:wholeguard":      false,
		"/* nolint:wholeguard */":         false,
	} {
		if got := matches(text, "wholeguard"); got != want {
			t.Errorf("matches(%q) = %v, want %v", text, got, want)
		}
	}
}
