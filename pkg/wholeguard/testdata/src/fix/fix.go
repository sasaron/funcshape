package fix

import (
	"context"
	"errors"
)

type Line struct{ ID int }

type Store struct{ items []int }

func read(ctx context.Context, lines []Line) ([]Line, error) { return lines, nil }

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

func terminating(xs []int) int {
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		n := xs[0]
		n++
		n++
		return n
	}
	return 0
}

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

func comments(xs []int) int {
	var n int
	if len(xs) > 0 { // want `the whole function body is wrapped in an if statement`
		// first
		n = xs[0]
		n++ // second
		n++
		n++
	}
	return n
}
