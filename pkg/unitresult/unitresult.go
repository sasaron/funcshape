// Package unitresult reports named functions that return (struct{}, error). The types here are aliases of the types in
// internal/unitresult, which document their fields.
package unitresult

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/unitresult"
)

// Settings configure the analyzer.
type Settings = unitresult.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = unitresult.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return unitresult.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return unitresult.New(s) }
