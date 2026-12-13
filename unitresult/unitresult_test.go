package unitresult_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/unitresult"
)

func TestDefaults(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "a")
}

func TestExcludeAndTests(t *testing.T) {
	a := unitresult.New(unitresult.Settings{
		Exclude: []string{"skipped", "T.skipped", "b.T.qualified"},
		Tests:   true,
		Nolint:  true,
	})
	analysistest.Run(t, analysistest.TestData(), a, "b")
}

func TestExcludeFlag(t *testing.T) {
	a := unitresult.Analyzer
	if err := a.Flags.Set("exclude", "skipped, T.skipped,b.T.qualified"); err != nil {
		t.Fatal(err)
	}
	if err := a.Flags.Set("tests", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "b")
}
