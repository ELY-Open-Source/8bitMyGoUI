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

// Funcs a component owns on every element it returns.
var owned = set("OnClick OnHover OnPress OnPointerMove ObserveInput Draw DrawOver")

// ownedHandlers counts calls; owned wants a maker's chain in sight.
func ownedHandlers(p goPackage) (seen int, faults []string) {
	x := newIndex(p)
	for _, f := range p.files {
		called, fields := map[ast.Expr]*ast.CallExpr{}, map[ast.Expr]bool{}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for _, to := range n.Lhs {
					fields[ast.Unparen(to)] = true
				}
			case *ast.CallExpr:
				seen++
				called[bare(n.Fun)] = n
				// pixel.Paint sets Draw on its second argument.
				sel, ok := bare(n.Fun).(*ast.SelectorExpr)
				if ok && sel.Sel.Name == "Paint" && x.packageOf(sel.X) == module+"pixel" && len(n.Args) > 1 && !x.made(n.Args[1]) {
					faults = append(faults, fmt.Sprintf("%s: Draw set on what no listed constructor made", at(sel.Sel)))
				}
			case *ast.SelectorExpr:
				if owned[n.Sel.Name] && !fields[n] && !x.allows(n, called[n]) {
					faults = append(faults, fmt.Sprintf("%s: %s set on what no listed constructor made", at(n.Sel), n.Sel.Name))
				}
			}
			return true
		})
	}
	return seen, faults
}

// Component packages set their own; there the review looks.
func TestNobodyChainsOwnedHandlers(t *testing.T) {
	docs, err := documents()
	if err != nil {
		t.Fatal(err)
	}
	sweep(t, ownedHandlers, func(path string) bool {
		top, _, _ := strings.Cut(path, "/")
		return top == "gallery" || top == "cmd" || top == "tools"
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
		one("chained", `input.Button("Save", save, o).OnClick(fn)`, "a.go:14: OnClick set on what no listed constructor made"),
		one("on a variable", "b := input.Toggle(on, o)\nb.OnPress(fn)", "a.go:15: OnPress set"),
		one("a shell", `pixel.Shell(ui.ButtonBase()).OnClick(fn); shell := pixel.Shell(ui.Box()); shell.Style(s.Width(9)).Draw(fn)`),
		one("a shell around a component", `pixel.Shell(input.Button("Save", save, o)).OnClick(fn)`, "OnClick set"),
		one("a shell around a variable", `el := ui.Box(); pixel.Shell(el).OnClick(fn)`),
		one("pixel's text", `pixel.Text("a", o).DrawOver(fn)`, "DrawOver set"),
		one("pixel's list", `pixel.List(xs, key, row).OnClick(fn)`, "OnClick set"),
		one("painted", `el := ui.Box(); pixel.Paint(k, el, fn, nil); pixel.Paint(k, pixel.Shell(ui.Row()), fn, nil)`),
		one("a component painted", `pixel.Paint(k, input.Button("Save", save, o), fn, nil)`, "a.go:14: Draw set"),
		one("painted, set twice", "el := ui.Box()\nel = input.Toggle(on, o)\npixel.Paint(k, el, fn, nil)", "a.go:16: Draw set"),
		one("a variable of the package", "}\n\nvar kept = ui.Box()\n\nfunc g() {\nkept.OnClick(fn)", "a.go:19: OnClick set"),
		one("a base", `input.SlideBase("a", v, o).Draw(fn)`, "Draw set"),
		{"in a test", "gallery/a_test.go", body("gallery", `input.Button("Save", save, o).OnClick(fn)`), []string{"OnClick set"}},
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
		{"chained in a snippet", fmt.Sprintf(snippet, ".OnClick(fn)"), "README.md:4: OnClick set"},
		{"chained in a program", fmt.Sprintf(whole, ".OnHover(fn)"), "README.md:7: OnHover set"},
		{"a program's variable", fmt.Sprintf(whole, "\n\nfunc f() { b.OnClick(fn) }"), "README.md:9: OnClick set"},
		{"chained in the second block", fmt.Sprintf(snippet, "") + fmt.Sprintf(snippet, ".OnClick(fn)"), "README.md:9: OnClick set"},
		{"a block without the library", fmt.Sprintf(snippet, "") + "```go\nx := 1\n```\n", ""},
		{"a snippet's variable", "```go\nel := ui.ButtonBase()\nel.OnClick(fn)\n```\n", ""},
		{"another snippet's variable", "```go\nel := ui.ButtonBase()\n```\n```go\nel.OnClick(fn)\n```\n", "README.md:5: OnClick set"},
		{"a variable named like a package", "```go\ninput.OnClick(fn)\n```\n", "README.md:2: OnClick set"},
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
