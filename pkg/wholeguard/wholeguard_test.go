package wholeguard_test

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/wholeguard"
)

func TestAnalyzer_WrappedBody_SuggestsEarlyReturn(t *testing.T) {
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.Analyzer, "fix")
	assertGofmtFixes(t, results)
}

func TestAnalyzer_OtherShapes_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), wholeguard.Analyzer, "skip")
}

func TestAnalyzer_UnsafeMove_ReportsWithoutFix(t *testing.T) {
	results := analysistest.Run(t, analysistest.TestData(), wholeguard.Analyzer, "nofix")
	assertNoFixes(t, results)
}

// The //line directive maps the report to gen.y, where analysistest finds no want comment to match.
func TestAnalyzer_LineDirective_ReportsWithFix(t *testing.T) {
	results := analysistest.Run(&ignoreUnexpected{t}, analysistest.TestData(), wholeguard.Analyzer, "linedirective")
	var got []string
	for _, r := range results {
		for _, d := range r.Diagnostics {
			pos := r.Pass.Fset.Position(d.Pos)
			got = append(got, fmt.Sprintf("%s:%d fixes=%d", filepath.Base(pos.Filename), pos.Line, len(d.SuggestedFixes)))
		}
	}
	if want := []string{"gen.y:9002 fixes=1"}; !slices.Equal(got, want) {
		t.Errorf("diagnostics = %q, want %q", got, want)
	}
	assertGofmtFixes(t, results)
}

type ignoreUnexpected struct{ t *testing.T }

func (i *ignoreUnexpected) Errorf(layout string, args ...any) {
	if msg := fmt.Sprintf(layout, args...); !strings.Contains(msg, "unexpected diagnostic") {
		i.t.Error(msg)
	}
}

func assertNoFixes(t *testing.T, results []*analysistest.Result) {
	t.Helper()
	for _, r := range results {
		for _, d := range r.Diagnostics {
			if len(d.SuggestedFixes) > 0 {
				t.Errorf("%v: fix suggested", r.Pass.Fset.Position(d.Pos))
			}
		}
	}
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), wholeguard.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), wholeguard.Analyzer, "files")
}

func TestNew_AllConditions_ReportsAnyCondition(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.AllConditions = true
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.New(s), "allconditions")
	assertGofmtFixes(t, results)
}

func TestNew_TypeParameterThatMayBeFloat_NegatesWithoutInverting(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.AllConditions = true
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.New(s), "typeparam")
	assertGofmtFixes(t, results)
}

func TestNew_ShortStmts_ReportsShorterBodies(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.ShortStmts = 1
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.New(s), "shortstmts")
	assertGofmtFixes(t, results)
}

func TestNew_Tests_ReportsTestFiles(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.Tests = true
	results := analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), wholeguard.New(s), "tests")
	assertGofmtFixes(t, results)
}

func TestNew_NegativeShortStmts_Fails(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.ShortStmts = -1
	rec := &recordErrors{}
	analysistest.Run(rec, analysistest.TestData(), wholeguard.New(s), "skip")
	if want := "short-stmts is -1; it must be 0 or more"; !slices.ContainsFunc(rec.msgs, func(m string) bool { return strings.Contains(m, want) }) {
		t.Errorf("errors = %q, want one containing %q", rec.msgs, want)
	}
}

type recordErrors struct{ msgs []string }

func (r *recordErrors) Errorf(layout string, args ...any) {
	r.msgs = append(r.msgs, fmt.Sprintf(layout, args...))
}

func TestNew_NolintOff_ReportsUnderNolint(t *testing.T) {
	s := wholeguard.DefaultSettings()
	s.Nolint = false
	analysistest.Run(t, analysistest.TestData(), wholeguard.New(s), "nolintoff")
}

// analysistest skips the golden file of a source without fixes and formats the fixed source before comparing.
func assertGofmtFixes(t *testing.T, results []*analysistest.Result) {
	t.Helper()
	fixed := 0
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
			assertGofmtFile(t, r, name, es)
			fixed++
		}
	}
	if fixed == 0 {
		t.Fatal("no fix suggested")
	}
}

func assertGofmtFile(t *testing.T, r *analysistest.Result, name string, es []analysis.TextEdit) {
	t.Helper()
	src, err := os.ReadFile(name) //nolint:gosec // a testdata file the test loaded
	if err != nil {
		t.Fatal(err)
	}
	tf := r.Pass.Fset.File(es[0].Pos)
	slices.SortFunc(es, func(a, b analysis.TextEdit) int { return int(b.Pos - a.Pos) })
	out := slices.Clone(src)
	last := len(src) + 1
	for _, e := range es {
		start, end := tf.Offset(e.Pos), tf.Offset(e.End)
		if end > last {
			continue // the same edit from the test variant of the package
		}
		out = slices.Concat(out[:start], e.NewText, out[end:])
		last = start
	}
	formatted, err := format.Source(out)
	if err != nil {
		t.Fatalf("%s: fixed source does not parse: %v", name, err)
	}
	if !bytes.Equal(formatted, out) {
		t.Errorf("%s: fixed source is not gofmt-formatted:\n%s", name, out)
	}
}
