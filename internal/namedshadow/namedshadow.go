// Package namedshadow implements the namedshadow analyzer.
package namedshadow

import (
	"flag"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
)

const name = "namedshadow"

// Settings configure the analyzer.
type Settings struct {
	// AllResults checks every named result, not only err.
	AllResults bool `json:"all-results"`
	// Unused also reports a shadowing variable that is neither returned nor assigned to a named result.
	Unused bool `json:"unused"`
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:namedshadow comments.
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
	a.Flags.BoolVar(&s.AllResults, "all-results", s.AllResults, "check every named result, not only err")
	a.Flags.BoolVar(&s.Unused, "unused", s.Unused, "also report shadowing variables that never reach the results")
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:namedshadow comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports := declarations that shadow a named result of the enclosing function",
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#namedshadow",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run:   func(pass *analysis.Pass) (any, error) { run(pass, s); return nil, nil },
	}
}

func run(pass *analysis.Pass, s *Settings) {
	for _, f := range filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint}) {
		ast.Inspect(f.File, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					check(pass, s, f, n.Type, n.Body)
				}
			case *ast.FuncLit:
				check(pass, s, f, n.Type, n.Body)
			}
			return true
		})
	}
}

func check(pass *analysis.Pass, s *Settings, f *filter.File, ftype *ast.FuncType, body *ast.BlockStmt) {
	results := namedResults(pass, ftype, s.AllResults)
	if len(results) == 0 {
		return
	}
	allNamed := namedResults(pass, ftype, true)
	byName := make(map[string]*types.Var, len(results))
	for _, r := range results {
		byName[r.Name()] = r
	}
	// A literal's results are its own, so inspect does not enter it.
	inspect(body, func(n ast.Node) {
		for _, d := range declarations(pass, n) {
			outer, ok := byName[d.id.Name]
			if !ok {
				continue
			}
			if !s.Unused && !slices.ContainsFunc(d.vars, func(v *types.Var) bool { return reachesResults(pass, body, v, allNamed) }) {
				continue
			}
			f.Report(pass, analysis.Diagnostic{
				Pos:     d.id.Pos(),
				End:     d.id.End(),
				Message: d.id.Name + " shadows the named result declared on line " + strconv.Itoa(pass.Fset.Position(outer.Pos()).Line) + "; assign to it with = instead",
			})
		}
	})
}

type declaration struct {
	id   *ast.Ident
	vars []*types.Var
}

// A type switch declares one variable per clause, found in Implicits rather than Defs.
func declarations(pass *analysis.Pass, n ast.Node) []declaration {
	if ts, ok := n.(*ast.TypeSwitchStmt); ok {
		as, ok := ts.Assign.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 {
			return nil
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok {
			return nil
		}
		d := declaration{id: id}
		for _, c := range ts.Body.List {
			if v, ok := pass.TypesInfo.Implicits[c].(*types.Var); ok {
				d.vars = append(d.vars, v)
			}
		}
		return []declaration{d}
	}
	var ds []declaration
	for _, id := range defined(n) {
		if v, ok := pass.TypesInfo.Defs[id].(*types.Var); ok {
			ds = append(ds, declaration{id: id, vars: []*types.Var{v}})
		}
	}
	return ds
}

func namedResults(pass *analysis.Pass, ftype *ast.FuncType, all bool) []*types.Var {
	if ftype.Results == nil {
		return nil
	}
	var vars []*types.Var
	for _, field := range ftype.Results.List {
		for _, id := range field.Names {
			if id.Name == "_" || !all && id.Name != "err" {
				continue
			}
			if v, ok := pass.TypesInfo.Defs[id].(*types.Var); ok {
				vars = append(vars, v)
			}
		}
	}
	return vars
}

func defined(n ast.Node) []*ast.Ident {
	var ids []*ast.Ident
	add := func(exprs ...ast.Expr) {
		for _, e := range exprs {
			if id, ok := e.(*ast.Ident); ok {
				ids = append(ids, id)
			}
		}
	}
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE {
			add(n.Lhs...)
		}
	case *ast.RangeStmt:
		if n.Tok == token.DEFINE {
			add(n.Key, n.Value)
		}
	}
	return ids
}

func reachesResults(pass *analysis.Pass, body *ast.BlockStmt, v *types.Var, results []*types.Var) bool {
	uses := func(exprs []ast.Expr) bool {
		found := false
		for _, e := range exprs {
			ast.Inspect(e, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == v {
					found = true
				}
				return !found
			})
		}
		return found
	}
	isResult := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		if !ok {
			return false
		}
		for _, r := range results {
			if pass.TypesInfo.Uses[id] == r {
				return true
			}
		}
		return false
	}
	found := false
	inspect(body, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.ReturnStmt:
			found = found || uses(n.Results)
		case *ast.AssignStmt:
			if n.Tok != token.ASSIGN {
				return
			}
			for _, lhs := range n.Lhs {
				if isResult(lhs) && uses(n.Rhs) {
					found = true
				}
			}
		}
	})
	return found
}

func inspect(body *ast.BlockStmt, visit func(ast.Node)) {
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if n != nil {
			visit(n)
		}
		return true
	})
}
