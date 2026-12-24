package archtest

import (
	"go/ast"
	"maps"
	"slices"
	"strings"
)

// makers return a new element with none of owned set.
var makers = map[string][]string{
	uiPath: strings.Fields("Box Row Column ZStack Spacer ScrollView Button PrimaryButton ButtonBase Text Textf RichText Spans " +
		"Badge Form Fieldset RadioGroup Themed"),
	module + "pixel": {"Pad"},
}

// passers return the element they are given first.
var passers = map[string][]string{module + "pixel": {"Shell"}}

// index knows a package's imports, names and local variables' values.
type index struct {
	pkgs map[*ast.Ident]string
	// values are the package's names that are no types.
	values map[string]bool
	given  map[*ast.Object][]ast.Expr
	// shared are the names every file of the package sees.
	shared map[*ast.Object]bool
}

func newIndex(p goPackage) *index {
	x := &index{map[*ast.Ident]string{}, map[string]bool{}, map[*ast.Object][]ast.Expr{}, map[*ast.Object]bool{}}
	for _, f := range p.files {
		for name, obj := range f.ast.Scope.Objects {
			x.shared[obj] = true
			if obj.Kind != ast.Typ {
				x.values[name] = true
			}
		}
	}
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
			case *ast.SelectorExpr:
				if id, ok := n.X.(*ast.Ident); ok && id.Obj == nil && imported[id.Name] != "" {
					x.pkgs[id] = imported[id.Name]
				}
			case *ast.AssignStmt:
				for i, to := range n.Lhs {
					x.give(to, n.Rhs, i)
				}
			case *ast.ValueSpec:
				for i, to := range n.Names {
					if n.Values != nil {
						x.give(to, n.Values, i)
					}
				}
			case *ast.RangeStmt:
				x.give(n.Key, nil, 0)
				x.give(n.Value, nil, 0)
			case *ast.UnaryExpr:
				// An element has no operator but &.
				x.give(n.X, nil, 0)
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

// give notes that to takes the ith value, if known.
func (x *index) give(to ast.Expr, values []ast.Expr, i int) {
	id, _ := ast.Unparen(to).(*ast.Ident)
	if id == nil || id.Obj == nil || x.shared[id.Obj] {
		return
	}
	// A parameter holds what its caller gave.
	if _, param := id.Obj.Decl.(*ast.Field); param {
		return
	}
	var value ast.Expr
	if i < len(values) {
		value = values[i]
	}
	x.given[id.Obj] = append(x.given[id.Obj], value)
}

// allows judges one of owned; call is nil without one.
func (x *index) allows(sel *ast.SelectorExpr, call *ast.CallExpr) bool {
	from := x.packageOf(sel.X)
	switch {
	case from != "":
		// Only other modules have such funcs, as image/draw's Draw.
		return !strings.HasPrefix(from, module)
	case call == nil || x.isType(sel.X):
		return false
	case len(call.Args) != 1:
		return true // no Element method: a chart's axis takes two
	}
	return x.made(sel.X)
}

// made reports whether a listed constructor began e's chain.
func (x *index) made(e ast.Expr) bool {
	maker := x.maker(e)
	return maker != nil && slices.Contains(makers[x.packageOf(maker.X)], maker.Sel.Name)
}

// maker is the package's func that began e's chain.
func (x *index) maker(e ast.Expr) *ast.SelectorExpr {
	e = x.root(e)
	if id, ok := e.(*ast.Ident); ok && len(x.given[id.Obj]) == 1 {
		e = x.root(x.given[id.Obj][0])
	}
	if call, ok := e.(*ast.CallExpr); ok {
		sel, _ := bare(call.Fun).(*ast.SelectorExpr)
		return sel
	}
	return nil
}

// root drops a chain's methods and the passers around it.
func (x *index) root(e ast.Expr) ast.Expr {
	for {
		e = ast.Unparen(e)
		call, ok := e.(*ast.CallExpr)
		if !ok {
			return e
		}
		sel, ok := bare(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return e
		}
		from := x.packageOf(sel.X)
		switch {
		case from == "":
			e = sel.X
		case slices.Contains(passers[from], sel.Sel.Name) && len(call.Args) > 0:
			e = call.Args[0]
		default:
			return e
		}
	}
}

// isType tells the type in ui.Element.OnClick(e, fn).
func (x *index) isType(e ast.Expr) bool {
	switch e := bare(e).(type) {
	case *ast.StarExpr:
		return x.isType(e.X)
	case *ast.InterfaceType, *ast.StructType:
		return true
	case *ast.SelectorExpr:
		return x.packageOf(e.X) != ""
	case *ast.Ident:
		return e.Obj == nil && !x.values[e.Name] || e.Obj != nil && e.Obj.Kind == ast.Typ
	}
	return false
}

// packageOf is the path of the package e names.
func (x *index) packageOf(e ast.Expr) string {
	id, _ := e.(*ast.Ident)
	return x.pkgs[id]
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
