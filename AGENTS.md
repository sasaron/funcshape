# funcshape

Go analyzers for function shapes that existing linters do not report: `wholeguard`, `namedshadow`, `unitresult`, `narrowparam` and `featureenvy`. They run from the `funcshape` command and from golangci-lint as module plugins.

## Rules

- Code lives under `internal/`; `pkg/` is what callers import. The module root has no package.
- One analyzer checks one rule. A rule that depends on one code base's names or types does not belong here.
- `internal/filter` imports only the standard library and `golang.org/x/tools`.
- `internal/fixedsig` imports only the standard library and `golang.org/x/tools`.
- `internal/<analyzer>` (`wholeguard`, `namedshadow`, `unitresult`, `narrowparam`, `featureenvy`) imports only `internal/filter`, `internal/fixedsig`, the standard library and `golang.org/x/tools`. Never another analyzer.
- `internal/plugin` imports only `internal/<analyzer>`, the standard library, `golang.org/x/tools` and `github.com/golangci/plugin-module-register`. Nothing else imports `plugin-module-register`.
- `pkg/<analyzer>` imports only `internal/<analyzer>` of the same name and `golang.org/x/tools/go/analysis`. `pkg/plugin` imports only `internal/plugin`.
- `cmd/funcshape` imports only `pkg/` packages and `golang.org/x/tools`.
- Nothing under `internal/` imports `pkg/`.
- depguard checks the import rules above from `.golangci.yaml`. Change both together.
- `pkg/` holds only type aliases, variables and functions that call `internal/` in one statement: no logic.
- Each analyzer has `Settings` with JSON tags in kebab case, `DefaultSettings`, `New(Settings)` and `Analyzer`, whose flags have the same names as the JSON tags. No package-level variable holds settings.
- The plugin registers one golangci-lint plugin per analyzer under the analyzer's name, because golangci-lint matches `//nolint:<name>` against the plugin name. It turns the analyzers' own nolint handling off.
- What users write is fixed by tests: analyzer names, setting names, the nolint rules and the text of each fix. Changing one is a breaking change.
- Each analyzer's tests run through `pkg/` with `analysistest`, one testdata package per behavior. A fix is checked against a `.golden` file and must already be gofmt-formatted; a test that expects a fix fails when none is suggested.
- Tests follow https://github.com/mavka-ai/unit-tests-skills: one behavior per test, names `TestUnit_Condition_Outcome`, literal expected values, public API first.
- The counts in docs/support-scope.md come from `scripts/measure.sh`. Run it again when a rule changes.
- Code, comments and messages are in English. Comments only say why, in one line, when the code can't.

## Commands

```sh
go vet ./...
go test ./...
go test -race -short ./...
golangci-lint run
sh scripts/measure.sh
```
