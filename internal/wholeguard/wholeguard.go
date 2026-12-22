// Package wholeguard implements the wholeguard analyzer.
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
	// ShortStmts is the largest if body, in statements through nested blocks, not reported.
	ShortStmts int `json:"short-stmts"`
	// AllConditions reports any condition, not only comparisons of len(x), nil and "".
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
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#wholeguard",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run: func(pass *analysis.Pass) (any, error) {
			if s.ShortStmts < 0 {
				return nil, fmt.Errorf("short-stmts is %d; it must be 0 or more", s.ShortStmts)
			}
			run(pass, s)
			return nil, nil
		},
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
	// A final return that calls something is the function's other case, not its "nothing to do" exit.
	if terminates(pass, ifStmt.Body) && hasCall(ret) {
		return
	}
	d := analysis.Diagnostic{
		Pos:     ifStmt.Pos(),
		End:     ifStmt.Body.Lbrace,
		Message: "the whole function body is wrapped in an if statement; invert the condition and return early",
	}
	// The source of a cgo file is the translated one, so a fix would rewrite the wrong text.
	if fix, ok := suggestFix(pass, f, ftype, ifStmt, ret); ok && !f.Cgo {
		d.SuggestedFixes = []analysis.SuggestedFix{fix}
	}
	f.Report(pass, d)
}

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
		if isNil(pass, b.X) || isNil(pass, b.Y) {
			// err != nil opens an error branch, not a guard around the work; err == nil guards the work.
			return b.Op == token.EQL || !isError(pass, b.X) && !isError(pass, b.Y)
		}
		if isEmptyString(b.X) || isEmptyString(b.Y) {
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

var errorType, _ = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func isError(pass *analysis.Pass, e ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(e)
	if t == nil {
		return false
	}
	if _, ok := t.(*types.Basic); ok {
		return false
	}
	return types.Implements(t, errorType)
}

func isEmptyString(e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.BasicLit)
	return ok && lit.Kind == token.STRING && (lit.Value == `""` || lit.Value == "``")
}

// Counting only top-level statements would let one long for loop pass as one statement.
func countStmts(b *ast.BlockStmt) int {
	n := 0
	ast.Inspect(b, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			n += len(node.List)
		case *ast.CaseClause:
			n += len(node.Body)
		case *ast.CommClause:
			n += len(node.Body)
		}
		return true
	})
	return n
}

func suggestFix(pass *analysis.Pass, f *filter.File, ftype *ast.FuncType, ifStmt *ast.IfStmt, ret *ast.ReturnStmt) (analysis.SuggestedFix, bool) {
	terminal := terminates(pass, ifStmt.Body)
	if !movable(pass, f, ftype, ifStmt, ret, terminal) {
		return analysis.SuggestedFix{}, false
	}
	tf := pass.Fset.File(ifStmt.Pos())
	src, err := pass.ReadFile(tf.Name())
	if err != nil {
		return analysis.SuggestedFix{}, false
	}
	text := func(from, to token.Pos) string { return string(src[tf.Offset(from):tf.Offset(to)]) }

	// A //line directive moves Position; the source text needs the physical line.
	indent := text(tf.LineStart(tf.PositionFor(ifStmt.Pos(), false).Line), ifStmt.Pos())
	if strings.TrimLeft(indent, " \t") != "" {
		return analysis.SuggestedFix{}, false
	}
	lines, ifLineComment, ok := bodyLines(text(ifStmt.Body.Lbrace+1, ifStmt.Body.Rbrace), indent)
	if !ok {
		return analysis.SuggestedFix{}, false
	}
	cond, _ := negate(pass, text, ifStmt.Cond)
	retText := strings.ReplaceAll(text(ret.Pos(), ret.End()), "\n", "\n\t")

	var b strings.Builder
	fmt.Fprintf(&b, "if %s {%s\n%s\t%s\n%s}\n", cond, ifLineComment, indent, retText, indent)
	b.WriteString(strings.Join(lines, "\n"))

	end := ret.End()
	if !terminal {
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

func movable(pass *analysis.Pass, f *filter.File, ftype *ast.FuncType, ifStmt *ast.IfStmt, ret *ast.ReturnStmt, terminal bool) bool {
	switch {
	case ifStmt.Init != nil, nameClash(pass, ftype, ifStmt, ret):
		return false
	case hasMultilineRawString(ifStmt.Body), hasMultilineRawString(ret):
		return false
	case hasComment(f, ifStmt.Pos(), ifStmt.Body.Lbrace), hasComment(f, ifStmt.End(), ret.Pos()):
		return false
	case terminal && commentAfterOnLine(pass, f, ret):
		return false
	}
	return true
}

// bodyLines returns the lines between the braces one level out, and a nolint comment to keep after the new brace.
func bodyLines(inner, indent string) (lines []string, ifLineComment string, ok bool) {
	first, rest, ok := strings.Cut(inner, "\n")
	braceComment := strings.TrimSpace(first)
	if !ok || braceComment != "" && !strings.HasPrefix(braceComment, "//") {
		return nil, "", false
	}
	lines = strings.Split(rest, "\n")
	if strings.TrimSpace(lines[len(lines)-1]) != "" {
		return nil, "", false
	}
	lines = lines[:len(lines)-1]
	for i, l := range lines {
		lines[i] = strings.TrimPrefix(l, "\t")
	}
	switch {
	case braceComment == "":
	case isNolint(braceComment):
		ifLineComment = " " + braceComment
	default:
		// The comment describes the body under the old condition, so it moves with the body.
		lines = append([]string{indent + braceComment}, lines...)
	}
	return lines, ifLineComment, true
}

func isNolint(comment string) bool {
	text := strings.TrimLeft(comment, "/ ")
	return text == "nolint" || strings.HasPrefix(text, "nolint:") || strings.HasPrefix(text, "nolint ")
}

// Moved out of its block, the body would turn := into an assignment or capture the return's names.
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

func hasComment(f *filter.File, from, to token.Pos) bool {
	for _, g := range f.Comments {
		if from <= g.Pos() && g.End() <= to {
			return true
		}
	}
	return false
}

func commentAfterOnLine(pass *analysis.Pass, f *filter.File, ret *ast.ReturnStmt) bool {
	line := pass.Fset.PositionFor(ret.End(), false).Line
	for _, g := range f.Comments {
		if g.Pos() >= ret.End() && pass.Fset.PositionFor(g.Pos(), false).Line == line {
			return true
		}
	}
	return false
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

func terminates(pass *analysis.Pass, b *ast.BlockStmt) bool {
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
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok {
			return false
		}
		_, builtin := pass.TypesInfo.Uses[id].(*types.Builtin)
		return builtin && id.Name == "panic"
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

const precUnary = token.UnaryPrec

func negate(pass *analysis.Pass, text func(from, to token.Pos) string, e ast.Expr) (string, int) {
	src := func(e ast.Expr) string { return text(e.Pos(), e.End()) }
	switch e := e.(type) {
	case *ast.ParenExpr:
		return negate(pass, text, e.X)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			inner := ast.Unparen(e.X)
			if b, ok := inner.(*ast.BinaryExpr); ok {
				return src(inner), b.Op.Precedence()
			}
			return src(inner), precUnary
		}
	case *ast.BinaryExpr:
		// With NaN, !(x > y) and x <= y differ.
		if op, ok := inverse[e.Op]; ok && !isFloat(pass, e.X) && !isFloat(pass, e.Y) {
			return src(e.X) + " " + op.String() + " " + src(e.Y), op.Precedence()
		}
		if e.Op == token.LAND || e.Op == token.LOR {
			x, px := negate(pass, text, e.X)
			y, py := negate(pass, text, e.Y)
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

func isFloat(pass *analysis.Pass, e ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(e)
	if t == nil {
		return true
	}
	return mayBeFloat(t)
}

// mayBeFloat also looks through the constraint of a type parameter.
func mayBeFloat(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Info()&(types.IsFloat|types.IsComplex) != 0
	case *types.Interface:
		for e := range t.EmbeddedTypes() {
			if mayBeFloat(e) {
				return true
			}
		}
	case *types.Union:
		for term := range t.Terms() {
			if mayBeFloat(term.Type()) {
				return true
			}
		}
	}
	return false
}

func wrap(s string, prec, limit int) string {
	if prec < limit {
		return "(" + s + ")"
	}
	return s
}
