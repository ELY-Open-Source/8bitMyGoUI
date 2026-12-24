package archtest

import (
	"go/ast"
	"maps"
	"strings"
)

// index knows a package's imports, assignments and funcs.
type index struct {
	pkgs   map[*ast.Ident]string
	values map[any][]ast.Expr
	funcs  map[string][]*ast.FuncDecl
}

func newIndex(p goPackage) *index {
	x := &index{map[*ast.Ident]string{}, map[any][]ast.Expr{}, map[string][]*ast.FuncDecl{}}
	for _, f := range p.files {
		imported := map[string]string{}
		if p.path == "docs" {
			maps.Copy(imported, assumed)
		}
		for _, im := range f.ast.Imports {
			path := importPath(im)
			name := strings.TrimSuffix(path, "/v2")
			name = name[strings.LastIndex(name, "/")+1:]
			if im.Name != nil {
				name = im.Name.Name
			}
			imported[name] = path
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				x.funcs[n.Name.Name] = append(x.funcs[n.Name.Name], n)
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Obj == nil && imported[id.Name] != "" {
					x.pkgs[id] = imported[id.Name]
				}
			case *ast.AssignStmt:
				for i, to := range n.Lhs {
					x.keep(to, n.Rhs, i)
				}
			case *ast.ValueSpec:
				for i, to := range n.Names {
					x.keep(to, n.Values, i)
				}
			case *ast.KeyValueExpr:
				if id, ok := n.Key.(*ast.Ident); ok {
					x.values["."+id.Name] = append(x.values["."+id.Name], n.Value)
				}
			}
			return true
		})
	}
	return x
}

// assumed are the imports a bare documentation snippet leaves out.
var assumed = func() map[string]string {
	out := map[string]string{"ui": uiPath, "s": stylePath}
	for path := range tiers {
		if !strings.Contains(path, "/") {
			out[path] = module + path
		}
	}
	return out
}()

// keep notes the value a variable or field takes.
func (x *index) keep(to ast.Expr, from []ast.Expr, i int) {
	if len(from) == 1 {
		i = 0
	}
	if i >= len(from) {
		return
	}
	var key any
	switch to := to.(type) {
	case *ast.Ident:
		if to.Obj == nil {
			return
		}
		key = to.Obj
	case *ast.SelectorExpr:
		key = "." + to.Sel.Name
	default:
		return
	}
	x.values[key] = append(x.values[key], from[i])
}

// packageOf is the path of the package e names.
func (x *index) packageOf(e ast.Expr) string {
	id, _ := e.(*ast.Ident)
	return x.pkgs[id]
}

// origins are the package calls e's value may come from.
func (x *index) origins(e ast.Expr) []*ast.CallExpr {
	return x.follow(e, map[any]bool{})
}

func (x *index) follow(e ast.Expr, seen map[any]bool) (out []*ast.CallExpr) {
	// all follows each value once, so cycles end.
	all := func(key any, from []ast.Expr) {
		if seen[key] {
			return
		}
		seen[key] = true
		for _, v := range from {
			out = append(out, x.follow(v, seen)...)
		}
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return x.follow(e.X, seen)
	case *ast.Ident:
		if e.Obj != nil {
			all(e.Obj, x.values[e.Obj])
		}
	case *ast.SelectorExpr:
		all("."+e.Sel.Name, x.values["."+e.Sel.Name])
	case *ast.CallExpr:
		switch fun := bare(e.Fun).(type) {
		case *ast.FuncLit:
			all(fun, returns(fun.Body))
		case *ast.Ident:
			if fun.Obj != nil {
				for _, v := range x.values[fun.Obj] {
					if lit, ok := v.(*ast.FuncLit); ok {
						all(lit, returns(lit.Body))
					}
				}
			}
			for _, fn := range x.funcs[fun.Name] {
				all(fn, returns(fn.Body))
			}
		case *ast.SelectorExpr:
			switch x.packageOf(fun.X) {
			case "":
				out = x.follow(fun.X, seen)
				for _, fn := range x.funcs[fun.Sel.Name] {
					all(fn, returns(fn.Body))
				}
			case module + "pixel":
				// Shell hands back the element it was given.
				if fun.Sel.Name == "Shell" && len(e.Args) > 0 {
					return x.follow(e.Args[0], seen)
				}
				return []*ast.CallExpr{e}
			default:
				return []*ast.CallExpr{e}
			}
		}
	}
	return out
}

// returns are the results of body, inner funcs aside.
func returns(body *ast.BlockStmt) (out []ast.Expr) {
	if body == nil {
		return nil
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if r, ok := n.(*ast.ReturnStmt); ok {
			out = append(out, r.Results...)
		}
		_, inner := n.(*ast.FuncLit)
		return !inner
	})
	return out
}

// bare strips parentheses and type arguments.
func bare(e ast.Expr) ast.Expr {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		default:
			return e
		}
	}
}

// typeName is a type's name without package, pointer or arguments.
func typeName(e ast.Expr) string {
	switch e := bare(e).(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.StarExpr:
		return typeName(e.X)
	}
	return ""
}
