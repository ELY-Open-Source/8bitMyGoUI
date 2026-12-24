package archtest

import (
	"cmp"
	"fmt"
	"go/ast"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// Handlers a component owns on every element it returns.
var owned = set("OnClick OnHover OnPress")

// ownedHandlers counts library calls and finds handlers chained on them.
func ownedHandlers(p goPackage) (seen int, faults []string) {
	p = p.code()
	x := newIndex(p)
	for _, f := range p.files {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if library(x.packageOf(sel.X)) {
				seen++
			}
			if !owned[sel.Sel.Name] {
				return true
			}
			for _, from := range x.origins(sel.X) {
				if fun := bare(from.Fun).(*ast.SelectorExpr); library(x.packageOf(fun.X)) {
					faults = append(faults, fmt.Sprintf("%s: %s replaces the one %s.%s owns",
						at(sel.Sel), sel.Sel.Name, path.Base(x.packageOf(fun.X)), fun.Sel.Name))
				}
			}
			return true
		})
	}
	return seen, faults
}

// library tells the module's packages below the gallery.
func library(importPath string) bool {
	name, ours := strings.CutPrefix(importPath, module)
	tier, ok := tiers[name]
	return ours && ok && tier < tiers["gallery"]
}

// Examples need a tier too, so they land here.
func TestNobodyChainsOwnedHandlers(t *testing.T) {
	docs, err := documents()
	if err != nil {
		t.Fatal(err)
	}
	sweep(t, ownedHandlers, func(path string) bool {
		return shipped(path) && !strings.HasPrefix(path, "cmd/") && tiers[path] >= tiers["gallery"]
	}, docs)
}

// documents are the Go blocks of the README and docs.
func documents() (goPackage, error) {
	docs := goPackage{path: "docs"}
	read := func(file string) error {
		src, err := os.ReadFile(filepath.Join("../..", file))
		if err != nil {
			return err
		}
		blocks, err := goBlocks(filepath.ToSlash(file), string(src))
		docs.files = append(docs.files, blocks...)
		return err
	}
	if err := read("README.md"); err != nil {
		return docs, err
	}
	err := fs.WalkDir(os.DirFS("../.."), "docs", func(p string, d fs.DirEntry, err error) error {
		// The PRD is not committed.
		if err != nil || p == "docs/prd" {
			return cmp.Or(err, fs.SkipDir)
		}
		if d.IsDir() || path.Ext(p) != ".md" {
			return nil
		}
		return read(p)
	})
	return docs, err
}

// goBlocks parses a document's Go blocks, keeping their line numbers.
func goBlocks(file, src string) (out []goFile, err error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	for next := 0; ; {
		i := strings.Index(src[next:], "```go\n")
		if i < 0 {
			return out, nil
		}
		start := next + i + len("```go\n")
		n := strings.Index(src[start:], "```")
		if n < 0 {
			return nil, fmt.Errorf("%s: a Go block without an end", file)
		}
		block, above := src[start:start+n], strings.Repeat("\n", strings.Count(src[:start], "\n"))
		if !strings.HasPrefix(block, "package ") {
			// A snippet is a func's body.
			above, block = "package docs; func _() {"+above, block+"}"
		}
		f, err := parse(file, above+block)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
		next = start + n + len("```")
	}
}

func TestOwnedHandlerCases(t *testing.T) {
	one := func(name, src string, want ...string) ruleCase {
		return ruleCase{name, "gallery/a.go", body("gallery", src), want}
	}
	runCases(t, ownedHandlers, []ruleCase{
		one("handed in", `input.Button("Save", save, input.ButtonOptions{}).Style(s.Width(9)).OnFocus(fn)`),
		one("MyGo's own element", `ui.ButtonBase().OnClick(fn); b := ui.Box(); b.OnHover(fn)`),
		one("around a library element", `ui.Box().Children(func() { input.Button("Save", save, o) }).OnClick(fn)`),
		one("an element pixel only passes on", `pixel.Shell(ui.ButtonBase()).OnClick(fn)`),
		one("a variable named like a package", `ui := input.Knob; ui.OnClick(fn)`),
		one("chained", `input.Button("Save", save, o).OnClick(fn)`, "a.go:14: OnClick replaces the one input.Button owns"),
		one("further down", `(input.List[int](xs, o)).Style(s.Width(9)).Label("a").OnHover(fn)`, "OnHover replaces the one input.List owns"),
		one("on a variable", "b := input.Toggle(on, o)\nb.OnPress(fn)", "a.go:15: OnPress replaces the one input.Toggle owns"),
		one("on a second result", `_, field := input.Search(o); field.OnClick(fn)`, "input.Search"),
		one("assigned later", `var b ui.Element; b = input.Toggle(on, o); b.OnClick(fn)`, "input.Toggle"),
		one("on a field", `d.save = input.Button("Save", save, o); d.save.OnClick(fn)`, "input.Button"),
		one("on a literal's field", `d := demo{save: input.Button("Save", save, o)}; d.save.OnClick(fn)`, "input.Button"),
		one("through a closure", `make := func() ui.Element { return input.Button("Save", save, o) }; make().OnClick(fn)`, "input.Button"),
		one("through a wrapped shell", `pixel.Shell(input.Button("Save", save, o)).OnClick(fn)`, "input.Button"),
		one("handed on", `el := input.Button("Save", save, o); use(el.OnClick)`, "input.Button"),
		{"through a helper", "gallery/a.go", "package gallery\n" + imports + `func save() ui.Element { return input.Button("Save", nil, o).Label("a") }
func (d *demo) row() ui.Element { return save() }
func f(d *demo) { save().OnClick(fn); d.row().OnHover(fn) }`, []string{"OnClick replaces", "OnHover replaces"}},
	})
}

func TestDocumentCases(t *testing.T) {
	grades := func(src string) []string {
		t.Helper()
		files, err := goBlocks("README.md", src)
		if err != nil {
			t.Fatal(err)
		}
		return grade(ownedHandlers, goPackage{path: "docs", files: files})
	}
	const snippet = "# Title\n\n```go\ninput.Button(\"Save\", save, o)%s\n```\n"
	whole := "\n```go\npackage main\n\nimport \"" + module + "input\"\n\nvar b = input.Toggle(on, o)%s\n```\n"
	for _, c := range []struct{ name, src, want string }{
		{"snippet", fmt.Sprintf(snippet, ""), ""},
		{"program", fmt.Sprintf(whole, ""), ""},
		{"chained in a snippet", fmt.Sprintf(snippet, ".OnClick(fn)"), "README.md:4: OnClick replaces"},
		{"chained in a program", fmt.Sprintf(whole, ".OnHover(fn)"), "README.md:7: OnHover replaces"},
		{"no Go", "```sh\ngo test ./...\n```\n", "matched nothing"},
	} {
		got := strings.Join(grades(c.src), "\n")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	for _, src := range []string{"```go\nx := 1\n", "```go\nx := (\n```\n"} {
		if _, err := goBlocks("README.md", src); err == nil {
			t.Errorf("no error for %q", src)
		}
	}
}
