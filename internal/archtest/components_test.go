package archtest

import (
	"fmt"
	"go/ast"
	"strings"
	"testing"
)

// isComponent knows a component by what it returns or takes.
func isComponent(fn *ast.FuncDecl) bool {
	// Undrawn bases, as MyGo's own, are parts, not components.
	if fn.Recv != nil || !fn.Name.IsExported() || strings.HasSuffix(fn.Name.Name, "Base") {
		return false
	}
	options := false
	for _, p := range fn.Type.Params.List {
		name := typeName(p.Type)
		// Helpers drawing on a canvas make no element.
		if name == "Canvas" {
			return false
		}
		options = options || strings.HasSuffix(name, "Options") || name == "Context"
	}
	// A dialog returns nothing.
	r := fn.Type.Results
	if options || r == nil {
		return true
	}
	first := typeName(r.List[0].Type)
	return strings.HasSuffix(first, "Element") || strings.HasSuffix(first, "Result")
}

// componentShape holds AGENTS.md's "Component rules", one per file.
func componentShape(p goPackage) (seen int, faults []string) {
	for _, f := range p.code().files {
		var found []string
		for _, d := range f.ast.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || !isComponent(fn) {
				continue
			}
			seen++
			fault := func(format string, args ...any) {
				faults = append(faults, fmt.Sprintf("%s: %s ", at(fn), fn.Name.Name)+fmt.Sprintf(format, args...))
			}
			if found = append(found, fn.Name.Name); len(found) > 1 {
				fault("shares its file: %v; one component per file", found)
			}
			options := false
			for _, p := range fn.Type.Params.List {
				name := typeName(p.Type)
				options = options || name == fn.Name.Name+"Options"
				if name == "Context" {
					fault("takes a *ui.Context; use ui.Current()")
				}
			}
			if !options {
				fault("takes no %sOptions", fn.Name.Name)
			}
			if fn.Type.Results == nil {
				continue
			}
			for _, r := range fn.Type.Results.List {
				if name := typeName(r.Type); !strings.HasSuffix(name, "Element") {
					fault("returns %s; return elements only", name)
				}
			}
		}
	}
	return seen, faults
}

func TestComponentsTakeTheirOptions(t *testing.T) {
	sweep(t, componentShape, func(path string) bool {
		tier, ok := tiers[path]
		return ok && tier >= 2 && tier <= 6
	})
}

func TestComponentCases(t *testing.T) {
	one := func(name, src string, want ...string) ruleCase {
		return ruleCase{name, "input/a.go", "package input\n" + imports + src, want}
	}
	runCases(t, componentShape, []ruleCase{
		one("plain", `func Button(text string, onClick func(), o ButtonOptions) ui.Element { return el }`),
		one("with type parameters", `func List[T any, K comparable](items []T, key func(T) K, o ListOptions[K]) *ui.ListElement[T, K] { return l }`),
		one("a dialog", `func Dialog(open *ui.Signal[bool], o DialogOptions, content func()) {}`),
		one("root and field", `func Search(o SearchOptions) (root, field ui.Element) { return a, b }`),
		one("helpers", `func SlideBase(v int) ui.Element { return el }
func DrawSlot(g pixel.Canvas, it Item, o SlotOptions) {}
func Sprite(name string) *pixel.Sprite { return nil }
func (a *app) View(c int) ui.Element { return el }
func row(o RowOptions) ui.Element { return el }`),
		one("a helper without a result", `func Reset() {}`, "Reset takes no ResetOptions"),
		one("no options", `func Button(text string) ui.Element { return el }`, "Button takes no ButtonOptions"),
		one("generic, no options", `func List[T any](items []T) *ui.ListElement[T, int] { return l }`, "List takes no ListOptions"),
		one("generic, another's options", `func List[K comparable](o TableOptions[K]) ui.Element { return el }`, "List takes no ListOptions"),
		one("a dialog, no options", `func Dialog(open *ui.Signal[bool], content func()) {}`, "Dialog takes no DialogOptions"),
		one("the old context", `func Button(c *ui.Context, text string, o ButtonOptions) ui.Element { return el }`, "Button takes a *ui.Context"),
		one("a result to poll", `func Button(text string, o ButtonOptions) ButtonResult { return r }`, "Button returns ButtonResult"),
		one("a bool to poll", `func Button(text string, o ButtonOptions) (ui.Element, bool) { return el, false }`, "Button returns bool"),
		one("two in a file", `func Button(o ButtonOptions) ui.Element { return el }
func Toggle[T any](o ToggleOptions[T]) ui.Element { return el }`, "Toggle shares its file: [Button Toggle]"),
	})
}
