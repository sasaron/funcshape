package namedshadow_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/namedshadow"
)

func TestDefaults(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), namedshadow.Analyzer, "a")
}

func TestAllResultsAndUnused(t *testing.T) {
	a := namedshadow.New(namedshadow.Settings{AllResults: true, Unused: true, Nolint: true})
	analysistest.Run(t, analysistest.TestData(), a, "b")
}

func TestAllResults(t *testing.T) {
	a := namedshadow.New(namedshadow.Settings{AllResults: true, Nolint: true})
	analysistest.Run(t, analysistest.TestData(), a, "c")
}
