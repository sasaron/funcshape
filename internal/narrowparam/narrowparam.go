// Package narrowparam implements the narrowparam analyzer.
package narrowparam

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sasaron/funcshape/internal/filter"
	"github.com/sasaron/funcshape/internal/fixedsig"
)

const name = "narrowparam"

// Settings configure the analyzer.
type Settings struct {
	// MaxRead is the most fields a reported parameter may have read.
	MaxRead int `json:"max-read"`
	// MinFields is the fewest fields a struct needs for its parameters to be checked.
	MinFields int `json:"min-fields"`
	// MaxAffinity is the share of the members a function touches, belonging to the struct, from which on the
	// function counts as answering a question about the struct and is not reported. Above 1 turns this off.
	MaxAffinity float64 `json:"max-affinity"`
	// Exported also checks exported functions and methods.
	Exported bool `json:"exported"`
	// Tests includes _test.go files.
	Tests bool `json:"tests"`
	// Nolint honors //nolint:narrowparam comments.
	Nolint bool `json:"nolint"`
}

// DefaultSettings returns the settings the command line starts from.
func DefaultSettings() Settings {
	return Settings{MaxRead: 1, MinFields: 4, MaxAffinity: 0.25, Nolint: true}
}

// Analyzer uses DefaultSettings, changed through its flags.
var Analyzer = newWithFlags()

func newWithFlags() *analysis.Analyzer {
	s := DefaultSettings()
	a := newAnalyzer(&s)
	a.Flags.IntVar(&s.MaxRead, "max-read", s.MaxRead, "most fields a reported parameter may have read")
	a.Flags.IntVar(&s.MinFields, "min-fields", s.MinFields, "fewest fields a struct needs for its parameters to be checked")
	a.Flags.Float64Var(&s.MaxAffinity, "max-affinity", s.MaxAffinity, "share of the touched members belonging to the struct from which on a function is not reported; above 1 turns this off")
	a.Flags.BoolVar(&s.Exported, "exported", s.Exported, "also check exported functions and methods")
	a.Flags.BoolVar(&s.Tests, "tests", s.Tests, "include _test.go files")
	a.Flags.BoolVar(&s.Nolint, "nolint", s.Nolint, "honor //nolint:narrowparam comments")
	return a
}

// New returns an analyzer with the given settings.
func New(s Settings) *analysis.Analyzer {
	return newAnalyzer(&s)
}

func newAnalyzer(s *Settings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:  name,
		Doc:   "reports struct parameters of which an unexported function reads only one field",
		URL:   "https://github.com/sasaron/funcshape/blob/main/docs/analyzers.md#narrowparam",
		Flags: *flag.NewFlagSet(name, flag.ExitOnError),
		Run: func(pass *analysis.Pass) (any, error) {
			if s.MaxRead < 1 || s.MinFields < 1 {
				return nil, fmt.Errorf("max-read is %d and min-fields is %d; both must be 1 or more", s.MaxRead, s.MinFields)
			}
			if !(s.MaxAffinity > 0) || math.IsInf(s.MaxAffinity, 1) {
				return nil, fmt.Errorf("max-affinity is %g; it must be a number above 0", s.MaxAffinity)
			}
			run(pass, s)
			return nil, nil
		},
	}
}

func run(pass *analysis.Pass, s *Settings) {
	c := checker{pass: pass, s: s}
	for _, f := range filter.Files(pass, name, filter.Options{Tests: s.Tests, Nolint: s.Nolint}) {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				c.check(f, fd)
			}
		}
	}
}

type checker struct {
	pass    *analysis.Pass
	s       *Settings
	fixed   *fixedsig.Set
	ignored map[string]bool
}

func (c *checker) check(f *filter.File, fd *ast.FuncDecl) {
	fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
	// An exported parameter type is the API's choice, such as a domain rule that takes the entity.
	if !ok || fn.Exported() && !c.s.Exported {
		return
	}
	candidates := structParams(c.pass, fd, c.s.MinFields)
	if len(candidates) == 0 {
		return
	}
	// Collected on first use: most functions have no candidate.
	if c.fixed == nil {
		c.fixed = fixedsig.New(c.pass)
	}
	if c.fixed.Fixed(fn) {
		return
	}
	var touched map[member]bool
	for _, p := range candidates {
		read, ok := c.narrowable(fd, p)
		if !ok {
			continue
		}
		if touched == nil {
			touched = members(c.pass, fd.Body)
		}
		// A function whose members are mostly the struct's answers a question about it; narrowing loses that.
		if affinity(touched, p.named.Obj()) >= c.s.MaxAffinity-1e-9 {
			continue
		}
		msg := fmt.Sprintf("%s reads only %s of the %d fields of %s; take what it reads instead", fn.Name(), fieldList(p.typeName, read), p.fields, p.typeName)
		if built, calls := c.literalCalls(fd, fn, p.index); built > 0 {
			msg += fmt.Sprintf(" (%d of %d calls build the %s only to pass it)", built, calls, p.typeName)
		}
		f.Report(c.pass, analysis.Diagnostic{Pos: p.id.Pos(), End: p.id.End(), Message: msg})
	}
}

// narrowable returns the fields fd reads through p, when p could take those fields instead.
func (c *checker) narrowable(fd *ast.FuncDecl, p param) ([]string, bool) {
	read, whole := fieldUses(c.pass, fd.Body, p.v)
	switch {
	case whole, len(read) == 0, len(read) > c.s.MaxRead, len(read) == p.fields:
		return nil, false
	case !allExported(read), !c.writable(p, read), c.otherBuild(fd):
		return nil, false
	}
	return read, true
}

type param struct {
	id       *ast.Ident
	v        *types.Var
	named    *types.Named
	index    int
	typeName string
	fields   int
}

// Only structs of this module: a function may well read one field of a library's large struct.
func structParams(pass *analysis.Pass, fd *ast.FuncDecl, minFields int) []param {
	var params []param
	index := -1
	for _, field := range fd.Type.Params.List {
		if len(field.Names) == 0 {
			index++
		}
		for _, id := range field.Names {
			index++
			v, ok := pass.TypesInfo.Defs[id].(*types.Var)
			if !ok || id.Name == "_" {
				continue
			}
			// Narrowing a pointer moves the read to the caller: a closure, a loop or a branch would see another value.
			named, ok := types.Unalias(v.Type()).(*types.Named)
			if !ok || !sameModule(pass, named.Obj().Pkg()) {
				continue
			}
			st, ok := named.Underlying().(*types.Struct)
			if !ok || st.NumFields() < minFields {
				continue
			}
			params = append(params, param{id: id, v: v, named: named, index: index, typeName: named.Obj().Name(), fields: st.NumFields()})
		}
	}
	return params
}

// member is a field or method by the type that declares it, or a package-level function with owner nil.
type member struct {
	owner *types.TypeName
	obj   types.Object
}

// members returns the fields and methods of the module's types, by the type that declares them, and the
// module's functions, that the body uses. The standard library and other modules are left out, as JMove
// leaves out java.lang and java.util: what they touch says little about which of the module's types the
// function belongs to.
func members(pass *analysis.Pass, body *ast.BlockStmt) map[member]bool {
	touched := map[member]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if sel := pass.TypesInfo.Selections[n]; sel != nil {
				if owner := declaringType(sel); owner != nil && sameModule(pass, owner.Pkg()) {
					touched[member{owner: owner, obj: sel.Obj()}] = true
				}
			}
		case *ast.Ident:
			if fn, ok := pass.TypesInfo.Uses[n].(*types.Func); ok && fn.Signature().Recv() == nil && sameModule(pass, fn.Pkg()) {
				touched[member{obj: fn.Origin()}] = true
			}
		}
		return true
	})
	return touched
}

// declaringType is the type that declares the selected field or method, following embedded fields, so a
// promoted sync.Mutex.Lock belongs to sync.Mutex and not to the struct that embeds it.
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

// affinity is the share of the touched members that belong to t: LAA of Lanza and Marinescu, for a function.
func affinity(touched map[member]bool, t *types.TypeName) float64 {
	if len(touched) == 0 {
		return 0
	}
	own := 0
	for m := range touched {
		if m.owner == t {
			own++
		}
	}
	return float64(own) / float64(len(touched))
}

// literalCalls counts the calls of fn in the package, and those that build the argument at index as a
// composite literal. Calls in _test.go files count only for a function declared in one, so the package and
// its test variant say the same.
func (c *checker) literalCalls(fd *ast.FuncDecl, fn *types.Func, index int) (built, calls int) {
	inTest := strings.HasSuffix(c.pass.Fset.Position(fd.Pos()).Filename, "_test.go")
	for _, f := range c.pass.Files {
		if !inTest && strings.HasSuffix(c.pass.Fset.Position(f.Pos()).Filename, "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			i, ok := c.argIndex(call, fn, index)
			if !ok {
				return true
			}
			calls++
			// A call such as f(pair()) passes several results through one argument; it counts, unbuilt.
			if i < len(call.Args) {
				if _, ok := ast.Unparen(call.Args[i]).(*ast.CompositeLit); ok {
					built++
				}
			}
			return true
		})
	}
	return built, calls
}

// argIndex returns the position of the parameter at index in the arguments of call, when call calls fn.
// A method expression T.m passes the receiver first.
func (c *checker) argIndex(call *ast.CallExpr, fn *types.Func, index int) (int, bool) {
	fun := ast.Unparen(call.Fun)
	for {
		switch e := fun.(type) {
		case *ast.IndexExpr:
			fun = ast.Unparen(e.X)
			continue
		case *ast.IndexListExpr:
			fun = ast.Unparen(e.X)
			continue
		}
		break
	}
	var id *ast.Ident
	shift := 0
	switch e := fun.(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
		if sel := c.pass.TypesInfo.Selections[e]; sel != nil && sel.Kind() == types.MethodExpr {
			shift = 1
		}
	default:
		return 0, false
	}
	used, ok := c.pass.TypesInfo.Uses[id].(*types.Func)
	if !ok || used.Origin() != fn.Origin() {
		return 0, false
	}
	return index + shift, true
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

// fieldUses returns the top-level fields the body reads through v, and whether the body uses v any other
// way: passing, assigning or returning it, calling its methods, or writing its fields.
func fieldUses(pass *analysis.Pass, body *ast.BlockStmt, v *types.Var) (read []string, whole bool) {
	u := uses{pass: pass, v: v, selected: map[*ast.Ident]bool{}}
	ast.Inspect(body, u.visit)
	if u.whole {
		return nil, true
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == v && !u.selected[id] {
			u.whole = true
		}
		return !u.whole
	})
	return u.read, u.whole
}

type uses struct {
	pass     *analysis.Pass
	v        *types.Var
	selected map[*ast.Ident]bool
	read     []string
	whole    bool
}

func (u *uses) visit(n ast.Node) bool {
	if u.whole {
		return false
	}
	switch n := n.(type) {
	case *ast.AssignStmt:
		u.whole = slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool { return rootIs(u.pass, e, u.v) })
	case *ast.RangeStmt:
		u.whole = n.Tok == token.ASSIGN && (rootIs(u.pass, n.Key, u.v) || rootIs(u.pass, n.Value, u.v))
	case *ast.IncDecStmt:
		u.whole = rootIs(u.pass, n.X, u.v)
	case *ast.SliceExpr:
		// Slicing an array field takes its address.
		_, isArray := u.pass.TypesInfo.TypeOf(n.X).Underlying().(*types.Array)
		u.whole = isArray && rootIs(u.pass, n.X, u.v)
	case *ast.CallExpr:
		u.whole = isOffsetof(u.pass, n) && slices.ContainsFunc(n.Args, func(e ast.Expr) bool { return rootIs(u.pass, e, u.v) })
	case *ast.UnaryExpr:
		u.whole = n.Op == token.AND && rootIs(u.pass, n.X, u.v)
	case *ast.SelectorExpr:
		return u.selector(n)
	}
	return !u.whole
}

func (u *uses) selector(n *ast.SelectorExpr) bool {
	sel := u.pass.TypesInfo.Selections[n]
	// A pointer method called on a field may change the struct the caller holds.
	if sel != nil && sel.Kind() == types.MethodVal && pointerRecv(sel) && rootIs(u.pass, n.X, u.v) {
		u.whole = true
		return false
	}
	id, ok := ast.Unparen(n.X).(*ast.Ident)
	if !ok || u.pass.TypesInfo.Uses[id] != u.v {
		return true
	}
	u.selected[id] = true
	if sel == nil || sel.Kind() != types.FieldVal {
		u.whole = true
		return false
	}
	if top := topField(u.v.Type(), sel.Index()[0]); !slices.Contains(u.read, top) {
		u.read = append(u.read, top)
	}
	return true
}

// rootIs reports whether e is v, or a field, index or dereference reached from v.
func rootIs(pass *analysis.Pass, e ast.Expr, v *types.Var) bool {
	if e == nil {
		return false
	}
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			return pass.TypesInfo.Uses[x] == v
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return false
		}
	}
}

// unsafe.Offsetof needs a selector, not the field's value.
func isOffsetof(pass *analysis.Pass, call *ast.CallExpr) bool {
	var id *ast.Ident
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	default:
		return false
	}
	b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && b.Name() == "Offsetof"
}

// The narrowed parameter's type has to be one the function's package can name.
func (c *checker) writable(p param, read []string) bool {
	st, _ := p.v.Type().Underlying().(*types.Struct)
	for f := range st.Fields() {
		if slices.Contains(read, f.Name()) && !nameable(c.pass.Pkg, f.Type(), map[types.Type]bool{}) {
			return false
		}
	}
	return true
}

func nameable(pkg *types.Package, t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return true
	}
	seen[t] = true
	if !visible(pkg, types.Unalias(t)) {
		return false
	}
	for _, c := range components(types.Unalias(t)) {
		if !nameable(pkg, c, seen) {
			return false
		}
	}
	return true
}

func visible(pkg *types.Package, t types.Type) bool {
	switch t := t.(type) {
	case *types.Named:
		obj := t.Obj()
		return obj.Pkg() == nil || obj.Pkg() == pkg || obj.Exported() && importable(pkg.Path(), obj.Pkg().Path())
	case *types.Struct:
		for f := range t.Fields() {
			if !f.Exported() && f.Pkg() != pkg {
				return false
			}
		}
	}
	return true
}

func components(t types.Type) []types.Type {
	var out []types.Type
	switch t := t.(type) {
	case *types.Named:
		out = slices.Collect(t.TypeArgs().Types())
	case *types.Pointer:
		out = []types.Type{t.Elem()}
	case *types.Slice:
		out = []types.Type{t.Elem()}
	case *types.Array:
		out = []types.Type{t.Elem()}
	case *types.Chan:
		out = []types.Type{t.Elem()}
	case *types.Map:
		out = []types.Type{t.Key(), t.Elem()}
	case *types.Struct:
		for f := range t.Fields() {
			out = append(out, f.Type())
		}
	case *types.Signature:
		for v := range t.Params().Variables() {
			out = append(out, v.Type())
		}
		for v := range t.Results().Variables() {
			out = append(out, v.Type())
		}
	}
	return out
}

func importable(from, path string) bool {
	i := strings.LastIndex(path, "/internal/")
	if i < 0 {
		if strings.HasSuffix(path, "/internal") {
			i = len(path) - len("/internal")
		} else {
			return !strings.HasPrefix(path, "internal/") && path != "internal"
		}
	}
	parent := path[:i]
	return from == parent || strings.HasPrefix(from, parent+"/")
}

// A function of the same name in a file another build excludes may use the parameter whole.
func (c *checker) otherBuild(fd *ast.FuncDecl) bool {
	if c.ignored == nil {
		c.ignored = ignoredFuncs(c.pass)
	}
	return c.ignored[funcKey(fd)]
}

func ignoredFuncs(pass *analysis.Pass) map[string]bool {
	names := map[string]bool{}
	for _, path := range pass.IgnoredFiles {
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok {
				names[funcKey(fd)] = true
			}
		}
	}
	return names
}

func funcKey(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.IndexListExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name + "." + fd.Name.Name
		}
		return fd.Name.Name
	}
}

func pointerRecv(sel *types.Selection) bool {
	fn, ok := sel.Obj().(*types.Func)
	if !ok {
		return false
	}
	_, ptr := fn.Signature().Recv().Type().(*types.Pointer)
	return ptr
}

// An unexported field belongs to a type that hides its state; the caller cannot pass the field instead.
func allExported(fields []string) bool {
	for _, f := range fields {
		if !ast.IsExported(f) {
			return false
		}
	}
	return true
}

func topField(t types.Type, index int) string {
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return "?"
	}
	return st.Field(index).Name()
}

func fieldList(typeName string, fields []string) string {
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = typeName + "." + f
	}
	return strings.Join(names, " and ")
}
