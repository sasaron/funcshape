// Package narrowparam reports struct parameters of which an unexported function reads only one field.
// The types here are aliases of the types in internal/narrowparam, which document their fields.
package narrowparam

import (
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/narrowparam"
)

// Settings configure the analyzer.
type Settings = narrowparam.Settings

// Analyzer runs with DefaultSettings, changed through its flags.
var Analyzer = narrowparam.Analyzer

// DefaultSettings returns the settings Analyzer starts from.
func DefaultSettings() Settings { return narrowparam.DefaultSettings() }

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer { return narrowparam.New(s) }
