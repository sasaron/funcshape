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

The fix negates the condition, copies the final `return` into the new `if`, and moves the body out one level. A comparison of floating-point or complex values, or of a type parameter that allows them, is negated as `!(x > 0)`, because `x <= 0` differs for NaN. A line comment after the `{` moves to the top of the body, which it describes; a `//nolint` comment stays on the `if` line. When the body ends with `return` or a call to the built-in `panic`, the final `return` is dropped.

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
- a method that a type argument needs for its constraint, as `F[int]` needs `Do` in `run[int](F[int]{})` with `func run[T any, X Doer[T]](x X)`
- a function the package uses as a value, such as `InTx(ctx, save)`: where it is passed fixes its signature
- a named empty struct type such as `type Done struct{}`
- functions listed in `exclude`

An interface the package cannot reach, such as one in a package that imports this one, is not found, and neither is the use of an exported function as a value in another package: exclude the function, or add `var _ I = T{}` in a package that sees both.

## featureenvy

Reports a function or method that reads the fields of one other type of its package more than it reads its receiver's, Feature Envy in [Refactoring](https://refactoring.com/catalog/) and in [refactoring.guru](https://refactoring.guru/smells/feature-envy). The report is at the function's name and names the type the function envies.

The detection strategy is Lanza and Marinescu's, from Object-Oriented Metrics in Practice (2006), counted over the analyzed module's types. With these numbers for a function `f`:

- `ATFD(f)`: the fields `f` reads of types other than its receiver's
- `FDP(f)`: the number of those types
- `LAA(f)`: the receiver's fields among all the fields `f` reads; 0 for a function without a receiver
- `T`: the type, other than the receiver's, whose fields `f` reads most
- `D(f)`: the members `f` touches, the fields and methods of the module's types and the module's functions, each by the type that declares it; the standard library and other modules are left out
- `D_T(f)`: the members in `D(f)` that `T` declares

`f` is reported when

```text
ATFD(f) ≥ min-foreign-fields   and   FDP(f) ≤ max-providers   and   LAA(f) < max-own-share   and   |D_T(f)| / |D(f)| ≥ min-target-share
```

The defaults are 5, 3, 1/3 and 0.5. The first three are Lanza and Marinescu's. The last keeps out a function that wires many things together and happens to read one struct's fields on the way, such as a constructor of a service reading its configuration.

```go
// reported: Skipped reads 5 fields of Track and 1 of Playlist; move it, or the part that reads them, to a method of Track
func (p Playlist) Skipped() []Played {
	var out []Played
	for _, t := range p.Tracks {
		if t.State == StateSkipped {
			out = append(out, Played{ID: t.ID, Title: t.Title, Artist: t.Artist, Plays: t.Plays})
		}
	}
	return out
}

// instead: the part that reads Track is Track's
func (t Track) played() Played {
	return Played{ID: t.ID, Title: t.Title, Artist: t.Artist, Plays: t.Plays}
}

func (p Playlist) Skipped() []Played {
	var out []Played
	for _, t := range p.Tracks {
		if t.State == StateSkipped {
			out = append(out, t.played())
		}
	}
	return out
}
```

The fix is Move Method when the whole function is about `T`, and Extract Method when only a part is, as above. A field is counted once however often it is read, and belongs to the type that declares it, so a field promoted from an embedded struct is that struct's. Fields set in a composite literal are written, not read, and do not count; nor do fields assigned to (`x.f = v`, `x.f[i] = v`), incremented (`x.n++`, `x.n += 1`) or appended to themselves (`x.items = append(x.items, v)`). Reads inside a function literal count for the enclosing function, as the predicate of `slices.ContainsFunc` is part of what it does, except in a literal of the comparator shape below. Not reported:

- a type declared in another package, unless `other-packages` is set: Go declares methods only in the type's package, and a function in another package that reads a type's fields is usually a layer converting it, such as a store writing an entity to a row
- a function whose reads of `T`'s fields go mostly, half or more, into composite literals of another package's types: it converts `T` at a boundary, such as into a protobuf message, and `T` should not know that type
- a function whose reads of `T`'s fields mostly, half or more, hand the field as it is to a function or method of the module, as in `check.Field("user_id", in.UserID)`: it wires `T`'s parts into other calls, as a struct of dependencies or of request parameters is used. A field handed to the standard library, as in `strings.TrimSpace(r.Kind)`, is computed with and still counts
- a type declared in a generated file, where no method can be added
- a constructor, named `New`, `NewX` or `newX`: taking its parameters as a struct is Introduce Parameter Object, not envy
- a comparator, a function of two `T` that returns an `int` or a `bool`, as `slices.SortFunc` and `slices.EqualFunc` take: it belongs beside the sort
- a function with type parameters of its own: Go methods take none, so it cannot move to `T`
- a function whose signature is fixed from outside, found as in unitresult: a method that implements an interface or that a type argument needs for its constraint, or a function the package uses as a value
- a function literal

A function that converts `T` into another type of the same package, with half or more of its reads of `T`'s fields going into that type's composite literals, is reported only when the package builds that type from `T`'s fields in two places or more, as in the example: extracting the conversion removes the duplication. Each composite literal that reads two fields of `T` or more counts, in the same function or in others. A conversion written once is skipped, since it is usually best kept where it is. A type declared inside a function, such as a map key, is not counted as a conversion. With `conversions: true`, a conversion written once is reported too.

## branchtail

Reports an `if`/`else` chain that ends in `else`, or a `switch` or type switch with a `default`, whose every branch ends in the same statement or statements. Repeated in each branch, the statement hides what the branches do differently, and a change to one copy can miss the others. The report is at the `if` or `switch`.

```go
// reported: every branch of the if ends in the same statement; move it after the if
if l.tail == nil {
	l.head = it
	l.tail = it
} else {
	l.tail.next = it
	l.tail = it
}

// instead
if l.tail == nil {
	l.head = it
} else {
	l.tail.next = it
}
l.tail = it
```

Two statements are the same when they are written the same and every name in them refers to the same declaration. Only assignments with `=` or an operator, `++` and `--`, calls, channel receives and sends, `defer` and `go` count.

Not reported:

- a `return`, `break`, `continue`, `goto` or call to the built-in `panic`: Go code returns from the branch that is done
- an `if`, `for`, `switch` or `select` at the end of the branches, such as `if err != nil { return err }`: an error is checked beside the call that returned it
- a statement that uses a variable declared in the branch, or in the `if` or `switch` itself: it is out of scope after it
- a statement with a function literal, which is not compared
- a chain without a final `else`, or a `switch` without `default`: the statement does not run in every case
- a `switch` that a `break` leaves: the `break` skips the statement
- branches that are the same as a whole (revive's `identical-branches` and gocritic's `dupBranchBody` cover those)

There is no fix: comments around the statement may describe one branch or all of them.
