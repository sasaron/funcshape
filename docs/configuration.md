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

### narrowparam

| Setting | Default | |
| --- | --- | --- |
| `max-read` | 1 | most fields a reported parameter may have read; 1 or more |
| `min-fields` | 4 | fewest fields a struct needs for its parameters to be checked; 1 or more |
| `max-affinity` | 0.25 | share of the members a function touches, belonging to the struct, from which on the function is not reported; above 1 turns this off |
| `exported` | false | also check exported functions and methods |
| `tests` | false | include `_test.go` files |

### featureenvy

| Setting | Default | |
| --- | --- | --- |
| `min-foreign-fields` | 5 | fewest fields of other types a reported function reads (ATFD); 1 or more |
| `max-providers` | 3 | most types whose fields a reported function reads, its receiver aside (FDP); 1 or more |
| `max-own-share` | 0.333 (1/3) | share of the fields read that belong to the receiver from which on a function is not reported (LAA) |
| `min-target-share` | 0.5 | share of the members a function touches that must belong to the envied type |
| `conversions` | false | report a function that converts the envied type into another type of its package even when the package does so once; false reports it only when the package builds that type from the envied type's fields in two places or more |
| `other-packages` | false | also report types declared in other packages of the module |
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
    version: v0.1.1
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
    - narrowparam
    - featureenvy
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
      narrowparam:
        type: module
        description: reports struct parameters of which an unexported function reads only one field
        settings:
          max-read: 1
      featureenvy:
        type: module
        description: reports functions that read the fields of one other type more than their own
        settings:
          min-foreign-fields: 5
```

An unknown key under `settings` stops golangci-lint with an error. `golangci-lint run --fix` applies wholeguard's fix.

### Choosing the version

Put a release tag of this repository in `version`. `golangci-lint custom` builds golangci-lint at its `version` together with this module, and Go's minimum version selection picks the higher `golang.org/x/tools` and Go version of the two. A golangci-lint that requires older ones is upgraded, which can change what its own linters report.

funcshape requires Go 1.26 and `golang.org/x/tools` v0.52.0, the versions golangci-lint v2.15.0 requires, so golangci-lint v2.15.0 and later build with their own versions. CI builds the plugin with v2.15.0 and v2.16.0.
