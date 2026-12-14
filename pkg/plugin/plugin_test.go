package plugin_test

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"

	_ "github.com/sasaron/funcshape/pkg/plugin"
)

func TestPlugin_EachAnalyzer_RegisteredUnderItsName(t *testing.T) {
	for _, name := range []string{"wholeguard", "namedshadow", "unitresult", "narrowparam", "featureenvy"} {
		newPlugin, err := register.GetPlugin(name)
		if err != nil {
			t.Fatal(err)
		}
		p, err := newPlugin(nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		analyzers, err := p.BuildAnalyzers()
		if err != nil {
			t.Fatal(err)
		}
		if len(analyzers) != 1 || analyzers[0].Name != name {
			t.Errorf("%s: analyzers = %v, want one named %s", name, analyzers, name)
		}
		if got := p.GetLoadMode(); got != register.LoadModeTypesInfo {
			t.Errorf("%s: load mode = %q", name, got)
		}
	}
}

func TestPlugin_UnknownSetting_Rejected(t *testing.T) {
	newPlugin, err := register.GetPlugin("wholeguard")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newPlugin(map[string]any{"short-stmt": 1}); err == nil {
		t.Error("unknown key short-stmt was accepted")
	}
}

func TestPlugin_KnownSettings_Accepted(t *testing.T) {
	newPlugin, err := register.GetPlugin("wholeguard")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newPlugin(map[string]any{"short-stmts": 1, "all-conditions": true}); err != nil {
		t.Error(err)
	}
}
