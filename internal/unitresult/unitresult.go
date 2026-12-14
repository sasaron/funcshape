// Package unitresult implements the unitresult analyzer.
package unitresult

import (
	"flag"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
	"github.com/sasaron/funcshape/internal/fixedsig"
)

const name = "unitresult"

// Settings configure the analyzer.
type Settings struct {
	// Exclude lists functions not to report, as F, T.M, path.F or path.T.M.
	Exclude []string `json:"exclude"`
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:unitresult comments.
	Nolint bool `json:"nolint"`
}

// DefaultSettings returns the settings the command line starts from.
func DefaultSettings() Settings {
	return Settings{Nolint: true}
}

// Analyzer uses DefaultSettings, changed through its flags.
var Analyzer = newWithFlags()

func newWithFlags() *analysis.Analyzer {
	s := DefaultSettings()
	a := newAnalyzer(&s)
	a.Flags.Func("exclude", "comma-separated functions not to report (F, T.M, path.F or path.T.M)", func(v string) error {
		for e := range strings.SplitSeq(v, ",") {
			if e = strings.TrimSpace(e); e != "" {
				s.Exclude = append(s.Exclude, e)
			}
		}
		return nil
	})
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:unitresult comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports named functions that return (struct{}, error)",
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#unitresult",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run:   func(pass *analysis.Pass) (any, error) { run(pass, s); return nil, nil },
	}
}

func run(pass *analysis.Pass, s *Settings) {
	files := filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint})
	var fixed *fixedsig.Set
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok || !unitError(fn.Signature()) || excluded(fn, s.Exclude) {
				continue
			}
			// Collected on first use: most packages have no candidate.
			if fixed == nil {
				fixed = fixedsig.New(pass)
			}
			if fixed.Fixed(fn) {
				continue
			}
			f.Report(pass, analysis.Diagnostic{
				Pos:     fd.Name.Pos(),
				End:     fd.Type.Results.End(),
				Message: fn.Name() + " returns (struct{}, error); return error and add struct{}{} where a caller needs the pair",
			})
		}
	}
}

func unitError(sig *types.Signature) bool {
	r := sig.Results()
	if r.Len() != 2 {
		return false
	}
	st, ok := types.Unalias(r.At(0).Type()).(*types.Struct)
	if !ok || st.NumFields() != 0 {
		return false
	}
	return types.Identical(r.At(1).Type(), types.Universe.Lookup("error").Type())
}

func excluded(fn *types.Func, exclude []string) bool {
	short := fn.Name()
	if recv := fn.Signature().Recv(); recv != nil {
		t := recv.Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if n, ok := types.Unalias(t).(*types.Named); ok {
			short = n.Obj().Name() + "." + short
		}
	}
	full := short
	if fn.Pkg() != nil {
		full = fn.Pkg().Path() + "." + short
	}
	for _, e := range exclude {
		if e == short || e == full {
			return true
		}
	}
	return false
}
