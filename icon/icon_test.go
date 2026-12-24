package icon_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type decl struct {
	file string
	expr ast.Expr
}

var upper = regexp.MustCompile(`([a-z])([A-Z])`)

func kebab(s string) string { return strings.ToLower(upper.ReplaceAllString(s, "$1-$2")) }

// decls maps each icon's kebab name to its source.
func decls(t *testing.T) map[string]decl {
	files, _ := filepath.Glob("*.go")
	out := map[string]decl{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "icon.go" {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, sp := range g.Specs {
					v := sp.(*ast.ValueSpec)
					for i, n := range v.Names {
						out[kebab(n.Name)] = decl{f, v.Values[i]}
					}
				}
			}
		}
	}
	return out
}

// build rebuilds an icon from its declared art.
func build(t *testing.T, ds map[string]decl, name string) *pixel.Sprite {
	call, ok := ds[name].expr.(*ast.CallExpr)
	if !ok {
		t.Fatalf("%s is not a sprite call", name)
	}
	sel := call.Fun.(*ast.SelectorExpr)
	switch sel.Sel.Name {
	case "MustSprite":
		art, err := strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
		if err != nil {
			t.Fatal(err)
		}
		return pixel.MustSprite(art)
	case "Mirror":
		return build(t, ds, kebab(sel.X.(*ast.Ident).Name)).Mirror()
	}
	t.Fatalf("%s built by %s", name, sel.Sel.Name)
	return nil
}

// renderer draws icons in one window, as 144 slots each.
func renderer(t *testing.T) func(sp *pixel.Sprite, ink pixel.Slot) string {
	type shown struct {
		sp  *pixel.Sprite
		ink pixel.Slot
	}
	now := ui.NewSignal(shown{icon.All[0].Sprite, pixel.Ink})
	w := uitest.Open(t, 24, 24, uitest.Options{Palette: pixel.SummerDay}, func() {
		k := pixel.K()
		el := ui.Box().Style(style.Size(24, 24)).Draw(func(p *ui.Painter, r ui.Rect) {
			k.Canvas(p, r).Sprite(0, 0, now.Peek().sp, 0, now.Peek().ink, 1)
		})
		k.Follow(el, func() { now.Get() })
	})
	return func(sp *pixel.Sprite, ink pixel.Slot) string {
		uitest.Set(w, now, shown{sp, ink})
		d, slots := w.Dots(), make([]byte, 0, 144)
		for y := range 12 {
			for x := range 12 {
				slots = append(slots, byte(d.At(x, y)))
			}
		}
		return string(slots)
	}
}

func TestEveryIconIsListedWithItsArt(t *testing.T) {
	ds, render := decls(t), renderer(t)
	listed := map[string]bool{}
	for _, n := range icon.All {
		if listed[n.Name] {
			t.Errorf("icon %q listed twice", n.Name)
		}
		listed[n.Name] = true
		if _, ok := ds[n.Name]; !ok {
			t.Fatalf("listed icon %q has no declaration", n.Name)
		}
		if render(n.Sprite, pixel.Magic) != render(build(t, ds, n.Name), pixel.Magic) {
			t.Errorf("icon %q is bound to another icon's art", n.Name)
		}
	}
	for name := range ds {
		if !listed[name] {
			t.Errorf("icon %q missing from All", name)
		}
	}
	if len(icon.All) < 100 {
		t.Fatalf("%d icons, want at least 100", len(icon.All))
	}
}

func TestOneBitIconsTakeTheInk(t *testing.T) {
	ds, render := decls(t), renderer(t)
	for _, n := range icon.All {
		if ds[n.Name].file == "items.go" {
			continue
		}
		dots := render(n.Sprite, pixel.Magic)
		drawn := strings.Count(dots, string([]byte{byte(pixel.Magic)}))
		if drawn+strings.Count(dots, string([]byte{byte(pixel.Back)})) != len(dots) {
			t.Fatalf("%s draws a color other than the ink", n.Name)
		}
		if drawn == 0 {
			t.Fatalf("%s draws nothing in the ink", n.Name)
		}
	}
}

func TestIconsAreDistinctTwelveByTwelve(t *testing.T) {
	seen, render := map[string]string{}, renderer(t)
	for _, n := range icon.All {
		if n.Sprite.W != 12 || n.Sprite.H != 12 || n.Sprite.Frames() != 1 {
			t.Fatalf("%s is %d×%d with %d frames", n.Name, n.Sprite.W, n.Sprite.H, n.Sprite.Frames())
		}
		dots := render(n.Sprite, pixel.Ink)
		if strings.Count(dots, string([]byte{byte(pixel.Back)})) == len(dots) {
			t.Fatalf("%s draws nothing", n.Name)
		}
		if other, ok := seen[dots]; ok {
			t.Fatalf("%s and %s are the same picture", n.Name, other)
		}
		seen[dots] = n.Name
	}
}

func TestItemsAreOutlined(t *testing.T) {
	seen := 0
	for name, d := range decls(t) {
		if d.file != "items.go" {
			continue
		}
		seen++
		art, _ := strconv.Unquote(d.expr.(*ast.CallExpr).Args[0].(*ast.BasicLit).Value)
		var rows []string
		for _, r := range strings.Split(strings.TrimSpace(art), "\n") {
			rows = append(rows, strings.TrimSpace(r))
		}
		for y, row := range rows {
			for x := range len(row) {
				if strings.IndexByte(".e#", row[x]) >= 0 {
					continue
				}
				for _, n := range [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}} {
					if n[0] < 0 || n[1] < 0 || n[0] >= len(row) || n[1] >= len(rows) || rows[n[1]][n[0]] == '.' {
						t.Fatalf("%s: dot %d,%d touches the outside without an Edge outline", name, x, y)
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("items.go: the check matched nothing")
	}
}
