// Package plugin registers one golangci-lint module plugin per analyzer, since the plugin name is the linter name nolint matches.
package plugin

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/featureenvy"
	"github.com/sasaron/funcshape/internal/namedshadow"
	"github.com/sasaron/funcshape/internal/narrowparam"
	"github.com/sasaron/funcshape/internal/unitresult"
	"github.com/sasaron/funcshape/internal/wholeguard"
)

func init() {
	register.Plugin("wholeguard", newPlugin(wholeguard.DefaultSettings, func(s wholeguard.Settings) *analysis.Analyzer {
		s.Nolint = false
		return wholeguard.New(s)
	}))
	register.Plugin("namedshadow", newPlugin(namedshadow.DefaultSettings, func(s namedshadow.Settings) *analysis.Analyzer {
		s.Nolint = false
		return namedshadow.New(s)
	}))
	register.Plugin("narrowparam", newPlugin(narrowparam.DefaultSettings, func(s narrowparam.Settings) *analysis.Analyzer {
		s.Nolint = false
		return narrowparam.New(s)
	}))
	register.Plugin("featureenvy", newPlugin(featureenvy.DefaultSettings, func(s featureenvy.Settings) *analysis.Analyzer {
		s.Nolint = false
		return featureenvy.New(s)
	}))
	register.Plugin("unitresult", newPlugin(unitresult.DefaultSettings, func(s unitresult.Settings) *analysis.Analyzer {
		s.Nolint = false
		return unitresult.New(s)
	}))
}

// golangci-lint applies nolint itself, so the analyzers must not.
func newPlugin[S any](defaults func() S, build func(S) *analysis.Analyzer) register.NewPlugin {
	return func(conf any) (register.LinterPlugin, error) {
		s := defaults()
		if conf != nil {
			raw, err := json.Marshal(conf)
			if err != nil {
				return nil, fmt.Errorf("encoding settings: %w", err)
			}
			// register.DecodeSettings starts from the zero value and would drop the defaults.
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&s); err != nil {
				return nil, fmt.Errorf("decoding settings: %w", err)
			}
		}
		return linter{build(s)}, nil
	}
}

type linter struct{ a *analysis.Analyzer }

func (l linter) BuildAnalyzers() ([]*analysis.Analyzer, error) { return []*analysis.Analyzer{l.a}, nil }

func (linter) GetLoadMode() string { return register.LoadModeTypesInfo }
