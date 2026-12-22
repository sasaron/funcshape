package unitresult_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/unitresult"
)

func TestAnalyzer_UnitErrorResult_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "report")
}

func TestAnalyzer_RequiredSignatures_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "skip")
}

func TestAnalyzer_InterfaceOfIndirectImport_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "indirect")
}

func TestAnalyzer_GenericReceiverImplementingInstance_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "generic")
}

func TestAnalyzer_ConstraintOfGenericFunction_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "constraintfunc")
}

func TestAnalyzer_ConstraintOfGenericType_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "constrainttype")
}

func TestAnalyzer_ConstraintOfAnotherPackage_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "constraintdep")
}

func TestAnalyzer_ConstraintOnNonGenericReceiver_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "constraintplain")
}

func TestAnalyzer_MethodNoConstraintNeeds_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "constraintother")
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unitresult.Analyzer, "files")
}

func TestNew_Exclude_SkipsListedFunctions(t *testing.T) {
	s := unitresult.DefaultSettings()
	s.Exclude = []string{"skipped", "T.skipped", "exclude.T.qualified"}
	analysistest.Run(t, analysistest.TestData(), unitresult.New(s), "exclude")
}

func TestNew_Tests_ReportsTestFiles(t *testing.T) {
	s := unitresult.DefaultSettings()
	s.Tests = true
	analysistest.Run(t, analysistest.TestData(), unitresult.New(s), "tests")
}

func TestAnalyzer_ExcludeFlag_SplitsOnCommas(t *testing.T) {
	a := unitresult.Analyzer
	if err := a.Flags.Set("exclude", "skipped, T.skipped,exclude.T.qualified"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "exclude")
}
