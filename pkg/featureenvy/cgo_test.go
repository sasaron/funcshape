//go:build cgo

package featureenvy_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/featureenvy"
)

func TestAnalyzer_TypeInCgoFile_Reports(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), featureenvy.Analyzer, "cgo")
}
