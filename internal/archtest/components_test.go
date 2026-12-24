package archtest

import (
	"fmt"
	"go/ast"
	"maps"
	"slices"
	"strings"
	"testing"
)

// isPart knows undrawn bases and helpers drawing on a canvas.
func isPart(fn *ast.FuncDecl) bool {
	return strings.HasSuffix(fn.Name.Name, "Base") ||
		slices.ContainsFunc(fn.Type.Params.List, func(p *ast.Field) bool { return typeName(p.Type) == "Canvas" })
}

// isComponent knows a component by what it returns or takes.
func isComponent(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !fn.Name.IsExported() || isPart(fn) {
		return false
	}
	options := false
	for _, p := range fn.Type.Params.List {
		name := typeName(p.Type)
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

// optionTypes are the Options types the package declares.
func optionTypes(p goPackage) map[string]*ast.TypeSpec {
	out := map[string]*ast.TypeSpec{}
	for _, f := range p.files {
		for _, d := range f.ast.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, sp := range g.Specs {
				if ts, ok := sp.(*ast.TypeSpec); ok && strings.HasSuffix(ts.Name.Name, "Options") {
					out[ts.Name.Name] = ts
				}
			}
		}
	}
	return out
}

// componentShape holds AGENTS.md's "Component rules", one per file.
func componentShape(p goPackage) (seen int, faults []string) {
	p = p.code()
	declared := optionTypes(p)
	// owned are Options types that a component or part takes.
	owned := map[string]bool{}
	for _, f := range p.files {
		var found []string
		for _, d := range f.ast.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Recv == nil && isPart(fn) {
				for _, p := range fn.Type.Params.List {
					owned[typeName(p.Type)] = true
				}
			}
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
			want, options := fn.Name.Name+"Options", false
			owned[want] = true
			for _, p := range fn.Type.Params.List {
				name := typeName(p.Type)
				options = options || name == want
				if name == "Context" {
					fault("takes a *ui.Context; use ui.Current()")
				}
				if name != want && (strings.HasSuffix(name, "Options") || strings.HasSuffix(name, "Opts")) {
					fault("takes %s; its own are %s", name, want)
				}
			}
			if declared[want] != nil && !options {
				fault("takes no %s", want)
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
	for _, name := range slices.Sorted(maps.Keys(declared)) {
		if ts := declared[name]; ts.Name.IsExported() && !owned[name] {
			faults = append(faults, fmt.Sprintf("%s: %s belongs to no component", at(ts), name))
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
		one("plain", `type ButtonOptions struct{}
func Button(text string, onClick func(), o ButtonOptions) ui.Element { return el }`),
		one("with type parameters", `type ListOptions[K comparable] struct{}
func List[T any, K comparable](items []T, key func(T) K, o ListOptions[K]) *ui.ListElement[T, K] { return l }`),
		one("a dialog", `func Dialog(open *ui.Signal[bool], o DialogOptions, content func()) {}`),
		one("root and field", `func Search(o SearchOptions) (root, field ui.Element) { return a, b }`),
		one("helpers", `func SlideBase(v int) ui.Element { return el }
func DrawSlot(g pixel.Canvas, it Item, o SlotOptions) {}
func Sprite(name string) *pixel.Sprite { return nil }
func (a *app) View(c int) ui.Element { return el }
func row(o RowOptions) ui.Element { return el }`),
		one("a helper without a result", `func Reset() {}`),
		one("no options to take", `func Button(text string) ui.Element { return el }`),
		one("generic, no options to take", `func List[T any](items []T) *ui.ListElement[T, int] { return l }`),
		one("a dialog, no options to take", `func Dialog(open *ui.Signal[bool], content func()) {}`),
		one("parts with options", `type SlotOptions struct{}
type SlideOptions struct{}
func SlideBase(v int, o SlideOptions) ui.Element { return el }
func DrawSlot(g pixel.Canvas, it Item, o SlotOptions) {}`),
		one("options of their own, unexported", `type rowOptions struct{}
func row(o rowOptions) ui.Element { return el }`),
		one("options of nobody", `type ButtonsOptions struct{}
func Button(text string) ui.Element { return el }`, "ButtonsOptions belongs to no component"),
		one("options of an unexported func", `type RowOptions struct{}
func row(o RowOptions) ui.Element { return el }`, "RowOptions belongs to no component"),
		one("options of a method", `type RowOptions struct{}
func (l list) Row(o RowOptions) ui.Element { return el }`, "RowOptions belongs to no component"),
		one("options misnamed", `type ButtonOpts struct{}
func Button(o ButtonOpts) ui.Element { return el }`, "Button takes ButtonOpts; its own are ButtonOptions"),
		one("options of another package", `func Button(o pixel.TextOptions) ui.Element { return el }`, "Button takes TextOptions"),
		one("its own options and another's", `func Button(o ButtonOptions, t pixel.TextOptions) ui.Element { return el }`, "Button takes TextOptions"),
		one("options left out", `type ButtonOptions struct{}
func Button(text string) ui.Element { return el }`, "Button takes no ButtonOptions"),
		one("options in a group left out", `type (
	side int
	ButtonOptions struct{}
)
func Button(text string) ui.Element { return el }`, "Button takes no ButtonOptions"),
		one("generic, options left out", `type ListOptions[K comparable] struct{}
func List[T any](items []T) *ui.ListElement[T, int] { return l }`, "List takes no ListOptions"),
		one("generic, another's options", `type ListOptions[K comparable] struct{}
type TableOptions[K comparable] struct{}
func List[K comparable](o TableOptions[K]) ui.Element { return el }`,
			"List takes TableOptions", "List takes no ListOptions", "TableOptions belongs to no component"),
		one("a dialog, options left out", `type DialogOptions struct{}
func Dialog(open *ui.Signal[bool], content func()) {}`, "Dialog takes no DialogOptions"),
		one("no options, the old context", `func Button(c *ui.Context, text string) ui.Element { return el }`, "Button takes a *ui.Context"),
		one("no options, two in a file", `func Button(text string) ui.Element { return el }
func Toggle(text string) ui.Element { return el }`, "Toggle shares its file: [Button Toggle]"),
		one("the old context", `func Button(c *ui.Context, text string, o ButtonOptions) ui.Element { return el }`, "Button takes a *ui.Context"),
		one("a result to poll", `func Button(text string, o ButtonOptions) ButtonResult { return r }`, "Button returns ButtonResult"),
		one("a bool to poll", `func Button(text string, o ButtonOptions) (ui.Element, bool) { return el, false }`, "Button returns bool"),
		one("two in a file", `func Button(o ButtonOptions) ui.Element { return el }
func Toggle[T any](o ToggleOptions[T]) ui.Element { return el }`, "Toggle shares its file: [Button Toggle]"),
	})
}

func TestOptionsOfAnotherFileCount(t *testing.T) {
	comp, err := parse("input/a.go", "package input\n"+imports+"func Button(text string) ui.Element { return el }")
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]int{"input/b.go": 1, "input/b_test.go": 0} {
		options, err := parse(file, "package input\ntype ButtonOptions struct{}")
		if err != nil {
			t.Fatal(err)
		}
		if _, got := componentShape(goPackage{path: "input", files: []goFile{comp, options}}); len(got) != want {
			t.Errorf("options in %s: got faults %q, want %d", file, got, want)
		}
	}
}
