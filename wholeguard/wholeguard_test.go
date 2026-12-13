package wholeguard_test

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/wholeguard"
)

func TestDefaults(t *testing.T) {
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.Analyzer, "a")
	assertFixesAreGofmt(t, results)
}

func TestSettings(t *testing.T) {
	a := wholeguard.New(wholeguard.Settings{ShortStmts: 1, AllConditions: true, Tests: true, Nolint: true})
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), a, "b")
	assertFixesAreGofmt(t, results)
}

// analysistest formats the fixed file before comparing it with the golden
// file; this checks the fix is already formatted.
func assertFixesAreGofmt(t *testing.T, results []*analysistest.Result) {
	t.Helper()
	for _, r := range results {
		edits := map[string][]analysis.TextEdit{}
		for _, d := range r.Diagnostics {
			for _, fix := range d.SuggestedFixes {
				for _, e := range fix.TextEdits {
					name := r.Pass.Fset.File(e.Pos).Name()
					edits[name] = append(edits[name], e)
				}
			}
		}
		for name, es := range edits {
			src, err := os.ReadFile(name) //nolint:gosec // a testdata file the test loaded
			if err != nil {
				t.Fatal(err)
			}
			tf := r.Pass.Fset.File(es[0].Pos)
			slices.SortFunc(es, func(a, b analysis.TextEdit) int { return int(b.Pos - a.Pos) })
			out := slices.Clone(src)
			last := -1
			for _, e := range es {
				start, end := tf.Offset(e.Pos), tf.Offset(e.End)
				if last >= 0 && end > last {
					continue // duplicate from a test variant of the package
				}
				out = slices.Concat(out[:start], e.NewText, out[end:])
				last = start
			}
			formatted, err := format.Source(out)
			if err != nil {
				t.Fatalf("%s: fixed source does not parse: %v", filepath.Base(name), err)
			}
			if !bytes.Equal(formatted, out) {
				t.Errorf("%s: fixed source is not gofmt-formatted:\n%s", filepath.Base(name), out)
			}
		}
	}
}
