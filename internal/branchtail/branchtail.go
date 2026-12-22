// Package branchtail implements the branchtail analyzer.
package branchtail

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
)

const name = "branchtail"

// Settings configure the analyzer.
type Settings struct {
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:branchtail comments.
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
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:branchtail comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports if and switch statements whose every branch ends in the same statement",
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#branchtail",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run:   func(pass *analysis.Pass) (any, error) { run(pass, s); return nil, nil },
	}
}

func run(pass *analysis.Pass, s *Settings) {
	for _, f := range filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint}) {
		elseIfs := map[ast.Stmt]bool{}
		labels := map[ast.Stmt]string{}
		ast.Inspect(f.File, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.LabeledStmt:
				labels[n.Stmt] = n.Label.Name
			case *ast.IfStmt:
				if n.Else != nil {
					elseIfs[n.Else] = true
				}
				if !elseIfs[n] {
					check(pass, f, n, n.Body.Lbrace, "if", ifBranches(n))
				}
			case *ast.SwitchStmt:
				if !breaks(n.Body, labels[n]) {
					check(pass, f, n, n.Body.Lbrace, "switch", clauses(n.Body))
				}
			case *ast.TypeSwitchStmt:
				if !breaks(n.Body, labels[n]) {
					check(pass, f, n, n.Body.Lbrace, "switch", clauses(n.Body))
				}
			}
			return true
		})
	}
}

func check(pass *analysis.Pass, f *filter.File, stmt ast.Stmt, lbrace token.Pos, keyword string, branches [][]ast.Stmt) {
	n := commonTail(pass.TypesInfo, stmt, branches)
	// Branches that are the same as a whole need no branch, which other linters report.
	if n == 0 || !slices.ContainsFunc(branches, func(b []ast.Stmt) bool { return len(b) > n }) {
		return
	}
	what, it := "statement", "it"
	if n > 1 {
		what, it = fmt.Sprintf("%d statements", n), "them"
	}
	f.Report(pass, analysis.Diagnostic{
		Pos:     stmt.Pos(),
		End:     lbrace,
		Message: fmt.Sprintf("every branch of the %s ends in the same %s; move %s after the %s", keyword, what, it, keyword),
	})
}

// ifBranches returns the bodies of an if/else chain, or nil when no else makes one of them run.
func ifBranches(n *ast.IfStmt) [][]ast.Stmt {
	var branches [][]ast.Stmt
	for {
		branches = append(branches, n.Body.List)
		switch e := n.Else.(type) {
		case *ast.IfStmt:
			n = e
		case *ast.BlockStmt:
			return append(branches, e.List)
		default:
			return nil
		}
	}
}

// clauses returns the bodies of a switch's clauses, or nil when no default makes one of them run.
func clauses(body *ast.BlockStmt) [][]ast.Stmt {
	var branches [][]ast.Stmt
	hasDefault := false
	for _, st := range body.List {
		if c, ok := st.(*ast.CaseClause); ok {
			hasDefault = hasDefault || c.List == nil
			branches = append(branches, c.Body)
		}
	}
	if !hasDefault {
		return nil
	}
	return branches
}

// breaks reports whether a break leaves the switch of the body, and so skips the end of its clause.
func breaks(body *ast.BlockStmt, label string) bool {
	found := false
	var visit func(n ast.Node, nested bool)
	visit = func(root ast.Node, nested bool) {
		ast.Inspect(root, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
				if n != root {
					visit(n, true)
					return false
				}
			case *ast.BranchStmt:
				if n.Tok == token.BREAK && (n.Label == nil && !nested || n.Label != nil && n.Label.Name == label) {
					found = true
				}
			}
			return !found
		})
	}
	visit(body, false)
	return found
}

// commonTail counts the statements that end every branch alike and mean the same after stmt.
func commonTail(info *types.Info, stmt ast.Stmt, branches [][]ast.Stmt) int {
	if len(branches) < 2 {
		return 0
	}
	first := branches[0]
	for n := range len(first) {
		want, ok := movable(info, stmt, first[len(first)-1-n])
		if !ok {
			return n
		}
		for _, b := range branches[1:] {
			if len(b) <= n {
				return n
			}
			if got, ok := movable(info, stmt, b[len(b)-1-n]); !ok || !slices.Equal(got, want) {
				return n
			}
		}
	}
	return len(first)
}

// movable returns the shape of a statement that can run after stmt. A return or a check of an error belongs in the
// branch it ends, so only statements without a body that go on to the next one count.
func movable(info *types.Info, stmt, tail ast.Stmt) ([]any, bool) {
	switch tail := tail.(type) {
	case *ast.AssignStmt:
		if tail.Tok == token.DEFINE {
			return nil, false
		}
	case *ast.ExprStmt:
		if panics(info, tail.X) {
			return nil, false
		}
	case *ast.IncDecStmt, *ast.SendStmt, *ast.DeferStmt, *ast.GoStmt:
	default:
		return nil, false
	}
	return shape(info, stmt, tail)
}

func panics(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := info.Uses[id].(*types.Builtin)
	return ok && b.Name() == "panic"
}

// shape lists the nodes of tail with what each names, so equal shapes do the same. It fails when tail uses
// something declared in stmt, which is out of scope after it, or holds a function literal.
func shape(info *types.Info, stmt, tail ast.Stmt) ([]any, bool) {
	var nodes []any
	ok := true
	ast.Inspect(tail, func(n ast.Node) bool {
		// The end of a node counts too: f(g(x), y) and f(g(x, y)) hold the same nodes.
		nodes = append(nodes, reflect.TypeOf(n))
		switch n := n.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.Ident:
			obj := info.ObjectOf(n)
			if obj != nil && stmt.Pos() <= obj.Pos() && obj.Pos() < stmt.End() {
				ok = false
			}
			nodes = append(nodes, n.Name, obj)
		case *ast.BasicLit:
			nodes = append(nodes, n.Value)
		case *ast.AssignStmt:
			nodes = append(nodes, n.Tok)
		case *ast.IncDecStmt:
			nodes = append(nodes, n.Tok)
		case *ast.BinaryExpr:
			nodes = append(nodes, n.Op)
		case *ast.UnaryExpr:
			nodes = append(nodes, n.Op)
		case *ast.CallExpr:
			nodes = append(nodes, n.Ellipsis.IsValid())
		case *ast.SliceExpr:
			nodes = append(nodes, n.Low != nil, n.High != nil)
		case *ast.ChanType:
			nodes = append(nodes, n.Dir)
		}
		return ok
	})
	return nodes, ok
}
