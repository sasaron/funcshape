// Package wholeguard reports a function body wrapped in one if statement followed by a return, and suggests returning early. The types here are aliases of the types in
// internal/wholeguard, which document their fields.
package wholeguard

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/wholeguard"
)

// Settings configure the analyzer.
type Settings = wholeguard.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = wholeguard.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return wholeguard.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return wholeguard.New(s) }
