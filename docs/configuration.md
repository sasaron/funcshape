# Configuration

## Settings

Every setting is a flag of the command, prefixed with the analyzer's name (`-wholeguard.short-stmts=5`), and a key under the plugin's `settings` in `.golangci.yml` (`short-stmts: 5`). The names are the same in both.

### wholeguard

| Setting | Default | |
| --- | --- | --- |
| `short-stmts` | 3 | largest `if` body, in statements, that is not reported; 0 or more |
| `all-conditions` | false | report any condition |
| `tests` | false | include `_test.go` files |

### namedshadow

| Setting | Default | |
| --- | --- | --- |
| `all-results` | false | check every named result, not only `err` |
| `unused` | false | also report shadowing variables that never reach the results |
| `tests` | false | include `_test.go` files |

### unitresult

| Setting | Default | |
| --- | --- | --- |
| `exclude` | none | functions not to report: `F`, `T.M`, `path/to/pkg.F` or `path/to/pkg.T.M` (comma-separated as a flag) |
| `tests` | false | include `_test.go` files |

`nolint` (default true) makes the analyzer itself drop diagnostics under `//nolint` comments. The plugin sets it to false, because golangci-lint applies `//nolint` itself.

## Command

`funcshape` is a [multichecker](https://pkg.go.dev/golang.org/x/tools/go/analysis/multichecker). `-wholeguard` runs only that analyzer, `-fix` applies the suggested fixes, and `-json` prints the diagnostics as JSON. It exits with status 3 when it reports anything.

## golangci-lint

Each analyzer is its own module plugin, so `//nolint:wholeguard` and `linters.enable` use the analyzer's name. Build a golangci-lint that includes them with `.custom-gcl.yml`:

```yaml
version: v2.16.0
plugins:
  - module: github.com/sasaron/funcshape
    import: github.com/sasaron/funcshape/pkg/plugin
    version: v0.1.0
```

```sh
golangci-lint custom   # writes ./custom-gcl
./custom-gcl run ./...
```

and enable the plugins in `.golangci.yml`:

```yaml
version: "2"
linters:
  enable:
    - wholeguard
    - namedshadow
    - unitresult
  settings:
    custom:
      wholeguard:
        type: module
        description: reports functions whose whole body is wrapped in an if statement
        settings:
          short-stmts: 3
      namedshadow:
        type: module
        description: reports := declarations that shadow a named result
        settings:
          all-results: false
      unitresult:
        type: module
        description: reports named functions that return (struct{}, error)
        settings:
          exclude:
            - example.com/app/store.Store.Save
```

An unknown key under `settings` stops golangci-lint with an error. `golangci-lint run --fix` applies wholeguard's fix.

### Choosing the version

Put a release tag of this repository in `version`. `golangci-lint custom` builds golangci-lint at its `version` together with this module, and Go's minimum version selection picks the higher `golang.org/x/tools` of the two. This repository's `go.mod` names the `golang.org/x/tools` it was tested with; a golangci-lint that requires an older one is upgraded to it. CI builds with the golangci-lint version written in `.custom-gcl.yml` here; to use a golangci-lint older than that, pick a funcshape release whose `.custom-gcl.yml` names a version at or below yours.
