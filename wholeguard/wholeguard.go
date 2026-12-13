// Package wholeguard reports functions whose whole body is wrapped in one
// if statement followed by a return, and suggests returning early instead.
//
//	func f(xs []int) (int, error) {
//		var n int
//		if len(xs) > 0 { // reported
//			...
//		}
//		return n, nil
//	}
package wholeguard

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
)

const name = "wholeguard"

// Settings configure the analyzer.
type Settings struct {
	// ShortStmts is the largest if body, in statements counted through
	// nested blocks, that is not reported.
	ShortStmts int `json:"short-stmts"`
	// AllConditions reports any if condition, not only comparisons of
	// len(x), nil and "".
	AllConditions bool `json:"all-conditions"`
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:wholeguard comments.
	Nolint bool `json:"nolint"`
}

// DefaultSettings returns the settings the command line starts from.
func DefaultSettings() Settings {
	return Settings{ShortStmts: 3, Nolint: true}
}

// Analyzer uses DefaultSettings, changed through its flags.
var Analyzer = newWithFlags()

func newWithFlags() *analysis.Analyzer {
	s := DefaultSettings()
	a := newAnalyzer(&s)
	a.Flags.IntVar(&s.ShortStmts, "short-stmts", s.ShortStmts, "largest if body, in statements, that is not reported")
	a.Flags.BoolVar(&s.AllConditions, "all-conditions", s.AllConditions, `report any condition, not only comparisons of len(x), nil and ""`)
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:wholeguard comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports functions whose whole body is wrapped in an if statement, and suggests returning early",
		URL:   "https://github.com/sasaron/funcshape#wholeguard",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run:   func(pass *analysis.Pass) (any, error) { run(pass, s); return nil, nil },
	}
}

func run(pass *analysis.Pass, s *Settings) {
	for _, f := range filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint}) {
		ast.Inspect(f.File, func(n ast.Node) bool {
			var ftype *ast.FuncType
			var body *ast.BlockStmt
			switch n := n.(type) {
			case *ast.FuncDecl:
				ftype, body = n.Type, n.Body
			case *ast.FuncLit:
				ftype, body = n.Type, n.Body
			default:
				return true
			}
			if body != nil {
				check(pass, s, f, ftype, body)
			}
			return true
		})
	}
}

func check(pass *analysis.Pass, s *Settings, f *filter.File, ftype *ast.FuncType, body *ast.BlockStmt) {
	ifStmt, ret := wrappedBody(body.List)
	if ifStmt == nil {
		return
	}
	if !s.AllConditions && !defaultCondition(pass, ifStmt.Cond) {
		return
	}
	if countStmts(ifStmt.Body) <= s.ShortStmts {
		return
	}
	// When the if body returns on its own and the final return calls
	// something, the final return is the function's other case, not the
	// exit for "nothing to do".
	if terminates(ifStmt.Body) && hasCall(ret) {
		return
	}
	d := analysis.Diagnostic{
		Pos:     ifStmt.Pos(),
		End:     ifStmt.Body.Lbrace,
		Message: "the whole function body is wrapped in an if statement; invert the condition and return early",
	}
	if fix, ok := suggestFix(pass, ftype, ifStmt, ret); ok {
		d.SuggestedFixes = []analysis.SuggestedFix{fix}
	}
	f.Report(pass, d)
}

// wrappedBody matches a body made of var declarations, one if statement
// without else, and one return statement.
func wrappedBody(stmts []ast.Stmt) (*ast.IfStmt, *ast.ReturnStmt) {
	if len(stmts) < 2 {
		return nil, nil
	}
	for _, st := range stmts[:len(stmts)-2] {
		decl, ok := st.(*ast.DeclStmt)
		if !ok {
			return nil, nil
		}
		if gen, ok := decl.Decl.(*ast.GenDecl); !ok || gen.Tok != token.VAR {
			return nil, nil
		}
	}
	ifStmt, ok := stmts[len(stmts)-2].(*ast.IfStmt)
	if !ok || ifStmt.Else != nil {
		return nil, nil
	}
	ret, ok := stmts[len(stmts)-1].(*ast.ReturnStmt)
	if !ok {
		return nil, nil
	}
	return ifStmt, ret
}

// defaultCondition matches comparisons of len(x) with 0 or 1, of a value with
// nil, and of a string with "", alone or joined by && and ||.
func defaultCondition(pass *analysis.Pass, e ast.Expr) bool {
	e = ast.Unparen(e)
	b, ok := e.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch b.Op {
	case token.LAND, token.LOR:
		return defaultCondition(pass, b.X) && defaultCondition(pass, b.Y)
	case token.EQL, token.NEQ:
		if isNil(pass, b.X) || isNil(pass, b.Y) || isEmptyString(b.X) || isEmptyString(b.Y) {
			return true
		}
		return lenComparison(pass, b)
	case token.LSS, token.GTR, token.LEQ, token.GEQ:
		return lenComparison(pass, b)
	default:
		return false
	}
}

func lenComparison(pass *analysis.Pass, b *ast.BinaryExpr) bool {
	return isLen(pass, b.X) && isSmallInt(b.Y) || isSmallInt(b.X) && isLen(pass, b.Y)
}

func isLen(pass *analysis.Pass, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && b.Name() == "len"
}

func isSmallInt(e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	return ok && lit.Kind == token.INT && (lit.Value == "0" || lit.Value == "1")
}

func isNil(pass *analysis.Pass, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = pass.TypesInfo.Uses[id].(*types.Nil)
	return ok
}

func isEmptyString(e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	return ok && lit.Kind == token.STRING && (lit.Value == `""` || lit.Value == "``")
}

// countStmts counts the statements in b through nested blocks, but not
// inside function literals.
func countStmts(b *ast.BlockStmt) int {
	n := 0
	ast.Inspect(b, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return true
		case ast.Stmt:
			n++
		}
		return true
	})
	return n
}

// suggestFix rewrites
//
//	if cond {
//		body
//	}
//	return r
//
// into
//
//	if !cond {
//		return r
//	}
//	body
//	return r
//
// and drops the last return when body ends with a return or a panic. It
// gives up when moving body out of its block would change what a name
// refers to, or when the text cannot be moved line by line.
func suggestFix(pass *analysis.Pass, ftype *ast.FuncType, ifStmt *ast.IfStmt, ret *ast.ReturnStmt) (analysis.SuggestedFix, bool) {
	if ifStmt.Init != nil || nameClash(pass, ftype, ifStmt, ret) || hasMultilineRawString(ifStmt.Body) {
		return analysis.SuggestedFix{}, false
	}
	tf := pass.Fset.File(ifStmt.Pos())
	src, err := pass.ReadFile(tf.Name())
	if err != nil {
		return analysis.SuggestedFix{}, false
	}
	text := func(from, to token.Pos) string { return string(src[tf.Offset(from):tf.Offset(to)]) }

	lineStart := tf.LineStart(tf.Line(ifStmt.Pos()))
	indent := text(lineStart, ifStmt.Pos())
	if strings.TrimLeft(indent, " \t") != "" {
		return analysis.SuggestedFix{}, false
	}
	inner := text(ifStmt.Body.Lbrace+1, ifStmt.Body.Rbrace)
	first, rest, ok := strings.Cut(inner, "\n")
	if !ok || strings.TrimSpace(first) != "" {
		return analysis.SuggestedFix{}, false
	}
	lines := strings.Split(rest, "\n")
	if strings.TrimSpace(lines[len(lines)-1]) != "" {
		return analysis.SuggestedFix{}, false
	}
	lines = lines[:len(lines)-1]
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, "\t")
	}

	cond, _ := negate(text, ifStmt.Cond)
	retText := text(ret.Pos(), ret.End())

	var b strings.Builder
	fmt.Fprintf(&b, "if %s {\n%s\t%s\n%s}\n", cond, indent, retText, indent)
	b.WriteString(strings.Join(lines, "\n"))

	if hasCommentBetween(pass, ifStmt.End(), ret.Pos()) {
		return analysis.SuggestedFix{}, false
	}
	var end token.Pos
	if terminates(ifStmt.Body) {
		end = ret.End()
	} else {
		b.WriteString("\n" + indent)
		end = ret.Pos()
	}
	return analysis.SuggestedFix{
		Message: "Invert the condition and return early",
		TextEdits: []analysis.TextEdit{{
			Pos:     ifStmt.Pos(),
			End:     end,
			NewText: []byte(b.String()),
		}},
	}, true
}

// nameClash reports whether a name declared directly in the if body is
// also declared in the function's scope, or appears in the final return.
// Moving the body out of its block would then turn a new variable into an
// assignment, or make the return see the body's variable.
func nameClash(pass *analysis.Pass, ftype *ast.FuncType, ifStmt *ast.IfStmt, ret *ast.ReturnStmt) bool {
	bodyScope := pass.TypesInfo.Scopes[ifStmt.Body]
	funcScope := pass.TypesInfo.Scopes[ftype]
	if bodyScope == nil || funcScope == nil {
		return true
	}
	for _, n := range bodyScope.Names() {
		if funcScope.Lookup(n) != nil {
			return true
		}
	}
	clash := false
	ast.Inspect(ret, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && bodyScope.Lookup(id.Name) != nil {
			clash = true
		}
		return !clash
	})
	return clash
}

func hasMultilineRawString(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && strings.HasPrefix(lit.Value, "`") && strings.Contains(lit.Value, "\n") {
			found = true
		}
		return !found
	})
	return found
}

func hasCommentBetween(pass *analysis.Pass, from, to token.Pos) bool {
	file := enclosingFile(pass, from)
	if file == nil {
		return true
	}
	for _, g := range file.Comments {
		if from <= g.Pos() && g.End() <= to {
			return true
		}
	}
	return false
}

func enclosingFile(pass *analysis.Pass, pos token.Pos) *ast.File {
	for _, f := range pass.Files {
		if f.FileStart <= pos && pos <= f.FileEnd {
			return f
		}
	}
	return nil
}

func hasCall(ret *ast.ReturnStmt) bool {
	found := false
	ast.Inspect(ret, func(n ast.Node) bool {
		if _, ok := n.(*ast.CallExpr); ok {
			found = true
		}
		return !found
	})
	return found
}

// terminates reports whether the block ends with a return or a call to panic.
func terminates(b *ast.BlockStmt) bool {
	if len(b.List) == 0 {
		return false
	}
	switch last := b.List[len(b.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		id, ok := call.Fun.(*ast.Ident)
		return ok && id.Name == "panic"
	}
	return false
}

var inverse = map[token.Token]token.Token{
	token.EQL: token.NEQ,
	token.NEQ: token.EQL,
	token.LSS: token.GEQ,
	token.GEQ: token.LSS,
	token.GTR: token.LEQ,
	token.LEQ: token.GTR,
}

// precUnary is above every binary operator's precedence.
const precUnary = token.UnaryPrec

// negate returns the text of !e, pushing the negation through comparisons,
// && and || so that the result reads like the condition it replaces.
func negate(text func(from, to token.Pos) string, e ast.Expr) (string, int) {
	src := func(e ast.Expr) string { return text(e.Pos(), e.End()) }
	switch e := e.(type) {
	case *ast.ParenExpr:
		return negate(text, e.X)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			inner := ast.Unparen(e.X)
			if b, ok := inner.(*ast.BinaryExpr); ok {
				return src(inner), b.Op.Precedence()
			}
			return src(inner), precUnary
		}
	case *ast.BinaryExpr:
		if op, ok := inverse[e.Op]; ok {
			return src(e.X) + " " + op.String() + " " + src(e.Y), op.Precedence()
		}
		if e.Op == token.LAND || e.Op == token.LOR {
			x, px := negate(text, e.X)
			y, py := negate(text, e.Y)
			op := token.LOR
			if e.Op == token.LOR {
				op = token.LAND
			}
			p := op.Precedence()
			return wrap(x, px, p) + " " + op.String() + " " + wrap(y, py, p+1), p
		}
		return "!(" + src(e) + ")", precUnary
	case *ast.Ident, *ast.CallExpr, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr:
		return "!" + src(e), precUnary
	}
	return "!(" + src(e) + ")", precUnary
}

// wrap parenthesizes s when its precedence is below limit.
func wrap(s string, prec, limit int) string {
	if prec < limit {
		return "(" + s + ")"
	}
	return s
}
