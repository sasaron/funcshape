package a

import (
	"context"
	"errors"
)

type Line struct{ ID int }

type Store struct{ items []int }

func read(ctx context.Context, lines []Line) ([]Line, error) { return lines, nil }

// The example from the README.
func missing(ctx context.Context, lines []Line) ([]Line, error) {
	var out []Line
	if len(lines) > 0 { // want `the whole function body is wrapped in an if statement`
		rows, err := read(ctx, lines)
		if err != nil {
			return nil, err
		}
		for _, l := range rows {
			out = append(out, l)
		}
	}
	return out, nil
}

// Exactly one statement over the default limit of 3.
func fourStmts(s *Store) int {
	var n int
	if s != nil { // want `the whole function body is wrapped in an if statement`
		n++
		n++
		n++
		n++
	}
	return n
}

func threeStmts(s *Store) int {
	var n int
	if s != nil {
		n++
		n++
		n++
	}
	return n
}

func varsBefore(name string) (int, error) {
	var n int
	var err error
	if name != "" { // want `the whole function body is wrapped in an if statement`
		n = len(name)
		if n > 10 {
			err = errors.New("long")
		}
		n++
	}
	return n, err
}

func stmtBeforeIf(name string) int {
	n := 0
	if name != "" {
		n = len(name)
		n++
		n++
		n++
	}
	return n
}

func stmtAfterIf(xs []int) int {
	var n int
	if len(xs) != 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	n++
	return n
}

func withElse(xs []int) int {
	var n int
	if len(xs) != 0 {
		n = xs[0]
		n++
		n++
		n++
	} else {
		n = -1
	}
	return n
}

func otherCondition(n int) int {
	var m int
	if n > 5 {
		m = n
		m++
		m++
		m++
	}
	return m
}

func joined(s *Store) int {
	var n int
	if s != nil && len(s.items) > 0 { // want `the whole function body is wrapped in an if statement`
		n = s.items[0]
		n++
		n++
		n++
	}
	return n
}

// The body ends with a return, so the last return moves into the guard.
func terminating(xs []int) int {
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n := xs[0]
		n++
		n++
		return n
	}
	return 0
}

// The final return calls something: the if handles one case and the
// final return the other.
func twoCases(xs []int) int {
	if len(xs) > 0 {
		n := xs[0]
		n++
		n++
		return n
	}
	return compute()
}

func compute() int { return 0 }

func (s *Store) method() int {
	var n int
	if s.items != nil { // want `the whole function body is wrapped in an if statement`
		n = len(s.items)
		n++
		n++
		n++
	}
	return n
}

func literal() func([]int) int {
	return func(xs []int) int {
		var n int
		if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
			n = xs[0]
			n++
			n++
			n++
		}
		return n
	}
}

func generic[T any](xs []T) []T {
	var out []T
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		out = append(out, xs[0])
		out = append(out, xs[0])
		out = append(out, xs[0])
		out = append(out, xs[0])
	}
	return out
}

func noReturn(xs []int) {
	if len(xs) > 0 {
		xs[0]++
		xs[0]++
		xs[0]++
		xs[0]++
	}
}

func suppressed(xs []int) int {
	var n int
	//nolint:wholeguard // kept on purpose
	if len(xs) > 0 {
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

func suppressedInline(xs []int) int {
	var n int
	if len(xs) > 0 { //nolint:wholeguard
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}

func otherNolint(xs []int) int {
	var n int
	if len(xs) > 0 { //nolint:errcheck // want `the whole function body is wrapped in an if statement`
		n = xs[0]
		n++
		n++
		n++
	}
	return n
}
