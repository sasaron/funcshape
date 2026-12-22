package featureenvy_test

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/featureenvy"
)

func TestAnalyzer_FunctionReadingAnotherType_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "report")
}

func TestAnalyzer_BelowThresholdsAndOtherShapes_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "skip")
}

func TestAnalyzer_WritesComparatorsAndTypeParameters_NotCounted(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "writes")
}

func TestAnalyzer_FieldsPassedAsArguments_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "passes")
}

func TestAnalyzer_FieldsIntoAnotherPackagesLiteral_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "converts")
}

func TestAnalyzer_SignatureSetFromOutside_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "fixed")
}

func TestAnalyzer_InstanceImplementingInterface_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "genericfixed")
}

func TestAnalyzer_TypeInGeneratedFile_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "generated")
}

func TestAnalyzer_NolintComment_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "nolint")
}

func TestAnalyzer_GeneratedAndTestFiles_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "files")
}

func TestAnalyzer_TypeOfAnotherPackage_NoReport(t *testing.T) {
	if got := messages(featureenvy.Analyzer, filepath.Join(analysistest.TestData(), "mod"), "./use"); len(got) != 0 {
		t.Errorf("messages = %q, want none", got)
	}
}

// Map iteration picked the type before, so one run could pass by chance.
func TestAnalyzer_SameNameInAnotherPackage_ReportsOwnTypeEveryRun(t *testing.T) {
	results := analysistest.Run(t, filepath.Join(analysistest.TestData(), "mod"), featureenvy.Analyzer, "./samename")
	pass := results[0].Pass
	got := 0
	pass.Report = func(analysis.Diagnostic) { got++ }
	for range 50 {
		if _, err := featureenvy.Analyzer.Run(pass); err != nil {
			t.Fatal(err)
		}
	}
	if got != 50 {
		t.Errorf("reports in 50 runs = %d, want 50", got)
	}
}

func TestAnalyzer_FieldsOfTwoInstances_CountedOnce(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "instances")
}

func TestNew_OtherPackages_ReportsTypesOfTheModule(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.OtherPackages = true
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "mod"), featureenvy.New(s), "./use")
}

func TestNew_Tests_ReportsTestFiles(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.Tests = true
	analysistest.Run(t, analysistest.TestData(), featureenvy.New(s), "tests")
}

func TestNew_MinForeignFields_ReportsFewerFields(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.MinForeignFields = 4
	want := []string{"fewFields reads 4 fields of Track; move it, or the part that reads them, to a method of Track"}
	if got := messages(featureenvy.New(s), analysistest.TestData(), "skip"); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestNew_MaxOwnShare_ReportsFunctionsReadingTheReceiver(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.MaxOwnShare = 0.5
	want := []string{"ownShare reads 5 fields of Track and 3 of Playlist; move it, or the part that reads them, to a method of Track"}
	if got := messages(featureenvy.New(s), analysistest.TestData(), "skip"); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestNew_MinTargetShare_ReportsFunctionsTouchingOthers(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.MinTargetShare = 0.3
	want := []string{"wire reads 5 fields of Track; move it, or the part that reads them, to a method of Track"}
	if got := messages(featureenvy.New(s), analysistest.TestData(), "skip"); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestNew_MaxProviders_ReportsFunctionsReadingMoreTypes(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.MaxProviders = 4
	s.MinTargetShare = 0.25
	want := []string{
		"spread reads 2 fields of Note; move it, or the part that reads them, to a method of Note",
		"wire reads 5 fields of Track; move it, or the part that reads them, to a method of Track",
	}
	if got := messages(featureenvy.New(s), analysistest.TestData(), "skip"); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}

func TestNew_ZeroMinForeignFields_Fails(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.MinForeignFields = 0
	rec := &recordErrors{}
	analysistest.Run(rec, analysistest.TestData(), featureenvy.New(s), "report")
	if want := "min-foreign-fields is 0 and max-providers is 3; both must be 1 or more"; !slices.ContainsFunc(rec.msgs, func(m string) bool { return strings.Contains(m, want) }) {
		t.Errorf("errors = %q, want one containing %q", rec.msgs, want)
	}
}

func TestNew_ShareNotAboveZero_Fails(t *testing.T) {
	for _, v := range []float64{0, math.NaN(), math.Inf(1)} {
		for _, name := range []string{"max-own-share", "min-target-share"} {
			s := featureenvy.DefaultSettings()
			if name == "max-own-share" {
				s.MaxOwnShare = v
			} else {
				s.MinTargetShare = v
			}
			rec := &recordErrors{}
			analysistest.Run(rec, analysistest.TestData(), featureenvy.New(s), "report")
			want := name + " is "
			if !slices.ContainsFunc(rec.msgs, func(m string) bool {
				return strings.Contains(m, want) && strings.Contains(m, "it must be a number above 0")
			}) {
				t.Errorf("%s %v: errors = %q", name, v, rec.msgs)
			}
		}
	}
}

type recordErrors struct{ msgs []string }

func (r *recordErrors) Errorf(layout string, args ...any) {
	r.msgs = append(r.msgs, fmt.Sprintf(layout, args...))
}

// messages runs a on the packages and returns the sorted messages, ignoring the want comments.
func messages(a *analysis.Analyzer, dir string, patterns ...string) []string {
	var got []string
	for _, r := range analysistest.Run(&recordErrors{}, dir, a, patterns...) {
		for _, d := range r.Diagnostics {
			got = append(got, d.Message)
		}
	}
	slices.Sort(got)
	return got
}

func TestAnalyzer_ConversionsWrittenOnce_NoReport(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "duplicated")
}

func TestNew_ConversionsOn_ReportsConversionsWrittenOnce(t *testing.T) {
	s := featureenvy.DefaultSettings()
	s.Conversions = true
	want := []string{
		"bill reads 5 fields of Entry; move it, or the part that reads them, to a method of Entry",
		"export reads 5 fields of Entry; move it, or the part that reads them, to a method of Entry",
		"keys reads 5 fields of Entry; move it, or the part that reads them, to a method of Entry",
		"split reads 5 fields of Entry; move it, or the part that reads them, to a method of Entry",
	}
	if got := messages(featureenvy.New(s), analysistest.TestData(), "duplicated"); !slices.Equal(got, want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
}
