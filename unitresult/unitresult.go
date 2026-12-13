// Package unitresult reports named functions that return (struct{}, error).
//
// The pair usually comes from a generic helper whose callback returns a
// value of a type parameter, such as InTx[T any](ctx, func(Tx) (T, error)).
// When the body of such a callback is moved into a named function, the
// struct{} result moves with it although nothing reads it.
//
//	func save(tx Tx) (struct{}, error) { // reported
//		return struct{}{}, tx.Exec(...)
//	}
package unitresult

import (
	"flag"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
)

const name = "unitresult"

// Settings configure the analyzer.
type Settings struct {
	// Exclude lists functions not to report. An entry is a function name
	// (F), a method (T.M), or either qualified by the package path
	// (example.com/p.F, example.com/p.T.M).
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
		URL:   "https://github.com/sasaron/funcshape#unitresult",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run:   func(pass *analysis.Pass) (any, error) { run(pass, s); return nil, nil },
	}
}

func run(pass *analysis.Pass, s *Settings) {
	files := filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint})
	var ifaces []*types.Interface
	var values map[types.Object]bool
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
			if values == nil {
				ifaces = interfaces(pass)
				values = funcValues(pass)
			}
			if values[fn] || implementsInterface(fn, ifaces) {
				continue
			}
			f.Report(pass, analysis.Diagnostic{
				Pos:     fd.Type.Results.Pos(),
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

// interfaces returns the interface types the package can see: those named
// in its scope or in the scopes of the packages it imports, and those
// written in its code.
func interfaces(pass *analysis.Pass) []*types.Interface {
	var out []*types.Interface
	seen := map[types.Type]bool{}
	add := func(t types.Type) {
		if seen[t] {
			return
		}
		seen[t] = true
		if it, ok := t.Underlying().(*types.Interface); ok && it.NumMethods() > 0 {
			out = append(out, it)
		}
	}
	fromScope := func(scope *types.Scope) {
		for _, n := range scope.Names() {
			tn, ok := scope.Lookup(n).(*types.TypeName)
			if !ok || tn.IsAlias() {
				continue
			}
			if named, ok := tn.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
				continue // only its instantiations, found below, can be implemented
			}
			add(tn.Type())
		}
	}
	fromScope(pass.Pkg.Scope())
	for _, imp := range pass.Pkg.Imports() {
		fromScope(imp.Scope())
	}
	for _, tv := range pass.TypesInfo.Types {
		if tv.Type != nil {
			add(tv.Type)
		}
	}
	return out
}

func implementsInterface(fn *types.Func, ifaces []*types.Interface) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	for _, it := range ifaces {
		if _, ok := hasMethod(it, fn.Name()); !ok {
			continue
		}
		if types.Implements(t, it) || types.Implements(types.NewPointer(t), it) {
			return true
		}
	}
	return false
}

func hasMethod(it *types.Interface, name string) (*types.Func, bool) {
	for m := range it.Methods() {
		if m.Name() == name {
			return m, true
		}
	}
	return nil, false
}

// funcValues returns the functions the package uses as values rather than
// calling them, for example passed as a callback: their signature is fixed
// by where they are passed.
func funcValues(pass *analysis.Pass) map[types.Object]bool {
	called := map[*ast.Ident]bool{}
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id := calleeIdent(call.Fun); id != nil {
					called[id] = true
				}
			}
			return true
		})
	}
	values := map[types.Object]bool{}
	for id, obj := range pass.TypesInfo.Uses {
		if fn, ok := obj.(*types.Func); ok && !called[id] {
			values[fn.Origin()] = true
		}
	}
	return values
}

func calleeIdent(fun ast.Expr) *ast.Ident {
	for {
		switch e := ast.Unparen(fun).(type) {
		case *ast.Ident:
			return e
		case *ast.SelectorExpr:
			return e.Sel
		case *ast.IndexExpr:
			fun = e.X
		case *ast.IndexListExpr:
			fun = e.X
		default:
			return nil
		}
	}
}
