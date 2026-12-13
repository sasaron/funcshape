// Package filter decides which files an analyzer looks at and which
// diagnostics //nolint comments suppress.
package filter

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Options are the settings every analyzer in this module shares.
type Options struct {
	// Tests includes _test.go files.
	Tests bool
	// Nolint makes the analyzer drop diagnostics covered by a //nolint
	// comment. golangci-lint applies //nolint itself, so the plugin turns
	// this off to keep nolintlint's unused-directive check accurate.
	Nolint bool
}

// File is a file the analyzer should inspect.
type File struct {
	*ast.File
	ranges []lineRange
}

// Files returns the files of the package to inspect: generated files are
// always skipped, _test.go files unless opts.Tests is set.
func Files(pass *analysis.Pass, name string, opts Options) []*File {
	var files []*File
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			continue
		}
		filename := pass.Fset.File(f.Pos()).Name()
		if !opts.Tests && strings.HasSuffix(filename, "_test.go") {
			continue
		}
		file := &File{File: f}
		if opts.Nolint {
			file.ranges = suppressedRanges(pass.Fset, f, name)
		}
		files = append(files, file)
	}
	return files
}

// Report reports d unless a //nolint comment in f covers its line.
func (f *File) Report(pass *analysis.Pass, d analysis.Diagnostic) {
	line := pass.Fset.Position(d.Pos).Line
	for _, r := range f.ranges {
		if r.from <= line && line <= r.to {
			return
		}
	}
	pass.Report(d)
}

type lineRange struct {
	from, to int
	col      int
}

var nolintPattern = regexp.MustCompile(`^nolint( |:|$)`)

// suppressedRanges follows the rules golangci-lint uses: a matching comment covers its
// own lines, and a node that starts on the next line in the same column is
// covered to its end.
func suppressedRanges(fset *token.FileSet, f *ast.File, name string) []lineRange {
	var inline []lineRange
	for _, g := range f.Comments {
		for _, c := range g.List {
			if !matches(c.Text, name) {
				continue
			}
			start := fset.Position(g.Pos())
			inline = append(inline, lineRange{from: start.Line, to: fset.Position(g.End()).Line, col: start.Column})
		}
	}
	if len(inline) == 0 {
		return nil
	}
	ranges := inline
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		start := fset.Position(n.Pos())
		for _, r := range inline {
			if r.to == start.Line-1 && r.col == start.Column {
				end := fset.Position(n.End()).Line
				ranges = append(ranges, lineRange{from: r.from, to: max(r.to, end)})
			}
		}
		return true
	})
	return ranges
}

func matches(text, name string) bool {
	text = strings.TrimLeft(text, "/ ")
	if !nolintPattern.MatchString(text) {
		return false
	}
	if !strings.HasPrefix(text, "nolint:") || strings.HasPrefix(text, "nolint:all") {
		return true
	}
	text, _, _ = strings.Cut(text, "//")
	for item := range strings.SplitSeq(strings.TrimPrefix(text, "nolint:"), ",") {
		switch strings.ToLower(strings.TrimSpace(item)) {
		case "all", name:
			return true
		}
	}
	return false
}
