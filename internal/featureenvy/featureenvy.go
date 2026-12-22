// Package featureenvy implements the featureenvy analyzer.
package featureenvy

import (
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/sasaron/funcshape/internal/filter"
	"github.com/sasaron/funcshape/internal/fixedsig"
)

const name = "featureenvy"

// Settings configure the analyzer. The first three are the detection strategy of Lanza and Marinescu,
// Object-Oriented Metrics in Practice (2006): ATFD, FDP and LAA, counted over the module's types.
type Settings struct {
	// MinForeignFields is the fewest fields of other types a reported function reads (ATFD).
	MinForeignFields int `json:"min-foreign-fields"`
	// MaxProviders is the most types whose fields a reported function reads, its receiver aside (FDP).
	MaxProviders int `json:"max-providers"`
	// MaxOwnShare is the share of the fields read that belong to the receiver from which on a function is not
	// reported (LAA). A function without a receiver has none.
	MaxOwnShare float64 `json:"max-own-share"`
	// MinTargetShare is the share of the members a function touches that must belong to the type it envies,
	// so that a function spread over many types, such as one that wires them together, is not reported.
	MinTargetShare float64 `json:"min-target-share"`
	// Conversions reports a function that converts T into another type of its package, building that
	// type's composite literal from T's fields, even when the package does so only once. Off, the default, such a
	// function is reported only when the package builds that type from T's fields in two places or more: a
	// conversion written once is usually best kept where it is, while one written again is the duplication a
	// method of T removes.
	Conversions bool `json:"conversions"`
	// OtherPackages also reports types declared in other packages of the module.
	OtherPackages bool `json:"other-packages"`
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:featureenvy comments.
	Nolint bool `json:"nolint"`
}

// DefaultSettings returns the settings the command line starts from.
func DefaultSettings() Settings {
	return Settings{MinForeignFields: 5, MaxProviders: 3, MaxOwnShare: 1.0 / 3, MinTargetShare: 0.5, Nolint: true}
}

// Analyzer uses DefaultSettings, changed through its flags.
var Analyzer = newWithFlags()

func newWithFlags() *analysis.Analyzer {
	s := DefaultSettings()
	a := newAnalyzer(&s)
	a.Flags.IntVar(&s.MinForeignFields, "min-foreign-fields", s.MinForeignFields, "fewest fields of other types a reported function reads")
	a.Flags.IntVar(&s.MaxProviders, "max-providers", s.MaxProviders, "most types whose fields a reported function reads, its receiver aside")
	a.Flags.Float64Var(&s.MaxOwnShare, "max-own-share", s.MaxOwnShare, "share of the fields read belonging to the receiver from which on a function is not reported")
	a.Flags.Float64Var(&s.MinTargetShare, "min-target-share", s.MinTargetShare, "share of the touched members that must belong to the envied type")
	a.Flags.BoolVar(&s.Conversions, "conversions", s.Conversions, "report functions converting the envied type into another type of its package even when the package does so once")
	a.Flags.BoolVar(&s.OtherPackages, "other-packages", s.OtherPackages, "also report types declared in other packages of the module")
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:featureenvy comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports functions that read the fields of one other type more than their own",
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#featureenvy",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run: func(pass *analysis.Pass) (any, error) {
			if s.MinForeignFields < 1 || s.MaxProviders < 1 {
				return nil, fmt.Errorf("min-foreign-fields is %d and max-providers is %d; both must be 1 or more", s.MinForeignFields, s.MaxProviders)
			}
			for _, v := range []struct {
				name  string
				value float64
			}{{"max-own-share", s.MaxOwnShare}, {"min-target-share", s.MinTargetShare}} {
				if !(v.value > 0) || math.IsInf(v.value, 1) {
					return nil, fmt.Errorf("%s is %g; it must be a number above 0", v.name, v.value)
				}
			}
			run(pass, s)
			return nil, nil
		},
	}
}

func run(pass *analysis.Pass, s *Settings) {
	c := checker{pass: pass, s: s, generated: generatedFiles(pass)}
	for _, f := range filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint}) {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if d, ok := c.check(fd); ok {
				f.Report(pass, d)
			}
		}
	}
}

// generatedFiles holds the generated files of the package, whose types are not the place to move code to.
func generatedFiles(pass *analysis.Pass) map[*token.File]bool {
	files := map[*token.File]bool{}
	for _, f := range pass.Files {
		if filter.Generated(pass.Fset, f) {
			files[pass.Fset.File(f.Pos())] = true
		}
	}
	return files
}

type checker struct {
	pass      *analysis.Pass
	s         *Settings
	generated map[*token.File]bool
	fixed     *fixedsig.Set
	sites     map[conversion]int
}

// conversion is building a type of the package from the fields of another of the module's types.
type conversion struct{ from, to *types.TypeName }

// conversions counts, by conversion, the composite literals of the package's types that read two fields or more
// of another of the module's types, over the package's files. Collected on first use.
func (c *checker) conversions() map[conversion]int {
	if c.sites != nil {
		return c.sites
	}
	c.sites = map[conversion]int{}
	for _, f := range c.pass.Files {
		file := c.pass.Fset.File(f.Pos())
		if c.generated[file] || (!c.s.Tests && strings.HasSuffix(file.Name(), "_test.go")) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok {
				c.count(lit)
			}
			return true
		})
	}
	return c.sites
}

// count adds the conversions lit makes into its type.
func (c *checker) count(lit *ast.CompositeLit) {
	// A type declared in a function, such as a map key, is that function's own and is not counted.
	to := namedOf(c.pass.TypesInfo.TypeOf(lit))
	if to == nil || to.Pkg() != c.pass.Pkg || to.Parent() != to.Pkg().Scope() {
		return
	}
	read := map[*types.TypeName]map[types.Object]bool{}
	ast.Inspect(lit, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		s := c.pass.TypesInfo.Selections[sel]
		if s == nil || s.Kind() != types.FieldVal {
			return true
		}
		if from := declaringType(s); from != nil && from != to && sameModule(c.pass, from.Pkg()) {
			if read[from] == nil {
				read[from] = map[types.Object]bool{}
			}
			read[from][origin(s.Obj())] = true
		}
		return true
	})
	for from, fields := range read {
		if len(fields) >= 2 {
			c.sites[conversion{from: from, to: to}]++
		}
	}
}

func (c *checker) check(fd *ast.FuncDecl) (analysis.Diagnostic, bool) {
	fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
	// A constructor builds its type from the parameters; taking a struct of them is Introduce Parameter Object.
	// A function with type parameters of its own cannot become a method: Go methods take none.
	if !ok || constructor(fn) || fn.Signature().TypeParams().Len() > 0 {
		return analysis.Diagnostic{}, false
	}
	var own *types.TypeName
	if recv := fn.Signature().Recv(); recv != nil {
		own = namedOf(recv.Type())
	}
	u := collect(c.pass, fd.Body)
	target, ok := c.s.envied(u, own)
	if !ok || c.excluded(fn, u, target) {
		return analysis.Diagnostic{}, false
	}
	msg := fmt.Sprintf("%s reads %d fields of %s", fn.Name(), len(u.fields[target]), target.Name())
	if own != nil {
		msg += fmt.Sprintf(" and %d of %s", len(u.fields[own]), own.Name())
	}
	msg += fmt.Sprintf("; move it, or the part that reads them, to a method of %s", target.Name())
	return analysis.Diagnostic{Pos: fd.Name.Pos(), End: fd.Name.End(), Message: msg}, true
}

// envied returns the type the function envies, when it passes the detection strategy.
func (s *Settings) envied(u usage, own *types.TypeName) (*types.TypeName, bool) {
	target, foreign, providers := u.target(own)
	if target == nil || foreign < s.MinForeignFields || providers > s.MaxProviders {
		return nil, false
	}
	ownRead := len(u.fields[own])
	// LAA: the receiver's fields among all the fields read. Below the limit means the function is about others.
	if float64(ownRead)/float64(ownRead+foreign) >= s.MaxOwnShare-1e-9 {
		return nil, false
	}
	return target, u.share(target) >= s.MinTargetShare-1e-9
}

// excluded reports the shapes where moving the function to target is not the fix.
func (c *checker) excluded(fn *types.Func, u usage, target *types.TypeName) bool {
	// Go declares methods only in the type's package: elsewhere the function is usually a layer converting it.
	if target.Pkg() != c.pass.Pkg && !c.s.OtherPackages {
		return true
	}
	if c.generated[c.pass.Fset.File(target.Pos())] || comparator(fn, target) || u.converts(target) || u.passes(target) {
		return true
	}
	if !c.s.Conversions {
		if to := u.convertsLocally(target); to != nil && c.conversions()[conversion{from: target, to: to}] < 2 {
			return true
		}
	}
	// Collected on first use: most functions are not reported.
	if c.fixed == nil {
		c.fixed = fixedsig.New(c.pass)
	}
	// An interface or a caller sets the signature, so the function converts between that shape and the type.
	return c.fixed.Fixed(fn)
}

// member is a field or method by the type that declares it, or a package-level function with owner nil.
type member struct {
	owner *types.TypeName
	obj   types.Object
}

type usage struct {
	pkg *types.Package
	// fields holds the fields read, by the type that declares them.
	fields  map[*types.TypeName]map[types.Object]bool
	touched map[member]bool
	// reads holds where the fields are read, by the type that declares them.
	reads map[*types.TypeName][]token.Pos
	// literals are the composite literals of types declared in another package.
	literals []*ast.CompositeLit
	// local are the composite literals of the package's own types, by their type.
	local map[*ast.CompositeLit]*types.TypeName
	// passed holds where a field is read only to be handed to a function as an argument.
	passed map[token.Pos]bool
}

// collect returns the fields and methods of the module's types, by the type that declares them, and the
// module's functions, that the body uses. The standard library and other modules are left out: what they
// touch says little about which of the module's types the function belongs to.
func collect(pass *analysis.Pass, body *ast.BlockStmt) usage {
	u := usage{
		pkg:    pass.Pkg,
		fields: map[*types.TypeName]map[types.Object]bool{}, touched: map[member]bool{}, reads: map[*types.TypeName][]token.Pos{},
		passed: map[token.Pos]bool{}, local: map[*ast.CompositeLit]*types.TypeName{},
	}
	written := writes(pass, body)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// A comparator handed to slices.SortFunc belongs beside the sort, as a comparator function does. Other
			// literals, such as the predicate of slices.ContainsFunc, are part of what the function does.
			if sig, ok := pass.TypesInfo.TypeOf(n).(*types.Signature); ok && compared(sig) != nil {
				return false
			}
		case *ast.SelectorExpr:
			if !written[n] {
				u.selector(pass, n)
			}
		case *ast.CallExpr:
			u.call(pass, n)
		case *ast.CompositeLit:
			u.literal(pass, n)
		case *ast.Ident:
			if fn, ok := pass.TypesInfo.Uses[n].(*types.Func); ok && fn.Signature().Recv() == nil && sameModule(pass, fn.Pkg()) {
				u.touched[member{obj: fn.Origin()}] = true
			}
		}
		return true
	})
	return u
}

// literal records a composite literal of the module's or another package's named type.
func (u *usage) literal(pass *analysis.Pass, n *ast.CompositeLit) {
	switch t := namedOf(pass.TypesInfo.TypeOf(n)); {
	case t == nil || t.Pkg() == nil:
	case t.Pkg() != pass.Pkg:
		u.literals = append(u.literals, n)
	default:
		u.local[n] = t
	}
}

// call records the arguments of a call to the module's own function or method that are a field as it is, as
// in check.Field("user_id", in.UserID). A call to the standard library,
// such as strings.TrimSpace(r.Kind), computes with the value, as built-in functions and conversions do, so its
// arguments are left out.
func (u usage) call(pass *analysis.Pass, n *ast.CallExpr) {
	callee := typeutil.Callee(pass.TypesInfo, n)
	if callee == nil || !sameModule(pass, callee.Pkg()) {
		return
	}
	for _, arg := range n.Args {
		for {
			switch x := arg.(type) {
			case *ast.ParenExpr:
				arg = x.X
				continue
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					arg = x.X
					continue
				}
			case *ast.StarExpr:
				arg = x.X
				continue
			}
			break
		}
		if sel, ok := arg.(*ast.SelectorExpr); ok {
			u.passed[sel.Pos()] = true
		}
	}
}

// selector records a field read or a method used through n, when its type is the module's.
func (u usage) selector(pass *analysis.Pass, n *ast.SelectorExpr) {
	sel := pass.TypesInfo.Selections[n]
	if sel == nil {
		return
	}
	owner := declaringType(sel)
	if owner == nil || !sameModule(pass, owner.Pkg()) {
		return
	}
	u.touched[member{owner: owner, obj: origin(sel.Obj())}] = true
	if sel.Kind() != types.FieldVal {
		return
	}
	if u.fields[owner] == nil {
		u.fields[owner] = map[types.Object]bool{}
	}
	u.fields[owner][origin(sel.Obj())] = true
	u.reads[owner] = append(u.reads[owner], n.Pos())
}

// writes returns the selectors the body assigns to, increments or appends to itself, as in x.n = 1, x.n++,
// x.items[i] = v and x.items = append(x.items, v). Setting a field is not reading it: counted as reads, a function
// that fills a struct looks like it envies the struct.
func writes(pass *analysis.Pass, body *ast.BlockStmt) map[*ast.SelectorExpr]bool {
	w := map[*ast.SelectorExpr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				sel := changed(lhs)
				if sel == nil {
					continue
				}
				w[sel] = true
				if len(n.Lhs) == len(n.Rhs) {
					if arg := appended(pass, n.Rhs[i]); arg != nil && types.ExprString(arg) == types.ExprString(sel) {
						w[arg] = true
					}
				}
			}
		case *ast.IncDecStmt:
			if sel := changed(n.X); sel != nil {
				w[sel] = true
			}
		}
		return true
	})
	return w
}

// changed returns the selector an assignment changes: x.f in x.f, x.f[i] and *x.f.
func changed(e ast.Expr) *ast.SelectorExpr {
	for {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			return x
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// appended returns the first argument of a call to the built-in append, when it is a selector.
func appended(pass *analysis.Pass, e ast.Expr) *ast.SelectorExpr {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return nil
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	if b, ok := pass.TypesInfo.Uses[id].(*types.Builtin); !ok || b.Name() != "append" {
		return nil
	}
	sel, _ := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	return sel
}

// target returns the type other than own whose fields the body reads most, with the fields read of every type
// other than own (ATFD) and the number of those types (FDP). Ties go as first orders them, so reports are stable.
func (u usage) target(own *types.TypeName) (target *types.TypeName, foreign, providers int) {
	for t, fields := range u.fields {
		if t == own {
			continue
		}
		foreign += len(fields)
		providers++
		if target == nil || len(fields) > len(u.fields[target]) || len(fields) == len(u.fields[target]) && u.first(t, target) {
			target = t
		}
	}
	return target, foreign, providers
}

// first orders types by name, then the package's own type, where a method can be added, before another package's.
func (u usage) first(a, b *types.TypeName) bool {
	if a.Name() != b.Name() {
		return a.Name() < b.Name()
	}
	if a.Pkg() != b.Pkg() {
		return a.Pkg() == u.pkg || b.Pkg() != u.pkg && a.Pkg().Path() < b.Pkg().Path()
	}
	return a.Pos() < b.Pos()
}

// share is the part of the touched members that t declares.
func (u usage) share(t *types.TypeName) float64 {
	n := 0
	for m := range u.touched {
		if m.owner == t {
			n++
		}
	}
	return float64(n) / float64(len(u.touched))
}

// passes reports whether most reads of t's fields, half or more, hand the field to a function as it is: the
// function wires t's parts into other calls, as a struct of dependencies or of request parameters is used, and
// does not compute with t.
func (u usage) passes(t *types.TypeName) bool {
	in := 0
	for _, pos := range u.reads[t] {
		if u.passed[pos] {
			in++
		}
	}
	return 2*in >= len(u.reads[t])
}

// converts reports whether most reads of t's fields go into literals of another package's types: the function
// converts t at a boundary, such as into a protobuf message, and the other type is not t's to know.
func (u usage) converts(t *types.TypeName) bool {
	in := 0
	for _, pos := range u.reads[t] {
		for _, lit := range u.literals {
			if lit.Pos() <= pos && pos < lit.End() {
				in++
				break
			}
		}
	}
	return 2*in >= len(u.reads[t])
}

// convertsLocally returns the type of the package that most reads of t's fields, half or more, go into the
// literals of: the function converts t into that type, as an export builds its rows. It returns nil otherwise,
// and the type taking the most reads when there are several.
func (u usage) convertsLocally(t *types.TypeName) *types.TypeName {
	by := map[*types.TypeName]int{}
	in := 0
	for _, pos := range u.reads[t] {
		if at := u.innermost(t, pos); at != nil {
			by[u.local[at]]++
			in++
		}
	}
	if len(u.reads[t]) == 0 || 2*in < len(u.reads[t]) {
		return nil
	}
	var most *types.TypeName
	for to, n := range by {
		if most == nil || n > by[most] || (n == by[most] && u.first(to, most)) {
			most = to
		}
	}
	return most
}

// innermost returns the innermost literal of a type of the package other than t that holds pos: the type the
// read at pos converts into.
func (u usage) innermost(t *types.TypeName, pos token.Pos) *ast.CompositeLit {
	var at *ast.CompositeLit
	for lit, lt := range u.local {
		if lt != t && lit.Pos() <= pos && pos < lit.End() && (at == nil || lit.Pos() > at.Pos()) {
			at = lit
		}
	}
	return at
}

// constructor reports a function named New or NewT or newT, by the convention of Effective Go.
func constructor(fn *types.Func) bool {
	if fn.Signature().Recv() != nil {
		return false
	}
	if fn.Name() == "New" {
		return true
	}
	rest, ok := strings.CutPrefix(fn.Name(), "New")
	if !ok {
		rest, ok = strings.CutPrefix(fn.Name(), "new")
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return ok && unicode.IsUpper(r)
}

// comparator reports the shape slices.SortFunc and slices.EqualFunc take, which compares two values of t
// and belongs beside the sort, not on t.
func comparator(fn *types.Func, t *types.TypeName) bool {
	return compared(fn.Signature()) == t
}

// compared returns the type a signature compares: two parameters of one named type and an int or bool result.
func compared(sig *types.Signature) *types.TypeName {
	if sig.Params().Len() != 2 || sig.Results().Len() != 1 {
		return nil
	}
	t := namedOf(sig.Params().At(0).Type())
	if t == nil || namedOf(sig.Params().At(1).Type()) != t {
		return nil
	}
	basic, ok := sig.Results().At(0).Type().Underlying().(*types.Basic)
	if !ok || basic.Kind() != types.Int && basic.Kind() != types.Bool {
		return nil
	}
	return t
}

// declaringType is the type that declares the selected field or method, following embedded fields, so a
// promoted field belongs to the struct that declares it and not to the one that embeds it.
func declaringType(sel *types.Selection) *types.TypeName {
	if fn, ok := sel.Obj().(*types.Func); ok {
		return namedOf(fn.Signature().Recv().Type())
	}
	t := sel.Recv()
	index := sel.Index()
	for _, i := range index[:len(index)-1] {
		st, ok := deref(t).Underlying().(*types.Struct)
		if !ok {
			return nil
		}
		t = st.Field(i).Type()
	}
	return namedOf(t)
}

// origin maps a member of an instance of a generic type to the declared one, so two instances share it.
func origin(obj types.Object) types.Object {
	switch obj := obj.(type) {
	case *types.Var:
		return obj.Origin()
	case *types.Func:
		return obj.Origin()
	}
	return obj
}

func namedOf(t types.Type) *types.TypeName {
	if named, ok := types.Unalias(deref(t)).(*types.Named); ok {
		return named.Origin().Obj()
	}
	return nil
}

func deref(t types.Type) types.Type {
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func sameModule(pass *analysis.Pass, pkg *types.Package) bool {
	if pkg == nil {
		return false
	}
	if pkg == pass.Pkg {
		return true
	}
	if pass.Module == nil || pass.Module.Path == "" {
		return false
	}
	return pkg.Path() == pass.Module.Path || strings.HasPrefix(pkg.Path(), pass.Module.Path+"/")
}
