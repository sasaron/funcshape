// Package featureenvy reports functions that read the fields of one other type more than their own.
// The types here are aliases of the types in internal/featureenvy, which document their fields.
package featureenvy

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/featureenvy"
)

// Settings configure the analyzer.
type Settings = featureenvy.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = featureenvy.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return featureenvy.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return featureenvy.New(s) }
