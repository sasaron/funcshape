// Package namedshadow reports := declarations that shadow a named result of the enclosing function. The types here are aliases of the types in
// internal/namedshadow, which document their fields.
package namedshadow

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/namedshadow"
)

// Settings configure the analyzer.
type Settings = namedshadow.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = namedshadow.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return namedshadow.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return namedshadow.New(s) }
