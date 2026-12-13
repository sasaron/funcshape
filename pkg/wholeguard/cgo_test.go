//go:build cgo

package wholeguard_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/sasaron/funcshape/pkg/wholeguard"
)

func TestAnalyzer_CgoFile_ReportsWithoutFix(t *testing.T) {
	results := analysistest.Run(t, analysistest.TestData(), wholeguard.Analyzer, "cgo")
	assertNoFixes(t, results)
}
