# funcshape

[![release](https://img.shields.io/github/v/release/sasaron/funcshape)](https://github.com/sasaron/funcshape/releases)
[![go.dev docs](https://img.shields.io/badge/go.dev-docs-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/sasaron/funcshape)
[![ci](https://img.shields.io/github/actions/workflow/status/sasaron/funcshape/ci.yml?branch=main&label=ci&logo=github)](https://github.com/sasaron/funcshape/actions/workflows/ci.yml)
[![openssf scorecard](https://api.scorecard.dev/projects/github.com/sasaron/funcshape/badge)](https://scorecard.dev/viewer/?uri=github.com/sasaron/funcshape)

funcshape reports five function shapes that existing linters do not:

| Analyzer | Reports | Fix |
| --- | --- | --- |
| [wholeguard](docs/analyzers.md#wholeguard) | a function body wrapped in one `if` followed by a `return` | yes |
| [namedshadow](docs/analyzers.md#namedshadow) | `:=` that shadows a named result | no |
| [unitresult](docs/analyzers.md#unitresult) | a named function that returns `(struct{}, error)` | no |
| [featureenvy](docs/analyzers.md#featureenvy) | a function that reads the fields of one other type of its package more than its own | no |
| [branchtail](docs/analyzers.md#branchtail) | an `if` with `else`, or a `switch` with `default`, whose every branch ends in the same statement | no |

They are [`golang.org/x/tools/go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) analyzers, run by the `funcshape` command or by golangci-lint as [module plugins](https://golangci-lint.run/plugins/module-plugins/), one linter per analyzer.

The API, the analyzer names and their settings may change until v1.

funcshape does not:

- inspect generated files, or offer wholeguard's fix in files cmd/cgo translates
- look across packages: an interface or a use of a function as a value in another package is not seen
- report what other linters report: `else` after `return`, deep nesting, every shadowed variable ([docs/support-scope.md](docs/support-scope.md#division-of-labor-with-existing-linters))
- decide whether a function is split by phase or whether a refactoring kept its behavior

## Requirements

- Go 1.26 or later
- For the plugins: golangci-lint v2 with `golangci-lint custom` (tested with v2.15.0 and v2.16.0)

## Install

```sh
go install github.com/sasaron/funcshape/cmd/funcshape@latest
```

Binaries for Linux, macOS and Windows are on the [releases](https://github.com/sasaron/funcshape/releases) page. The packages to import are under `pkg/`:

- `github.com/sasaron/funcshape/pkg/wholeguard`, `pkg/namedshadow`, `pkg/unitresult`, `pkg/featureenvy` and `pkg/branchtail`: each analyzer, with `Settings`, `DefaultSettings`, `New` and `Analyzer`
- `github.com/sasaron/funcshape/pkg/plugin`: registers the golangci-lint module plugins

## Usage

```sh
funcshape ./...
funcshape -fix -wholeguard ./...
funcshape -wholeguard.short-stmts=5 -namedshadow.all-results ./...
```

For golangci-lint, build a binary that includes the plugins with `.custom-gcl.yml`:

```yaml
version: v2.16.0
plugins:
  - module: github.com/sasaron/funcshape
    import: github.com/sasaron/funcshape/pkg/plugin
    version: latest
```

and enable them by name in `.golangci.yml`:

```yaml
version: "2"
linters:
  enable:
    - wholeguard
    - namedshadow
    - unitresult
    - featureenvy
    - branchtail
  settings:
    custom:
      wholeguard:
        type: module
      namedshadow:
        type: module
      unitresult:
        type: module
      featureenvy:
        type: module
      branchtail:
        type: module
```

```sh
golangci-lint custom
./custom-gcl run ./...
```

`//nolint:wholeguard` works in both. Generated files are not inspected, and `_test.go` files only with the `tests` setting.

## Guides

- [docs/analyzers.md](docs/analyzers.md): what each analyzer reports and does not, and wholeguard's fix
- [docs/configuration.md](docs/configuration.md): the settings, the command, golangci-lint and choosing the plugin version
- [docs/support-scope.md](docs/support-scope.md): what funcshape promises, its limits, the other linters it leaves shapes to, and counts on the standard library and `k8s.io/client-go`
- [docs/design.md](docs/design.md): the design and its reasons

## Development

```sh
go vet ./...
go test ./...
go test -race -short ./...
golangci-lint run
sh scripts/measure.sh
```

`scripts/measure.sh` runs the analyzers on the standard library and `k8s.io/client-go` and keeps the reports in `measure-out/`; the counts in [docs/support-scope.md](docs/support-scope.md) come from it.

## License

Apache-2.0
