# Design

## Background

Three function shapes recur in Go code reviews and no common linter reports them.

- A function whose whole body sits inside `if len(x) > 0 { ... }`, followed by `return`. revive's `early-return` reports `if`/`else` chains, and with `allowJump` an `if` that ends its block, but not an `if` followed by a `return` (revive v1.17.1, `internal/ifelse`).
- `x, err := f()` in an inner scope of a function whose result is named `err`. govet's `shadow` reports it among every other shadowed variable, and is noisy enough that it is rarely enabled.
- A named function returning `(struct{}, error)`, left over from moving the body of a callback for a generic helper (`InTx[T]`) into its own function.

## Goals and scope

Goals:

- One analyzer per rule: `wholeguard`, `namedshadow`, `unitresult`.
- Run them from a multichecker command and from golangci-lint as module plugins, with the same settings and the same `//nolint` rules.
- Report at the place to change: the `if`, the `:=` identifier, the result list.
- A suggested fix for `wholeguard`, formatted as gofmt would.

Not goals:

- Shapes existing linters report (`else` after `return`, nesting depth, any shadowing).
- Rules a program cannot decide: whether a function is split by execution phase, whether extracted functions are split again, whether a refactoring kept the order of side effects.
- Rules tied to one code base's naming, such as "functions named `lock*` only call `Lock*` methods".

## Assumptions and constraints

- Go 1.27 or later, `golang.org/x/tools` v0.54.0, golangci-lint v2.16.0, `github.com/golangci/plugin-module-register` v0.1.2.
- Dependencies are `golang.org/x/tools` and `plugin-module-register`. The latter is required to register module plugins and depends only on `golang.org/x/tools`.
- golangci-lint names a module plugin's issues after the plugin, not the analyzer (`pkg/lint/lintersdb/builder_plugin_module.go`: one `goanalysis.NewLinter(name, ...)` per plugin name).
- golangci-lint applies `//nolint` itself and, with `nolintlint`, reports directives that suppressed nothing.

## Overview

```text
internal/filter        file selection and nolint handling shared by the analyzers
internal/wholeguard    the analyzers: Settings, DefaultSettings, New, Analyzer with flags
internal/namedshadow
internal/unitresult
internal/plugin        one golangci-lint module plugin per analyzer
pkg/<analyzer>         aliases and one-statement functions over internal/<analyzer>
pkg/plugin             imports internal/plugin for its registrations
cmd/funcshape          multichecker over pkg/<analyzer>
scripts/measure.sh     counts reports on the standard library and k8s.io/client-go
```

Code lives under `internal/` and `pkg/` holds what callers import. The import rules are in AGENTS.md and depguard checks them.

Settings flow one way into each analyzer:

```text
command line flags ──► Settings (owned by Analyzer) ──► run
golangci-lint settings ──► JSON over DefaultSettings ──► New(Settings) ──► run
```

## Detailed design

### Settings

Each analyzer package exports `Settings` (JSON tags in kebab case), `DefaultSettings`, `New(Settings)` and `Analyzer`. `Analyzer` owns a `Settings` value bound to its flags; `New` copies its argument. No package-level variable holds settings, so analyzers built with different settings can run in one process.

The plugin decodes golangci-lint's `settings` map over `DefaultSettings` with unknown fields rejected. `register.DecodeSettings` is not used because it decodes into a zero value and would drop defaults such as `short-stmts: 3`.

### Files and nolint

`internal/filter` skips generated files (`ast.IsGenerated`) and, unless `tests` is set, files ending in `_test.go`. Generated files are always skipped: the rules are about code a person writes.

When `nolint` is true (the command's default), the analyzer drops diagnostics covered by a `//nolint` comment naming it, `all`, or nothing. A comment covers its comment group's lines, and a node starting on the next line in the same column is covered to its end, as golangci-lint does (`pkg/result/processors/nolint_filter.go`). The plugin sets `nolint` to false: if the analyzer dropped the diagnostic, golangci-lint would see no issue and `nolintlint` would call the directive unused.

### wholeguard

A body matches when it is `var` declarations, then an `if` without `else`, then a `return`. The condition must compare `len(x)` with 0 or 1, a value with `nil`, or a string with `""`, alone or joined by `&&` and `||`, unless `all-conditions` is set. The `if` body must have more than `short-stmts` statements, counted through nested blocks and not inside function literals; counting only top-level statements would miss a body of one `for` loop with a long body.

When the `if` body ends with `return` and the final `return` calls a function, the function is not reported: the `if` is one case and the final `return` another (`if src != nil { ... return }; return os.ReadFile(name)`). This was found by reading the reports on the standard library.

The fix replaces the text from `if` to the final `return`. It writes `if <negated condition> { <final return> }`, keeping a line comment that followed the `{`, then the body with one leading tab removed per line, then keeps the final `return` unless the body ends with `return` or `panic`. The negation inverts comparison operators and applies De Morgan's laws through `&&` and `||`, adding parentheses by operator precedence; any other expression becomes `!x` or `!(x)`. The fix is withheld when:

- the `if` has an init statement, whose variable would move to the function scope;
- a name declared directly in the `if` body is also declared in the function scope (a `:=` would become an assignment) or appears in the final `return` (it would refer to the body's variable);
- the body contains a raw string spanning lines, whose content would be re-indented;
- a block comment follows the `{`, or a comment sits between the `if` and the final `return`, where it would be lost.

### namedshadow

For each function declaration and literal with named results, it walks the body without entering nested literals and looks at `:=` and `range` with `:=`. An identifier is reported when `TypesInfo.Defs` gives it a new variable with the name of a checked result. At the function's top level `:=` reuses the result, so `Defs` has no new object and nothing is reported. By default the variable must reach the results: it appears in a `return`, or on the right of `=` to a named result.

### unitresult

For each `FuncDecl` it checks that the signature's results are an unnamed empty struct and `error`. It skips:

- methods for which `types.Implements(T or *T, I)` holds for an interface `I` with a method of that name, where `I` is a non-generic interface named in the package or its direct imports, or any interface type recorded in `TypesInfo.Types` (instantiated generic interfaces included);
- functions referenced other than as a call's callee, found from `TypesInfo.Uses`;
- entries of `exclude`, matched as `F`, `T.M`, `path.F` or `path.T.M`.

Interfaces and function values are collected only when a package has a candidate.

## Alternatives considered

- Packages at the module root instead of `internal/` and `pkg/`. Rejected: `pkg/` stays a list of what callers may use, and the analyzers can change inside `internal/`.
- One golangci-lint plugin for all analyzers. Rejected: issues would be named after the plugin, so `//nolint:wholeguard` would not match.
- Putting the plugin in a nested module to keep the root module on `golang.org/x/tools` only. Rejected: two tag series (`v0.1.0`, `plugin/v0.1.0`) and a `go.mod` bump in the plugin module per release, for one dependency that itself depends only on `golang.org/x/tools`.
- Letting golangci-lint alone handle `//nolint` and generated files. Rejected for the command: it has no such filter. Kept for the plugin's `//nolint`, as described above.
- Reporting `unitresult` functions passed as values. Rejected: the receiving parameter fixes the signature, and wrapping it in a literal only moves the `struct{}`.
- A `lockonly` analyzer that guesses lock functions by name. Not included: it depends on one code base's naming of transactions and lock methods, which a general analyzer can only guess.

## Risks and open questions

- `unitresult` cannot see interfaces declared in packages that import the analyzed one, or in indirect imports. Such a method is reported; the user excludes it or adds `var _ I = T{}` where both are visible.
- `namedshadow` reports 199 places in the standard library with default settings. In a sample of every 20th report, all were `x, err := f()` or `if err := f(); err != nil` in an inner block that returns that `err` explicitly: correct until a deferred function reads `err`. Whether the default should require a `defer` in the function is open; the measurements to decide it are the reports kept by `scripts/measure.sh`.
- `wholeguard`'s rule for terminating bodies relies on "the final return calls a function". A final `return x.field` that is the main path is still reported.
- golangci-lint's module plugin API (`plugin-module-register` v0.1.x) is pre-1.0.

## Verification

- `analysistest` through `pkg/`, one testdata package per behavior: reported shapes, not-reported shapes, boundaries (statement limit, `else`, function literals, generics, interface methods, generated files, `_test.go` files, `//nolint`), and each setting.
- `analysistest.RunWithSuggestedFixes` with `.golden` files for `wholeguard`, plus a check that the fixed source equals its `gofmt` output and that at least one fix was suggested: analysistest formats before comparing, and skips the golden file of a source without fixes.
- A test that the plugin registers each analyzer under its own name and rejects unknown settings.
- CI builds golangci-lint with this checkout as a module plugin and runs it on this repository, and checks that testdata and golden files are gofmt-formatted.
- `scripts/measure.sh` on the standard library and `k8s.io/client-go`; the counts are in the README.
