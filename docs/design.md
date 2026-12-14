# Design

## Background

Five function shapes recur in Go code reviews and no common linter reports them.

- A function whose whole body sits inside `if len(x) > 0 { ... }`, followed by `return`. revive's `early-return` reports `if`/`else` chains, and with `allowJump` an `if` that ends its block, but not an `if` followed by a `return` (revive v1.17.1, `internal/ifelse`).
- `x, err := f()` in an inner scope of a function whose result is named `err`. govet's `shadow` reports it among every other shadowed variable, and is noisy enough that it is rarely enabled.
- A named function returning `(struct{}, error)`, left over from moving the body of a callback for a generic helper (`InTx[T]`) into its own function.
- A function that takes a whole struct, such as a use case's input or an entity, and reads one field of it, which Eder et al. call stamp coupling (the callee does not need all the data it is passed; Myers's stamp coupling is only the sharing of a data structure). unparam reports parameters that are unused or always get the same value, and staticcheck's `unused` reports fields no code uses; none counts the fields one function reads. `interfacer`, which narrowed parameters to interfaces, was deprecated because it suggested bad interfaces, and is not in golangci-lint v2.
- A function that reads the fields of one other type more than its own, Feature Envy, often the same conversion written in several functions. reek (Ruby) and PMD's design rules (Java) report it; golangci-lint v2.16.0 has no linter that counts the fields a function reads by the type that declares them.

## Goals and scope

Goals:

- One analyzer per rule: `wholeguard`, `namedshadow`, `unitresult`, `narrowparam`, `featureenvy`.
- Run them from a multichecker command and from golangci-lint as module plugins, with the same settings and the same `//nolint` rules.
- Report at the place to change: the `if`, the `:=` identifier, the function name, the parameter.
- A suggested fix for `wholeguard`, formatted as gofmt would.

Not goals:

- Shapes existing linters report (`else` after `return`, nesting depth, any shadowing).
- Rules a program cannot decide: whether a function is split by execution phase, whether extracted functions are split again, whether a refactoring kept the order of side effects.
- Rules tied to one code base's naming, such as "functions named `lock*` only call `Lock*` methods".

## Assumptions and constraints

- Go 1.26 or later, `golang.org/x/tools` v0.52.0, golangci-lint v2.15.0 and v2.16.0, `github.com/golangci/plugin-module-register` v0.1.2. The Go and `golang.org/x/tools` versions are those golangci-lint v2.15.0 requires: `golangci-lint custom` builds golangci-lint together with this module, and a higher requirement here would change the analyzers golangci-lint itself runs.
- Dependencies are `golang.org/x/tools` and `plugin-module-register`. The latter is required to register module plugins and depends only on `golang.org/x/tools`.
- golangci-lint names a module plugin's issues after the plugin, not the analyzer (`pkg/lint/lintersdb/builder_plugin_module.go`: one `goanalysis.NewLinter(name, ...)` per plugin name).
- golangci-lint applies `//nolint` itself and, with `nolintlint`, reports directives that suppressed nothing.

## Overview

```text
internal/filter        file selection and nolint handling shared by the analyzers
internal/wholeguard    the analyzers: Settings, DefaultSettings, New, Analyzer with flags
internal/namedshadow
internal/unitresult
internal/narrowparam
internal/featureenvy
internal/fixedsig       functions whose signature is fixed by an interface or by being passed as a value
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

`internal/filter` skips generated files (`ast.IsGenerated`) and, unless `tests` is set, files ending in `_test.go`. Generated files are always skipped: the rules are about code a person writes. A file cmd/cgo translated starts with `// Code generated by cmd/cgo; DO NOT EDIT.` and maps its package clause to the hand-written file with `//line`; such a file is inspected unless another comment marks it generated, and is flagged so wholeguard offers no fix on the translated text.

When `nolint` is true (the command's default), the analyzer drops diagnostics covered by a `//nolint` comment naming it, `all`, or nothing. A comment covers its comment group's lines, and a node starting on the next line in the same column is covered to its end by the first directive, of any linter, that ends on the line above it, as golangci-lint does (`pkg/result/processors/nolint_filter.go`). The plugin sets `nolint` to false: if the analyzer dropped the diagnostic, golangci-lint would see no issue and `nolintlint` would call the directive unused.

### wholeguard

A body matches when it is `var` declarations, then an `if` without `else`, then a `return`. The condition must compare `len(x)` with 0 or 1, a value with `nil`, or a string with `""`, alone or joined by `&&` and `||`, unless `all-conditions` is set. `x != nil` for a value implementing `error` does not count: `if err != nil { ... }` is an error branch, while `if err == nil { ... }` guards the work. The `if` body must have more than `short-stmts` statements, counted as the elements of every block and `case` clause and not inside function literals; counting only top-level statements would miss a body of one `for` loop with a long body, and counting every `ast.Stmt` would count a `for` clause's init and post. A negative `short-stmts` is an error.

When the `if` body ends with `return` or a call to the built-in `panic` and the final `return` calls a function, the function is not reported: the `if` is one case and the final `return` another (`if src != nil { ... return }; return os.ReadFile(name)`). This was found by reading the reports on the standard library.

The fix replaces the text from `if` to the final `return`. It writes `if <negated condition> { <final return> }`, with the final return's continuation lines indented one more level, then the body with one leading tab removed per line, then keeps the final `return` unless the body ends with `return` or a call to the built-in `panic`. A line comment after the `{` moves to the top of the body, which it describes under the old condition; a `//nolint` comment stays on the `if` line, where it applies. Lines are found by physical position, since a `//line` directive moves `Position`. The negation inverts comparison operators and applies De Morgan's laws through `&&` and `||`, adding parentheses by operator precedence; a comparison of floating-point or complex values becomes `!(...)` because the inverted operator differs for NaN, and any other expression becomes `!x` or `!(x)`. The fix is withheld when:

- the `if` has an init statement, whose variable would move to the function scope;
- a name declared directly in the `if` body is also declared in the function scope (a `:=` would become an assignment) or appears in the final `return` (it would refer to the body's variable);
- the body or the final `return` contains a raw string spanning lines, whose content would be re-indented;
- a comment sits inside the condition, a block comment follows the `{`, a comment sits between the `if` and the final `return`, or, when the final `return` is dropped, a comment follows it on its line, where it would be lost or attach to another statement;
- the file is one cmd/cgo translated, whose text is not the source to change.

### namedshadow

For each function declaration and literal with named results, it walks the body without entering nested literals and looks at `:=`, `range` with `:=`, and type switches that declare a variable. An identifier is reported when `TypesInfo.Defs` gives it a new variable with the name of a checked result; a type switch's variables are one per clause, in `TypesInfo.Implicits`. At the function's top level `:=` reuses the result, so `Defs` has no new object and nothing is reported. By default the variable must reach the results: it appears in a `return`, or on the right of `=` to a named result.

### unitresult

For each `FuncDecl` it checks that the signature's results are an unnamed empty struct and `error`. It skips:

- methods for which `types.Implements(T or *T, I)` holds for an interface `I` with a method of that name, where `T` is the receiver's type or a type of the package whose method set resolves the name to this method through embedding (`types.LookupFieldOrMethod`), and `I` is a non-generic interface named in the package or its direct imports, an interface type recorded in `TypesInfo.Types`, or a parameter or result type of a signature in `TypesInfo.Types` or `TypesInfo.Instances` (which reaches indirect imports and inferred type arguments);
- functions referenced other than as a call's callee, found from `TypesInfo.Uses`;
- entries of `exclude`, matched as `F`, `T.M`, `path.F` or `path.T.M`.

Interfaces and function values are collected only when a package has a candidate. This search is `internal/fixedsig`, which narrowparam and featureenvy share.

### narrowparam

For each `FuncDecl` with a body, unexported unless `exported` is set, it takes the parameters whose type is a named struct, passed by value, declared in the analyzed module (`pass.Module`; the package itself when the driver gives no module) with at least `min-fields` fields. A pointer is left out: the field narrowed from it would be read at the call instead of where the body reads it, which changes what a closure, a loop or a branch sees and turns a nil pointer the body never reads into a panic at the caller. Functions whose signature `internal/fixedsig` finds fixed are skipped, and so are functions whose name, with the receiver's type name, also appears in `pass.IgnoredFiles`, parsed for syntax only, since another build's version may use the parameter whole.

In the body, each use of the parameter must be the base of a field selection (`TypesInfo.Selections` of kind `FieldVal`); the field counted is the top-level one, `Index()[0]`. The parameter counts as used whole, and is not reported, when it is used any other way, when an assignment, `++`, `--`, `&`, a `range` with `=`, or the slicing of an array reaches it through fields, indexes or dereferences, when a method with a pointer receiver is called on one of its fields, or when it is in an argument of `unsafe.Offsetof`. It is reported when the fields read number from 1 to `max-read`, fewer than the struct has, are all exported, and have types the function's package can name (no unexported type of another package, no type of an `internal` package it cannot import).

Then it measures how much of the function is about `T`. `D(f)` is the set of members the body selects (`TypesInfo.Selections`, fields and methods) and the package-level functions it uses, both limited to the module. A member is keyed by its object and by the type that declares it, found by following `Selection.Index()` through embedded fields for a field and from the receiver for a method, so a promoted `sync.Mutex.Lock` belongs to `sync.Mutex` and two types named `Order` in different packages do not share members. `D_T(f)` is the part declared by `T`. The parameter is reported only when `|D_T(f)| / |D(f)| < max-affinity`; at or above it, the function is about `T`. A value above 1 turns this off. This is the LAA of Lanza and Marinescu's Feature Envy (the share of the attributes a method uses that are its own class's), with the function's parameter type in place of the class. The standard library and other modules are left out of the sets, as JMove (Sales et al.) leaves out `java.lang` and `java.util`; otherwise every function would count the same `context` and `time` members. Calls in the package that pass `T` as a composite literal are counted and named in the message: generic instantiations and method expressions (whose receiver comes first) are followed, a call such as `f(pair())` counts without a literal, and calls in `_test.go` files count only for a function declared in one, so the package and its test variant report the same.

The ratio separates the two kinds of report the first version mixed. On one application (the 1,892 non-test Go files of its `internal/` and `cmd/` trees), 22 of 87 reports read evenly were labeled by hand: 14 took a struct to read one ID or flag in a function that also used transactions, ID generators and other types, and 8 were small helpers about the struct, such as `lineOf(o Order, sku string)`. Because each reads one field of `T`, the ratio is close to `1/|D(f)|`: of the 22, 9 touched 4 members or fewer, 1 touched 5 and 12 touched 6 to 20, and the helpers were all among the 10 smaller ones. With `max-affinity` 0.25, 19 of the 22 agree with the labels (2 functions to narrow, which touch 4 members or fewer, are left out, and 1 helper stays), and the application has 48 reports. Of 11 reports outside the 22, read afterwards, 9 or 10 were functions to narrow. Exported functions stay out by default because their parameter types are part of the API, often a domain rule that takes the entity; with them the application had 60 reports. The threshold is fitted to these 22 functions; it has no other basis, and the setting exists to change it.

Other measures were considered and not used:

- `|R(f,p)| / |F(T)|`, the share of the struct used (Eder et al.'s stamp coupling, Steimann et al.'s ACD for types): every report reads one field, so it cannot separate the two kinds; `max-read` and `min-fields` already bound it.
- Jaccard, Dice, Ochiai and Kulczynski between `D(f)` and `T`'s members: on binary sets Dice and Tanimoto rank as Jaccard does and cosine equals Ochiai, and with `|R(f,p)| = 1` they all reduce to a function of `|D(f)|` and `|F(T)|`. Studies that compare such coefficients for placing classes in packages (Terra et al. 2013) and for recommending Extract Method (Silva et al. 2014) found that the choice matters; this rule does not need one.
- The share of calls that build `T` only to pass it: none of the 22 had such a call, so it is reported as context, not used as a condition.

### featureenvy

For each `FuncDecl` with a body, it collects the fields the body reads (`TypesInfo.Selections` of kind `FieldVal`, leaving out the selector an assignment, an increment or a self-append changes, and the body of a function literal of the comparator shape), by the type that declares them as narrowparam finds it, and `D(f)` as narrowparam does, both limited to the module. The receiver's type is the function's own. ATFD is the number of distinct fields read of the other types, FDP the number of those types, LAA the share of the receiver's fields among all the fields read, and `T` the other type with the most fields read (ties to the first name). The function is reported when ATFD reaches `min-foreign-fields`, FDP is at most `max-providers`, LAA is below `max-own-share`, and `T` declares at least `min-target-share` of `D(f)`. The first three are Lanza and Marinescu's detection strategy with their thresholds (FEW and ONE THIRD); PMD's `LawOfDemeter` and reek's `FeatureEnvy` count references instead, which a loop over a slice inflates.

The rest are exclusions found by reading the reports on one application (the same as narrowparam's). With the strategy, `T` in the function's package (Go declares methods only there), the share of `D(f)` and the comparator shape, it reported 155 functions; of those, 39 were gateway methods copying an input struct into a protobuf request and 8 were stores copying an entity into a row, all converting at a boundary. Counting the reads of `T`'s fields that sit inside composite literals of another package's types, and skipping the function when that is half or more, removed those and left 92. Constructors (`New`, `NewX`, `newX`, which take their parameters as a struct by Introduce Parameter Object) and functions whose signature `internal/fixedsig` finds fixed left 72. Comparators of two `T` are skipped by their shape. Of the 72, the functions read include methods iterating a slice of an element type and rebuilding the same value from its fields in several methods, which extracting a method onto the element type removes; on one such type, three of its five reports went away after four methods were extracted, and the package's tests passed unchanged. Reading the 72 one by one put 19 as worth fixing (the five on that type being one fix), 25 as intended conversions and 26 as mistakes of the analyzer, 2 undecided. Three of the mistakes were fixed in the count: an assigned field was counted as read, so a function filling a struct looked like it envied the struct; a comparator literal inside a function, as handed to `slices.SortFunc`, added its reads to the function; and a function with type parameters, which cannot become a method, was reported. That left 73: 10 went away, and 11 appeared, 6 of them converting one type of the package into another, where the writes to the other type or a comparator of it had counted that type as read too. Fields only passed on as arguments, as from a struct of dependencies or of request parameters, were the largest shape left. Skipping the function when half or more of the reads of `T`'s fields are an argument as it is left 65, and none of the 19 went away. The calls counted are to the module's own functions and methods: counting the standard library too took away two of the 19, which hand each field to `strings.TrimSpace` and `slices.Contains` and compute with them. Functions that both pass the fields of a request on and compare them, as a validation does, still count, and so does a fixed signature `internal/fixedsig` does not see, such as `UnmarshalJSON`. Skipping conversions into another type of the same package as well, by the same half-or-more rule, left 39 on main, but 8 of the 19 went away with them: the repeated conversions this analyzer is for, such as the five on one type above, look the same in one function as a conversion written once. That is the `conversions` setting. Off, it now compares the package's functions with each other: the composite literals of the other type that read two fields or more of `T` are counted over the package, and the function is reported when there are two or more. That left 47 on main (from 65), and 7 of the 8 came back; the one still skipped signs a token from claims in its only conversion. It also kept one the 39 had dropped, a line converted into a line item both where it is added and where a set is split, and no function was reported that reporting every conversion does not. That is now the default: a conversion is reported once it is written twice, and `conversions: true` reports one written once too. Types declared inside a function are not counted, since a map key built twice in one function is not a conversion.

## Alternatives considered

- narrowparam with only the share of the struct used. Rejected: it reported helpers about the struct as often as functions to narrow (8 and 14 of 22).

- Packages at the module root instead of `internal/` and `pkg/`. Rejected: `pkg/` stays a list of what callers may use, and the analyzers can change inside `internal/`.
- One golangci-lint plugin for all analyzers. Rejected: issues would be named after the plugin, so `//nolint:wholeguard` would not match.
- Putting the plugin in a nested module to keep the root module on `golang.org/x/tools` only. Rejected: two tag series (`v0.1.0`, `plugin/v0.1.0`) and a `go.mod` bump in the plugin module per release, for one dependency that itself depends only on `golang.org/x/tools`.
- Letting golangci-lint alone handle `//nolint` and generated files. Rejected for the command: it has no such filter. Kept for the plugin's `//nolint`, as described above.
- Reporting `unitresult` functions passed as values. Rejected: the receiving parameter fixes the signature, and wrapping it in a literal only moves the `struct{}`.
- narrowparam suggesting an interface for the parameter, as `interfacer` did. Rejected: a struct read for one field is narrowed to the field, not to an interface.
- narrowparam checking structs of any module. Rejected: reading one field of a library's struct, such as `url.URL`, is normal, and the caller cannot change that type.
- featureenvy excluding functions by the layer their package is in, such as `store` or `handler`. Rejected: it depends on one code base's names; the package of `T` and the literals of another package's types find the same functions.
- featureenvy reporting types of other packages of the module by default. Rejected: the fix needs a method in that package, and most such functions convert between layers on purpose.
- A `lockonly` analyzer that guesses lock functions by name. Not included: it depends on one code base's naming of transactions and lock methods, which a general analyzer can only guess.

## Risks and open questions

- `unitresult` sees one package. Interfaces in packages that import it, and exported functions passed as values from other packages, are not found; the user excludes the function or adds `var _ I = T{}` where both are visible.
- `namedshadow` reports 198 places in the standard library with default settings. In a sample of every 20th report, all were `x, err := f()` or `if err := f(); err != nil` in an inner block that returns that `err` explicitly: correct until a deferred function reads `err`. Whether the default should require a `defer` in the function is open; the measurements to decide it are the reports kept by `scripts/measure.sh`.
- `wholeguard`'s rule for terminating bodies relies on "the final return calls a function". A final `return x.field` that is the main path is still reported.
- narrowparam's `max-affinity` 0.25 is fitted to 22 functions of one application. Other code may need another value.
- narrowparam decides that a package belongs to the module by its path prefix, so a nested module whose path extends this one's counts as the same module.
- narrowparam reports functions used as values only in `_test.go` files. Whether a name pattern such as `...Of` should exclude them is open.
- featureenvy's exclusions are fitted to one application's reports. A function converting `T` into another type of the same package is still reported; whether that is worth a report when the conversion is written once is open.
- featureenvy does not count accessor methods as field reads, as Lanza and Marinescu's ATFD does. Go code reads fields directly; getters generated for protobuf messages are in other packages and out of scope by default.
- golangci-lint's module plugin API (`plugin-module-register` v0.1.x) is pre-1.0.

## Verification

- `analysistest` through `pkg/`, one testdata package per behavior: reported shapes, not-reported shapes, boundaries (statement limit, `else`, function literals, generics, interface methods and embedding, type switches, generated files, cgo files, `//line` directives, `_test.go` files, stacked `//nolint`), and each setting. narrowparam's structs of the module across packages are tested on a module under `testdata/mod`, because analysistest gives `pass.Module` only in module mode.
- `analysistest.RunWithSuggestedFixes` with `.golden` files for `wholeguard`, plus a check that the fixed source equals its `gofmt` output and that at least one fix was suggested: analysistest formats before comparing, and skips the golden file of a source without fixes.
- A test that the plugin registers each analyzer under its own name and rejects unknown settings.
- CI builds golangci-lint with this checkout as a module plugin and runs it on this repository, and checks that testdata and golden files are gofmt-formatted.
- `scripts/measure.sh` on the standard library and `k8s.io/client-go`; the counts are in the README.

## References

- M. Lanza, R. Marinescu, Object-Oriented Metrics in Practice, Springer, 2006: Feature Envy, ATFD, LAA, FDP. The detection strategy and LAA were read in course notes, not in the book; PMD's `GodClassRule` confirms ATFD only.
- N. Tsantalis, A. Chatzigeorgiou, Identification of Move Method Refactoring Opportunities, IEEE TSE 35(3), 2009: Jaccard distance between a method's and a class's entity sets.
- R. Terra et al., Measuring the Structural Similarity between Source Code Entities, SEKE 2013: 18 similarity coefficients compared on 111 systems of the Qualitas Corpus.
- Silva, Terra, Valente, Recommending Automated Extract Method Refactorings, ICPC 2014, pp. 146-156.
- V. Sales et al., Recommending Move Method Refactorings Using Dependency Sets, WCRE 2013 (read through the master's thesis of V. Madureira Sales): dependency sets without java.lang and java.util.
- F. Steimann, P. Mayer, A. Meißner, Decoupling Classes with Inferred Interfaces, SAC 2006: ACD.
- L. Briand, J. Daly, J. Wüst, A Unified Framework for Coupling Measurement in Object-Oriented Systems, ISERN-96-14: Myers's coupling levels and Eder et al.'s interaction coupling.
