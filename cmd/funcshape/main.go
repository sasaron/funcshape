// Command funcshape runs the wholeguard, namedshadow, unitresult, narrowparam and featureenvy analyzers.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/sasaron/funcshape/pkg/featureenvy"
	"github.com/sasaron/funcshape/pkg/namedshadow"
	"github.com/sasaron/funcshape/pkg/narrowparam"
	"github.com/sasaron/funcshape/pkg/unitresult"
	"github.com/sasaron/funcshape/pkg/wholeguard"
)

func main() {
	multichecker.Main(wholeguard.Analyzer, namedshadow.Analyzer, unitresult.Analyzer, narrowparam.Analyzer, featureenvy.Analyzer)
}
