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

## featureenvy

Reports a function or method that reads the fields of one other type of its package more than it reads its receiver's, Feature Envy in [Refactoring](https://refactoring.com/catalog/) and in [refactoring.guru](https://refactoring.guru/smells/feature-envy). The report is at the function's name and names the type the function envies.

The detection strategy is Lanza and Marinescu's, from Object-Oriented Metrics in Practice (2006), counted over the analyzed module's types. With these numbers for a function `f`:

- `ATFD(f)`: the fields `f` reads of types other than its receiver's
- `FDP(f)`: the number of those types
- `LAA(f)`: the receiver's fields among all the fields `f` reads; 0 for a function without a receiver
- `T`: the type, other than the receiver's, whose fields `f` reads most
- `D(f)` and `D_T(f)`: the members `f` touches and those that belong to `T`, as in narrowparam

`f` is reported when

```text
ATFD(f) ≥ min-foreign-fields   and   FDP(f) ≤ max-providers   and   LAA(f) < max-own-share   and   |D_T(f)| / |D(f)| ≥ min-target-share
```

The defaults are 5, 3, 1/3 and 0.5. The first three are Lanza and Marinescu's. The last keeps out a function that wires many things together and happens to read one struct's fields on the way, such as a constructor of a service reading its configuration.

```go
// reported: Unplaced reads 5 fields of Action and 1 of List; move it, or the part that reads them, to a method of Action
func (l List) Unplaced() []Moved {
	var out []Moved
	for _, a := range l.Actions {
		if a.Kind == ActionPick {
			out = append(out, Moved{SKUID: a.SKUID, SKUCode: a.SKUCode, LotID: a.LotID, Quantity: a.Quantity})
		}
	}
	return out
}

// instead: the part that reads Action is Action's
func (a Action) moved() Moved {
	return Moved{SKUID: a.SKUID, SKUCode: a.SKUCode, LotID: a.LotID, Quantity: a.Quantity}
}

func (l List) Unplaced() []Moved {
	var out []Moved
	for _, a := range l.Actions {
		if a.Kind == ActionPick {
			out = append(out, a.moved())
		}
	}
	return out
}
```

The fix is Move Method when the whole function is about `T`, and Extract Method when only a part is, as above. A field is counted once however often it is read, and belongs to the type that declares it, so a field promoted from an embedded struct is that struct's. Fields set in a composite literal are written, not read, and do not count; nor do fields assigned to (`x.f = v`, `x.f[i] = v`), incremented (`x.n++`, `x.n += 1`) or appended to themselves (`x.items = append(x.items, v)`). Reads inside a function literal count for the enclosing function, as the predicate of `slices.ContainsFunc` is part of what it does, except in a literal of the comparator shape below. Not reported:

- a type declared in another package, unless `other-packages` is set: Go declares methods only in the type's package, and a function in another package that reads a type's fields is usually a layer converting it, such as a store writing an entity to a row
- a function whose reads of `T`'s fields go mostly, half or more, into composite literals of another package's types: it converts `T` at a boundary, such as into a protobuf message, and `T` should not know that type
- a function whose reads of `T`'s fields mostly, half or more, hand the field as it is to a function or method of the module, as in `check.Field("sku_id", in.SKUID)`: it wires `T`'s parts into other calls, as a struct of dependencies or of request parameters is used. A field handed to the standard library, as in `strings.TrimSpace(r.Kind)`, is computed with and still counts
- a type declared in a generated file, where no method can be added
- a constructor, named `New`, `NewX` or `newX`: taking its parameters as a struct is Introduce Parameter Object, not envy
- a comparator, a function of two `T` that returns an `int` or a `bool`, as `slices.SortFunc` and `slices.EqualFunc` take: it belongs beside the sort
- a function with type parameters of its own: Go methods take none, so it cannot move to `T`
- a function whose signature is fixed from outside, found as in unitresult: a method that implements an interface, or a function the package uses as a value
- a function literal

A function that converts `T` into another type of the same package is reported. When the conversion is written once, the report is usually best kept with `//nolint:featureenvy`; when it is written in several places, as in the example, extracting it removes the duplication. With `conversions: false`, a function whose reads of `T`'s fields go half or more into literals of another type of the package is reported only when the package builds that type from `T`'s fields in two places or more, counting each composite literal that reads two fields of `T` or more, in the same function or in others; a conversion written once is skipped. A type declared inside a function, such as a map key, is not counted as a conversion.
