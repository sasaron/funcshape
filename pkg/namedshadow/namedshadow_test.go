package namedshadow_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/namedshadow"
)

func TestAnalyzer_ShadowReachesResults_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedshadow.Analyzer, "report")
}

func TestAnalyzer_OtherShapes_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedshadow.Analyzer, "skip")
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedshadow.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedshadow.Analyzer, "files")
}

func TestNew_AllResults_ReportsOtherNames(t *testing.T) {
	s := namedshadow.DefaultSettings()
	s.AllResults = true
	analysistest.Run(t, analysistest.TestData(), namedshadow.New(s), "allresults")
}

func TestNew_Unused_ReportsLocalShadows(t *testing.T) {
	s := namedshadow.DefaultSettings()
	s.Unused = true
	analysistest.Run(t, analysistest.TestData(), namedshadow.New(s), "unused")
}
