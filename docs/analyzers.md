# Analyzers

Each analyzer checks one rule. The settings are in [configuration.md](configuration.md).

## wholeguard

Reports a function, method or function literal whose body is

- zero or more `var` declarations,
- one `if` statement without `else`,
- one `return` statement,

when the `if` body holds more than `short-stmts` statements and its condition compares `len(x)` with 0 or 1, a value with `nil`, or a string with `""`, alone or joined by `&&` and `||`. Statements are counted in every block and `case` clause of the body, but not inside function literals.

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
- an `if` body of `short-stmts` statements or fewer
- a condition `x != nil` where `x` implements `error`: `if err != nil { ... }` opens an error branch, not a guard around the work. `if err == nil { ... }` is reported
- an `if` body that ends with its own `return` or a call to the built-in `panic` while the final `return` calls a function: the `if` handles one case and the final `return` the other, as in `if src != nil { ...; return b, nil }; return os.ReadFile(name)`
- a function without a final `return`, where the `if` is the last statement (revive's `early-return` with `allowJump` covers that)

The fix negates the condition, copies the final `return` into the new `if`, and moves the body out one level. A comparison of floating-point or complex values is negated as `!(x > 0)`, because `x <= 0` differs for NaN. A line comment after the `{` moves to the top of the body, which it describes; a `//nolint` comment stays on the `if` line. When the body ends with `return` or a call to the built-in `panic`, the final `return` is dropped.

The report has no fix when:

- the `if` has an init statement
- a name the body declares is also declared in the function, or used by the final `return`
- the body or the final `return` contains a raw string spanning lines
- a comment sits inside the condition, a block comment follows the `{`, or a comment sits between the `if` and the final `return`
- the final `return` would be dropped and a comment follows it on its line
- the file is one cmd/cgo translated: the analyzer sees the translated source, not the one to fix

## namedshadow

Reports `x := ...`, `for x := range ...` and `switch x := v.(type)` that declare a variable with the name of a named result of the enclosing function, in an inner scope. Only `err` is checked by default.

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
- a shadowing variable that never reaches the results directly: it is not in a `return` and not assigned to a named result. A shadow that reaches them through another variable (`wrapped := fmt.Errorf("save: %w", err); return wrapped`) or a field is not followed

## unitresult

Reports a named function or method whose results are `(struct{}, error)`, at the function's name. The pair usually comes from a generic helper such as `InTx[T any](ctx, func(Tx) (T, error)) (T, error)`: when a callback's body is moved into a named function, its `struct{}` result moves with it although nothing reads it.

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

- a method that implements an interface with that method, for its receiver or for a type of the package that embeds the receiver. The interfaces are those named in the package and in the packages it imports directly, those written in its code, and the parameter and result types of the functions it calls, which reaches interfaces of indirect imports and of inferred type arguments
- a function the package uses as a value, such as `InTx(ctx, save)`: where it is passed fixes its signature
- a named empty struct type such as `type Done struct{}`
- functions listed in `exclude`

An interface the package cannot reach, such as one in a package that imports this one, is not found, and neither is the use of an exported function as a value in another package: exclude the function, or add `var _ I = T{}` in a package that sees both.

## narrowparam

Reports a parameter of an unexported function or method whose type is a struct of the analyzed module, passed by value, with at least `min-fields` fields, when the function reads at most `max-read` of them, fewer than all, uses the parameter no other way, and is about other things than the struct. The report is at the parameter.

With these sets for a function `f` and a parameter `p` of struct type `T`:

- `F(T)`: the fields of `T`
- `R(f,p)`: the fields `f` reads through `p`
- `D(f)`: the members `f` touches, as `Type.member` for the fields and methods of the module's types and `pkg.Func` for the module's functions; the standard library and other modules are left out
- `D_T(f)`: the members in `D(f)` that belong to `T`

`p` is reported when

```text
1 ≤ |R(f,p)| ≤ max-read   and   |R(f,p)| < |F(T)| ≥ min-fields   and   |D_T(f)| / |D(f)| < max-affinity
```

The last ratio is the share of the function's attention that goes to `T`, the LAA of Lanza and Marinescu's Feature Envy applied to a function. A function whose members are mostly `T`'s, such as `isOpen(o Order) bool { return o.Status == "open" }`, answers a question about `T` and is better off taking it. When a call in the package builds `T` as a composite literal only to pass it, the report says so.

```go
// reported: markSent reads only Invoice.ID of the 6 fields of Invoice
func (s Sender) markSent(ctx context.Context, tx Tx, inv Invoice) error {
	now := s.Clock.Now()
	if err := tx.MarkSent(ctx, inv.ID, now); err != nil {
		return err
	}
	return s.Log.Record(ctx, "sent", now)
}

// instead
func (s Sender) markSent(ctx context.Context, tx Tx, invoiceID string) error {
	now := s.Clock.Now()
	if err := tx.MarkSent(ctx, invoiceID, now); err != nil {
		return err
	}
	return s.Log.Record(ctx, "sent", now)
}
```

A field read through an embedded field counts as reading the embedded field. In `D(f)`, a member belongs to the type that declares it: a field promoted from an embedded struct is that struct's, and a promoted `sync.Mutex.Lock` is the standard library's and not counted. Not reported:

- a pointer to a struct: narrowing it moves the read to the caller, so a closure, a loop, a branch or a nil pointer would behave differently
- a parameter the function reads no field of (unparam and revive's `unused-parameter` cover that), or reads every field of
- a parameter the function passes, assigns or returns whole, takes the address of, calls a method on, or writes a field of (by assignment, `++`, `--` or as a `range` variable), a field of which it calls a pointer method on or slices as an array, or a field it passes to `unsafe.Offsetof`
- a read field that is unexported: the type hides its state, and the caller cannot pass the field instead
- a struct of another module, such as `url.URL`: reading one field of a library's large struct is normal
- an exported function or method, unless `exported` is set: an exported parameter type is the API's choice, such as a domain rule that takes the entity it decides about
- a function whose signature is fixed from outside, found as in unitresult: a method that implements an interface, or a function the package uses as a value
- a function literal, whose signature is the callee's
- a read field whose type the function's package cannot name: an unexported type of another package, or a type in an `internal` package it cannot import
- a function with the same name in a file the build excludes, such as `f_linux.go` next to `f_darwin.go`: that version may use the parameter whole
- a function whose members are at least `max-affinity` (default 0.25) the struct's: it answers a question about the struct

A helper that answers a question about the struct can still be reported when it touches many other members, and a function that passes the struct down for one ID can be left out when it touches few. `//nolint:narrowparam` keeps a report that should stay.
