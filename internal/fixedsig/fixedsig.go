// Package fixedsig finds functions whose signature is fixed from outside: methods that implement an
// interface the package reaches or satisfy a constraint in it, and functions the package uses as values.
package fixedsig

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Set answers Fixed for the functions of one package.
type Set struct {
	pass      *analysis.Pass
	ifaces    []*types.Interface
	instances map[*types.TypeName][]types.Type
	values    map[types.Object]bool
	// constrained holds the methods type arguments of the package need for a constraint.
	constrained map[types.Object]bool
}

// New collects the interfaces and function values of the package.
func New(pass *analysis.Pass) *Set {
	c := collect(pass)
	return &Set{pass: pass, ifaces: c.ifaces, instances: c.instances, values: funcValues(pass), constrained: constraintMethods(pass)}
}

// Fixed reports whether fn's signature is set by an interface it implements, by a constraint or by where it is passed.
func (s *Set) Fixed(fn *types.Func) bool {
	return s.values[fn] || s.constrained[fn] || s.implementsInterface(fn)
}

func collect(pass *analysis.Pass) collector {
	c := collector{seen: map[types.Type]bool{}, instances: map[*types.TypeName][]types.Type{}}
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
		c.add(inst.Type)
		c.signature(inst.Type)
	}
	return c
}

type collector struct {
	seen map[types.Type]bool
	// instances holds the instances of each generic type; its methods implement an interface as one of these.
	instances map[*types.TypeName][]types.Type
	ifaces    []*types.Interface
}

func (c *collector) add(t types.Type) {
	if c.seen[t] {
		return
	}
	c.seen[t] = true
	if it, ok := t.Underlying().(*types.Interface); ok && it.NumMethods() > 0 {
		c.ifaces = append(c.ifaces, it)
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		c.add(p.Elem())
	}
	if named, ok := types.Unalias(t).(*types.Named); ok && named.TypeArgs().Len() > 0 {
		c.instances[named.Origin().Obj()] = append(c.instances[named.Origin().Obj()], named)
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

func (s *Set) implementsInterface(fn *types.Func) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	for _, t := range s.methodHolders(fn) {
		for _, it := range s.ifaces {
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
func (s *Set) methodHolders(fn *types.Func) []types.Type {
	t := fn.Signature().Recv().Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	holders := s.withInstances(t)
	scope := s.pass.Pkg.Scope()
	for _, n := range scope.Names() {
		tn, ok := scope.Lookup(n).(*types.TypeName)
		if !ok || tn.IsAlias() || types.Identical(tn.Type(), t) {
			continue
		}
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(tn.Type()), true, s.pass.Pkg, fn.Name())
		if m, ok := obj.(*types.Func); ok && m.Origin() == fn {
			holders = append(holders, s.withInstances(tn.Type())...)
		}
	}
	return holders
}

func (s *Set) withInstances(t types.Type) []types.Type {
	ts := []types.Type{t}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		ts = append(ts, s.instances[named.Origin().Obj()]...)
	}
	return ts
}

func hasMethod(it *types.Interface, name string) (*types.Func, bool) {
	for m := range it.Methods() {
		if m.Name() == name {
			return m, true
		}
	}
	return nil, false
}

// A constraint such as Doer[T] is recorded with its type parameters, not as the Doer[int] a type argument satisfies,
// so the methods are looked up on the type argument.
func constraintMethods(pass *analysis.Pass) map[types.Object]bool {
	methods := map[types.Object]bool{}
	for id, inst := range pass.TypesInfo.Instances {
		generic, ok := pass.TypesInfo.Uses[id].Type().(interface{ TypeParams() *types.TypeParamList })
		if !ok {
			continue
		}
		for i := range generic.TypeParams().Len() {
			constraint, ok := generic.TypeParams().At(i).Constraint().Underlying().(*types.Interface)
			if !ok {
				continue
			}
			for m := range constraint.Methods() {
				obj, _, _ := types.LookupFieldOrMethod(inst.TypeArgs.At(i), true, m.Pkg(), m.Name())
				if fn, ok := obj.(*types.Func); ok {
					methods[fn.Origin()] = true
				}
			}
		}
	}
	return methods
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
