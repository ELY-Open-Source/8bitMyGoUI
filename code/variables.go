package code

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Var is a name, type and value; structs have fields.
type Var struct {
	// ID is unique in the tree and lasts.
	ID, Name, Type, Value string
	Fields                []Var
}

type VariablesOptions struct {
	// Width is in dots; zero means 200.
	Width int
	// OnToggle hears a branch the user opens or closes.
	OnToggle func(id string, open bool)
}

// Variables lists names, types and values; fields open below.
func Variables[V ui.ListValue[Var]](text string, vars V, selected *ui.Signal[string], o VariablesOptions) ui.Element {
	need("Variables", text, "vars", vars)
	need("Variables", text, "selected signal", selected)
	read := list[Var](vars)
	roots := ui.NewMemoFunc(func() []data.TreeNode { return nodes(read()) }, nil)
	return data.Tree(text, roots, selected, data.TreeOptions{Width: pixel.Or("Variables Width", o.Width, 200), OnToggle: o.OnToggle})
}

// nodes are vars as tree nodes, values colored by kind.
func nodes(vars []Var) []data.TreeNode {
	var out []data.TreeNode
	for _, v := range vars {
		out = append(out, data.TreeNode{ID: v.ID, Label: v.Name + ": " + v.Type, Value: v.Value, Slot: kind(v), Children: nodes(v.Fields)})
	}
	return out
}

// kind is a value's slot, read from its type.
func kind(v Var) pixel.Slot {
	t := v.Type
	switch {
	case v.Value == "nil":
		return pixel.Faint
	case t == "string":
		return pixel.Good
	case t == "bool":
		return pixel.Info
	case t == "byte" || t == "rune" || strings.HasPrefix(t, "int") || strings.HasPrefix(t, "uint") || strings.HasPrefix(t, "float") || strings.HasPrefix(t, "complex"):
		return pixel.Warn
	}
	return pixel.Faint
}
