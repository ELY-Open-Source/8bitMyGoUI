package gallery

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRegistry(t *testing.T) {
	slugs, ids := map[string]bool{}, map[int]bool{}
	known := map[string]bool{}
	for _, c := range Categories {
		known[c.Key] = true
	}
	for _, e := range Entries() {
		if e.Name == "" || e.Zh == "" || e.Summary == "" || e.Demo == nil {
			t.Fatalf("entry %+v is incomplete", e)
		}
		if !known[e.Category] {
			t.Fatalf("%s: unknown category %q", e.Name, e.Category)
		}
		if (e.ID == 0) != (e.Category == "foundations") || e.ID < 0 || e.ID > 501 {
			t.Fatalf("%s: id %d in %s", e.Name, e.ID, e.Category)
		}
		if slugs[e.Slug()] || e.ID > 0 && ids[e.ID] {
			t.Fatalf("%s: duplicate slug or id", e.Slug())
		}
		slugs[e.Slug()], ids[e.ID] = true, true
		if !strings.HasPrefix(e.Code(), "func "+funcName(e.Demo)+"(") {
			t.Fatalf("%s: code snippet %q", e.Slug(), e.Code()[:min(40, len(e.Code()))])
		}
	}
}

// The parser is the reference for every snippet.
func TestCodeIsTheWholeFunc(t *testing.T) {
	want := map[string]string{}
	files, err := filepath.Glob("demos_*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := strings.ReplaceAll(string(b), "\r\n", "\n")
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil {
				want[fn.Name.Name] = src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset]
			}
		}
	}
	compared := 0
	for _, e := range Entries() {
		compared++
		if got := e.Code(); got != want[funcName(e.Demo)] {
			t.Errorf("%s: code %q, want %q", e.Slug(), got, want[funcName(e.Demo)])
		}
	}
	if compared == 0 {
		t.Fatal("no entry compared")
	}
}

// go/parser would bloat the wasm and startup.
func TestGalleryLinksNoParser(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	deps := strings.Fields(string(out))
	if !slices.Contains(deps, "go/scanner") {
		t.Fatalf("no dependency list: %d packages", len(deps))
	}
	if slices.Contains(deps, "go/parser") {
		t.Error("gallery links go/parser")
	}
}

// Every exported component has a demo; Bases are not components.
func TestEveryComponentHasADemo(t *testing.T) {
	var demos strings.Builder
	for _, e := range Entries() {
		demos.WriteString(e.Code())
	}
	found := 0
	for _, cat := range Categories[1:] {
		files, _ := filepath.Glob(filepath.Join("..", cat.Key, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			file, err := parser.ParseFile(token.NewFileSet(), f, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || !component(fn) {
					continue
				}
				found++
				call := regexp.MustCompile(`\b` + cat.Key + `\.` + fn.Name.Name + `\b`)
				if !call.MatchString(demos.String()) {
					t.Errorf("%s.%s has no demo", cat.Key, fn.Name.Name)
				}
			}
		}
	}
	// Each component entry demos one at least.
	if found < len(Entries())-count("foundations") {
		t.Fatalf("found only %d components", found)
	}
}

// component tells element makers and dialogs, which return nothing.
func component(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !fn.Name.IsExported() || strings.HasSuffix(fn.Name.Name, "Base") || fn.Type.Params.NumFields() == 0 {
		return false
	}
	// Without results, only canvas helpers are not components.
	if fn.Type.Results == nil {
		return !selects(fn.Type.Params.List[0].Type, "Canvas")
	}
	return selects(fn.Type.Results.List[0].Type, "Element")
}

func selects(e ast.Expr, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == name
}
