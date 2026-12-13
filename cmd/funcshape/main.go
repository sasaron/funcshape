// Command funcshape runs the wholeguard, namedshadow and unitresult
// analyzers.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/sasaron/funcshape/namedshadow"
	"github.com/sasaron/funcshape/unitresult"
	"github.com/sasaron/funcshape/wholeguard"
)

func main() {
	multichecker.Main(wholeguard.Analyzer, namedshadow.Analyzer, unitresult.Analyzer)
}
