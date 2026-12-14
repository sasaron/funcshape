// Package plugin registers wholeguard, namedshadow, unitresult, narrowparam and featureenvy as golangci-lint module
// plugins, one linter each. Import it from .custom-gcl.yml.
package plugin

import _ "github.com/sasaron/funcshape/internal/plugin" // registers the plugins in init
