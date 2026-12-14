// Package fixedsig finds functions whose signature is fixed from outside: methods that implement an
// interface the package reaches, and functions the package uses as values.
package fixedsig

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Set answers Fixed for the functions of one package.
type Set struct {
	pass   *analysis.Pass
	ifaces []*types.Interface
	values map[types.Object]bool
}

// New collects the interfaces and function values of the package.
func New(pass *analysis.Pass) *Set {
	return &Set{pass: pass, ifaces: interfaces(pass), values: funcValues(pass)}
}

// Fixed reports whether fn's signature is set by an interface it implements or by where it is passed.
func (s *Set) Fixed(fn *types.Func) bool {
	return s.values[fn] || implementsInterface(s.pass, fn, s.ifaces)
}

func interfaces(pass *analysis.Pass) []*types.Interface {
	c := collector{seen: map[types.Type]bool{}}
	c.scope(pass.Pkg.Scope())
	for _, imp := range pass.Pkg.Imports() {
		c.scope(imp.Scope())
	}
	// Parameter types reach interfaces of indirect imports, and of type arguments the call inferred.
	for _, tv := range pass.TypesInfo.Types {
		if tv.Type != nil {
			c.add(tv.Type)
			c.signature(tv.Type)
		}
	}
	for _, inst := range pass.TypesInfo.Instances {
		c.signature(inst.Type)
	}
	return c.out
}

type collector struct {
	seen map[types.Type]bool
	out  []*types.Interface
}

func (c *collector) add(t types.Type) {
	if c.seen[t] {
		return
	}
	c.seen[t] = true
	if it, ok := t.Underlying().(*types.Interface); ok && it.NumMethods() > 0 {
		c.out = append(c.out, it)
	}
}

func (c *collector) scope(scope *types.Scope) {
	for _, n := range scope.Names() {
		tn, ok := scope.Lookup(n).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if named, ok := tn.Type().(*types.Named); ok && named.TypeParams().Len() > 0 {
			continue // only its instantiations can be implemented
		}
		c.add(tn.Type())
	}
}

func (c *collector) signature(t types.Type) {
	sig, ok := t.(*types.Signature)
	if !ok {
		return
	}
	for v := range sig.Params().Variables() {
		c.add(v.Type())
	}
	for v := range sig.Results().Variables() {
		c.add(v.Type())
	}
}

func implementsInterface(pass *analysis.Pass, fn *types.Func, ifaces []*types.Interface) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	for _, t := range methodHolders(pass, fn) {
		for _, it := range ifaces {
			if _, ok := hasMethod(it, fn.Name()); !ok {
				continue
			}
			if types.Implements(t, it) || types.Implements(types.NewPointer(t), it) {
				return true
			}
		}
	}
	return false
}

// A method promoted through embedding counts for every type of the package that embeds its receiver.
func methodHolders(pass *analysis.Pass, fn *types.Func) []types.Type {
	t := fn.Signature().Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	holders := []types.Type{t}
	scope := pass.Pkg.Scope()
	for _, n := range scope.Names() {
		tn, ok := scope.Lookup(n).(*types.TypeName)
		if !ok || tn.IsAlias() || types.Identical(tn.Type(), t) {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), true, pass.Pkg, fn.Name())
		if obj == fn {
			holders = append(holders, tn.Type())
		}
	}
	return holders
}

func hasMethod(it *types.Interface, name string) (*types.Func, bool) {
	for m := range it.Methods() {
		if m.Name() == name {
			return m, true
		}
	}
	return nil, false
}

// Where a function is passed as a value, the receiving parameter fixes its signature.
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
