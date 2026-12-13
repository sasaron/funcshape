# Analyzers

Each analyzer checks one rule. The settings are in [configuration.md](configuration.md).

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

The fix negates the condition, copies the final `return` into the new `if`, and moves the body out one level. When the body ends with `return`, the final `return` is dropped. The report has no fix when the `if` has an init statement, when a name the body declares is also declared in the function or used by the final `return`, when the body contains a raw string spanning lines, or when a block comment follows the `{` or a comment sits between the `if` and the final `return`. A line comment after the `{` stays on the new `if` line.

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

An interface the package cannot see, such as one in a package that imports this one, is not found: exclude the method or add `var _ I = T{}` in a package that sees both.
