package branchtail_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/branchtail"
)

func TestAnalyzer_BranchesEndingAlike_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), branchtail.Analyzer, "report")
}

func TestAnalyzer_TailThatCannotMove_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), branchtail.Analyzer, "skip")
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), branchtail.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), branchtail.Analyzer, "files")
}

func TestNew_Tests_ReportsTestFiles(t *testing.T) {
	s := branchtail.DefaultSettings()
	s.Tests = true
	analysistest.Run(t, analysistest.TestData(), branchtail.New(s), "tests")
}
