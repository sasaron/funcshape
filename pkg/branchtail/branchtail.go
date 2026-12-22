// Package branchtail reports if and switch statements whose every branch ends in the same statement. The types here are aliases of the types in
// internal/branchtail, which document their fields.
package branchtail

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/branchtail"
)

// Settings configure the analyzer.
type Settings = branchtail.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = branchtail.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return branchtail.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return branchtail.New(s) }
