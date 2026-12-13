# funcshape

[![release](https://img.shields.io/github/v/release/sasaron/funcshape)](https://github.com/sasaron/funcshape/releases)
[![go.dev docs](https://img.shields.io/badge/go.dev-docs-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/sasaron/funcshape)
[![ci](https://img.shields.io/github/actions/workflow/status/sasaron/funcshape/ci.yml?branch=main&label=ci&logo=github)](https://github.com/sasaron/funcshape/actions/workflows/ci.yml)
[![openssf scorecard](https://api.scorecard.dev/projects/github.com/sasaron/funcshape/badge)](https://scorecard.dev/viewer/?uri=github.com/sasaron/funcshape)

Go analyzers for three function shapes that existing linters do not report:

| Analyzer | Reports | Fix |
| --- | --- | --- |
| [wholeguard](#wholeguard) | a function body wrapped in one `if` followed by a `return` | yes |
| [namedshadow](#namedshadow) | `:=` that shadows a named result | no |
| [unitresult](#unitresult) | a named function that returns `(struct{}, error)` | no |

Each analyzer checks one rule. They are [`golang.org/x/tools/go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) analyzers, run by the `funcshape` command or by golangci-lint as [module plugins](https://golangci-lint.run/plugins/module-plugins/).

The API, the analyzer names and their settings may change until v1.

## Install

```sh
go install github.com/sasaron/funcshape/cmd/funcshape@latest
funcshape ./...
```

Binaries for Linux, macOS and Windows are on the [releases](https://github.com/sasaron/funcshape/releases) page.

`funcshape` is a [multichecker](https://pkg.go.dev/golang.org/x/tools/go/analysis/multichecker): `-wholeguard` runs only that analyzer, `-fix` applies the suggested fixes, and each setting is a flag prefixed with the analyzer's name, such as `-wholeguard.short-stmts=5`.

## wholeguard

Reports a function, method or function literal whose body is

- zero or more `var` declarations,
- one `if` statement without `else`,
- one `return` statement,

when the `if` body holds more than `short-stmts` statements and its condition compares `len(x)` with 0 or 1, a value with `nil`, or a string with `""`, alone or joined by `&&` and `||`.

```go
// reported
func missing(ctx context.Context, lines []Line) ([]Line, error) {
	var out []Line
	if len(lines) > 0 {
		rows, err := read(ctx, lines)
		if err != nil {
			return nil, err
		}
		for _, l := range rows { /* ... */ }
	}
	return out, nil
}

// after the fix
func missing(ctx context.Context, lines []Line) ([]Line, error) {
	var out []Line
	if len(lines) <= 0 {
		return out, nil
	}
	rows, err := read(ctx, lines)
	// ...
	return out, nil
}
```

Not reported:

- a statement other than `return` after the `if`, or a statement other than `var` before it
- an `if` with `else` (revive's `early-return` covers that)
- an `if` body of `short-stmts` statements or fewer, counted through nested blocks but not inside function literals
- an `if` body that ends with its own `return` while the final `return` calls a function: the `if` handles one case and the final `return` the other, as in `if src != nil { ...; return b, nil }; return os.ReadFile(name)`
- a function without a final `return`, where the `if` is the last statement (revive's `early-return` with `allowJump` covers that)

The fix negates the condition, copies the final `return` into the new `if`, and moves the body out one level. When the body ends with `return`, the final `return` is dropped. The report has no fix when the `if` has an init statement, when a name the body declares is also declared in the function or used by the final `return`, when the body contains a raw string spanning lines, or when a comment sits on the `{` line or between the `if` and the `return`.

| Setting | Default | |
| --- | --- | --- |
| `short-stmts` | 3 | largest `if` body, in statements, that is not reported |
| `all-conditions` | false | report any condition |
| `tests` | false | include `_test.go` files |

## namedshadow

Reports `x := ...` and `for x := range ...` that declare a variable with the name of a named result of the enclosing function, in an inner scope. Only `err` is checked by default.

```go
// reported: a deferred function reading err sees nil
func save() (err error) {
	defer func() { finish(err) }()
	if _, err := write(); err != nil {
		return err
	}
	return nil
}
```

Not reported:

- a declaration inside a function literal, which has its own results; a literal with named results is checked on its own
- a shadowing variable that never reaches the results: it is not in a `return` and not assigned to a named result

| Setting | Default | |
| --- | --- | --- |
| `all-results` | false | check every named result, not only `err` |
| `unused` | false | also report shadowing variables that never reach the results |
| `tests` | false | include `_test.go` files |

## unitresult

Reports a named function or method whose results are `(struct{}, error)`. The pair usually comes from a generic helper such as `InTx[T any](ctx, func(Tx) (T, error)) (T, error)`: when a callback's body is moved into a named function, its `struct{}` result moves with it although nothing reads it.

```go
// reported
func save(tx Tx) (struct{}, error) {
	return struct{}{}, tx.Exec(query)
}

// instead
func save(tx Tx) error {
	return tx.Exec(query)
}

_, err := InTx(ctx, func(tx Tx) (struct{}, error) { return struct{}{}, save(tx) })
```

Not reported:

- a method that implements an interface with that method, found among the interfaces named in the package, in the packages it imports directly, and written in its code (instantiations of generic interfaces included)
- a function used as a value, such as `InTx(ctx, save)`: where it is passed fixes its signature
- a named empty struct type such as `type Done struct{}`
- functions listed in `exclude`

| Setting | Default | |
| --- | --- | --- |
| `exclude` | none | functions not to report: `F`, `T.M`, `path/to/pkg.F` or `path/to/pkg.T.M` (comma-separated as a flag) |
| `tests` | false | include `_test.go` files |

An interface the package cannot see, such as one in a package that imports this one, is not found: exclude the method or add `var _ I = T{}` in a package that sees both.

## Files and nolint

Generated files (a `// Code generated ... DO NOT EDIT.` comment) are never inspected, `_test.go` files only with `tests`.

`//nolint:<analyzer>` comments work in both runners, with the rules golangci-lint uses: the comment covers its own line, and when it stands alone, the statement or declaration that starts on the next line. `//nolint` and `//nolint:all` cover every analyzer. The command honors them itself; under golangci-lint, golangci-lint does, so `nolintlint` sees every used directive.

## golangci-lint

Each analyzer is its own module plugin, so `//nolint:wholeguard` and `linters.enable` use the analyzer's name. Build a golangci-lint that includes them with `.custom-gcl.yml`:

```yaml
version: v2.16.0
plugins:
  - module: github.com/sasaron/funcshape
    import: github.com/sasaron/funcshape/plugin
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

## Dependencies

`golang.org/x/tools`, and `github.com/golangci/plugin-module-register` for the plugin package. The latter is the registry golangci-lint reads module plugins from, and depends on `golang.org/x/tools` only.

## Division of labor with existing linters

| Shape | Linter |
| --- | --- |
| `if c { ... } else { return }` and the other `else` shapes | revive [`early-return`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#early-return), [`indent-error-flow`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#indent-error-flow), [`superfluous-else`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#superfluous-else) |
| `if c { ... }` as the last statement of a block | revive `early-return` with `allowJump` |
| deeply nested `if` | [nestif](https://github.com/nakabonne/nestif) |
| any shadowed variable | govet [`shadow`](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/shadow) |
| long or complex functions | [funlen](https://github.com/ultraware/funlen), [gocognit](https://github.com/uudashr/gocognit), [cyclop](https://github.com/bkielbasa/cyclop) |

wholeguard covers the `if` without `else` that encloses the whole body and is followed by a `return`: `early-return` reports an `if` without `else` only when it is the last statement of its block (revive v1.17.1). namedshadow narrows govet's `shadow` to named results, where a shadow changes what a deferred function or a later bare `return` sees.

## Out of scope

These are left to review, because a program cannot tell them apart from code written on purpose:

- whether a function is split by phase (locking, reading, writing, building a value): the phases are not visible in the types or the syntax
- whether a function split out of another one is split again: nesting depth of extracted helpers says nothing about whether the split is right
- whether a refactoring changed behavior, such as the order of writes or of reading IDs and clocks: that takes the program's history, not one version of it

## Measured on other code

Counts of reports with default settings, from [`scripts/measure.sh`](scripts/measure.sh) on Go 1.27.5 and `k8s.io/client-go` v0.37.4 (`std` includes its `vendor` packages):

| | wholeguard | namedshadow | unitresult |
| --- | --- | --- | --- |
| standard library | 18 | 199 | 0 |
| `k8s.io/client-go` | 7 | 6 | 0 |

Read on the standard library: of wholeguard's 18 reports, 15 wrap the function's work in `x != nil`, `len(x) > 0` or `s != ""`, and 3 are lazy initializations (`if f.cache == nil { ...build...; f.cache = v }; return f.cache`), which the fix turns into an early return of the cached value. namedshadow's reports, in a sample of every 20th, are all `x, err := f()` or `if err := f(); err != nil` in an inner block that returns that `err` explicitly; they behave correctly today and change behavior only once a deferred function reads `err`. No code in either returns `(struct{}, error)`.

## Development

```sh
go test ./...
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...
sh scripts/measure.sh
```

The design and the alternatives considered are in [docs/design.md](docs/design.md).

## License

[Apache-2.0](LICENSE)
