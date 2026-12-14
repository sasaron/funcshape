package narrowparam_test

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/narrowparam"
)

func TestAnalyzer_OneFieldRead_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), narrowparam.Analyzer, "report")
}

func TestAnalyzer_OtherUses_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), narrowparam.Analyzer, "skip")
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), narrowparam.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), narrowparam.Analyzer, "files")
}

func TestAnalyzer_StructOfThisModule_ReportsAcrossPackages(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "mod"), narrowparam.Analyzer, "./use")
}

func TestNew_Exported_ReportsExportedFunctions(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.Exported = true
	analysistest.Run(t, analysistest.TestData(), narrowparam.New(s), "exported")
}

func TestNew_MaxRead_ReportsMoreFields(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.MaxRead = 2
	analysistest.Run(t, analysistest.TestData(), narrowparam.New(s), "maxread")
}

func TestNew_MaxReadAboveFields_SkipsFunctionsReadingEveryField(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.MaxRead = 4
	analysistest.Run(t, analysistest.TestData(), narrowparam.New(s), "allread")
}

func TestNew_MinFields_ReportsSmallerStructs(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.MinFields = 3
	analysistest.Run(t, analysistest.TestData(), narrowparam.New(s), "minfields")
}

func TestNew_ZeroMaxRead_Fails(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.MaxRead = 0
	rec := &recordErrors{}
	analysistest.Run(rec, analysistest.TestData(), narrowparam.New(s), "report")
	if want := "max-read is 0 and min-fields is 4; both must be 1 or more"; !slices.ContainsFunc(rec.msgs, func(m string) bool { return strings.Contains(m, want) }) {
		t.Errorf("errors = %q, want one containing %q", rec.msgs, want)
	}
}

type recordErrors struct{ msgs []string }

func (r *recordErrors) Errorf(layout string, args ...any) {
	r.msgs = append(r.msgs, fmt.Sprintf(layout, args...))
}

func TestAnalyzer_FunctionAboutTheStruct_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), narrowparam.Analyzer, "helper")
}

func TestNew_MaxAffinityAboveOne_ReportsFunctionsAboutTheStruct(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.MaxAffinity = 2
	var got []string
	for _, r := range analysistest.Run(&recordErrors{}, analysistest.TestData(), narrowparam.New(s), "helper") {
		for _, d := range r.Diagnostics {
			got = append(got, d.Message)
		}
	}
	slices.Sort(got)
	want := []string{
		"isOpen reads only Order.Status of the 5 fields of Order; take what it reads instead",
		"linesOf reads only Order.Lines of the 5 fields of Order; take what it reads instead",
	}
	if !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestNew_Tests_ReportsTestFiles(t *testing.T) {
	s := narrowparam.DefaultSettings()
	s.Tests = true
	analysistest.Run(t, analysistest.TestData(), narrowparam.New(s), "tests")
}

func TestNew_MaxAffinityNotAboveZero_Fails(t *testing.T) {
	for _, v := range []float64{0, math.NaN(), math.Inf(1)} {
		s := narrowparam.DefaultSettings()
		s.MaxAffinity = v
		rec := &recordErrors{}
		analysistest.Run(rec, analysistest.TestData(), narrowparam.New(s), "report")
		if !slices.ContainsFunc(rec.msgs, func(m string) bool { return strings.Contains(m, "it must be a number above 0") }) {
			t.Errorf("max-affinity %v: errors = %q", v, rec.msgs)
		}
	}
}
