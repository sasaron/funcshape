# Support scope

funcshape promises the following:

- Each analyzer reports the shape [analyzers.md](analyzers.md) describes, except the cases listed there under "Not reported".
- wholeguard's fix is withheld in the cases [analyzers.md](analyzers.md) lists. Otherwise the fixed function compiles, behaves as before and keeps its comments, and the edit is gofmt-formatted.
- Generated files (a `// Code generated ... DO NOT EDIT.` comment) are never inspected, and `_test.go` files only with `tests`. Files cmd/cgo translates from hand-written source are inspected, without wholeguard's fix.
- A `//nolint` comment covers the same code in both runners, with the rules golangci-lint uses: a directive covers its comment group's lines, and a node that starts on the next line in the same column is covered to its end by the first directive that ends on the line above it. `//nolint` and `//nolint:all` cover every analyzer. The command applies them itself; under golangci-lint, golangci-lint does, so `nolintlint` sees every used directive.
- An unknown key under a plugin's `settings` stops golangci-lint with an error.
- The API, the analyzer names and their settings may change before v1.

The current analyzers have the limits below:

- unitresult looks at one package at a time. An interface the package does not reach, such as one in a package that imports it, is not found, and an exported function passed as a value from another package is still reported. Exclude the function, or add `var _ I = T{}` in a package that sees both.
- wholeguard tells "the `if` is one case and the final `return` the other" from "the final `return` is the exit for nothing to do" only by whether the final `return` calls a function. A final `return x.field` that is the main path is still reported.
- namedshadow reports a shadow that is returned explicitly even when nothing in the function reads the named result, such as a deferred function. Such code behaves correctly until one is added. A shadow that reaches the results only through another variable or a field is not reported without `unused`.
- wholeguard's fix is tested on sources with LF line endings only.
- narrowparam tells a helper that answers a question about the struct it takes from a struct passed down for one field only by the share of the function's members that belong to the struct. A helper that also touches many other members is reported, and a function to narrow that touches few is not. A function used as a value only in the package's `_test.go` files is reported, as unitresult's is. A nested module whose path extends the analyzed module's counts as the same module.
- featureenvy reports a function that converts a type into another type of its own package only when the package writes that conversion in two places or more, counting composite literals that read two fields of the type or more; it does not tell two such literals that build different parts apart. It does not count accessor methods as field reads.
- The plugin is built and tested with golangci-lint v2.15.0 and v2.16.0, and the analyzers with Go 1.26 and `golang.org/x/tools` v0.52.0.

## Division of labor with existing linters

| Shape | Linter |
| --- | --- |
| `if c { ... } else { return }` and the other `else` shapes | revive [`early-return`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#early-return), [`indent-error-flow`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#indent-error-flow), [`superfluous-else`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#superfluous-else) |
| `if c { ... }` as the last statement of a block | revive `early-return` with `allowJump` |
| deeply nested `if` | [nestif](https://github.com/nakabonne/nestif) |
| any shadowed variable | govet [`shadow`](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/shadow) |
| unused parameters, parameters that always get the same value | [unparam](https://github.com/mvdan/unparam), revive [`unused-parameter`](https://github.com/mgechev/revive/blob/master/RULES_DESCRIPTIONS.md#unused-parameter) |
| struct fields no code uses, writes no one reads | staticcheck `unused` (U1000), govet [`unusedwrite`](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/unusedwrite) |
| long or complex functions | [funlen](https://github.com/ultraware/funlen), [gocognit](https://github.com/uudashr/gocognit), [cyclop](https://github.com/bkielbasa/cyclop) |

wholeguard covers the `if` without `else` that encloses the whole body and is followed by a `return`: `early-return` reports an `if` without `else` only when it is the last statement of its block (revive v1.17.1). namedshadow narrows govet's `shadow` to named results, where a shadow decides whether a deferred function reading the result sees the error. narrowparam looks at what unparam does not: a parameter that is used, but for one field of a struct. featureenvy counts the fields a function reads by the type that declares them, which none of the linters above does.

## Out of scope

These are left to review, because a program cannot tell them apart from code written on purpose:

- whether a function is split by phase (locking, reading, writing, building a value): the phases are not visible in the types or the syntax
- whether a function split out of another one is split again: nesting depth of extracted helpers says nothing about whether the split is right
- whether a refactoring changed behavior, such as the order of writes or of reading IDs and clocks: that takes the program's history, not one version of it

A rule that depends on one code base's naming, such as "a function named `lock*` calls only `Lock*` methods", is not added here either: a general analyzer can only guess the names.

## Measured on other code

Counts of reports with default settings, from [`scripts/measure.sh`](../scripts/measure.sh) on Go 1.27.3 and `k8s.io/client-go` v0.37.4 (`std` includes its `vendor` packages):

| | wholeguard | namedshadow | unitresult | narrowparam | featureenvy |
| --- | --- | --- | --- | --- | --- |
| standard library | 13 | 198 | 0 | 0 | 102 |
| `k8s.io/client-go` | 7 | 6 | 0 | 1 | 13 |

Read on the standard library: of wholeguard's 13 reports, 11 wrap the function's work in `x != nil`, `len(x) > 0` or `s != ""`, and 2 are lazy initializations (`if f.cache == nil { ...build...; f.cache = v }; return f.cache`), which the fix turns into an early return of the cached value. 7 of the 13 come with a fix; for the other 6 the fix is withheld by the cases in [analyzers.md](analyzers.md). namedshadow's reports, in a sample of every 20th, are all `x, err := f()` or `if err := f(); err != nil` in an inner block that returns that `err` explicitly; they behave correctly today and change behavior only once a deferred function reads `err`. No code in either returns `(struct{}, error)`. narrowparam reports nothing in the standard library, which mostly passes structs by pointer. The standard library has no module path, so only structs of the analyzed package are checked there; its one value parameter of such a struct read for one field (`checkPriority` in the HTTP/2 server) is in a function that touches few other members, so its share of the struct is above 0.25.

featureenvy's 102 reports in the standard library are 30 under `runtime`, which works on the fields of `mspan`, `mheap`, `sudog` and the like from functions that are not their methods, and the rest spread over `crypto`, `net`, `go` and others; in `k8s.io/client-go`, 8 of the 13 read a configuration struct (`Config`, `TLSConfig`, `TLSClientConfig`) to build something from it. They were counted, not each read.
