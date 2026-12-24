package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	uiPath    = "github.com/egoist/mygo/ui"
	stylePath = "github.com/egoist/mygo/style"
)

// Package ui's styled widgets, tints, easing and moving styles.
var bannedUI = set("Text Textf RichText Spans Button PrimaryButton SplitButton PrimarySplitButton Link MenuButton " +
	"PopoverMenuButton BackButton ForwardButton Toggle ToggleGroup Segmented Toolbar ToolbarOverflow Checkbox " +
	"CheckboxState CheckboxGroup Switch Radio Select SelectNamed MultiSelect Slider StepSlider RangeSlider Stepper " +
	"Rating TextInput TextInputBuffer TextArea TextAreaBuffer NumberInput DecimalInput OneTimeCodeInput SearchField " +
	"Combobox Autocomplete TokenField EditableText FindBar ShortcutRecorder Calendar RangeCalendar DateInput " +
	"DateRangeInput TimeInput ColorPicker ColorWell Table OutlineTable GridView Tree Accordion AccordionItem " +
	"Collapsible Form Field Fieldset Tabs Sidebar SidebarItem SidebarSection SidebarSectionWith Breadcrumbs Dialog " +
	"DialogFor AlertDialog Popover PreviewCard ToastViewport ProgressBar Spinner Meter Badge Image Icon Avatar " +
	"Divider Video GradientFill BorderGradient Stripes " +
	"Animate AnimateTo AnimateColorTo Spring Keyframes Loop LivePose LiveOpacity")

// Late bodies that only pixel may hand its settings to.
var wrappedUI = set("Show For Dynamic DynamicOn List Overlay PopoverBase DialogBase")

var bannedStyle = set("Background BorderColor BorderStyle BorderWidth Radius Shadow Opacity Blur Scale Rotate Enter Exit " +
	"Hover Pressed Focused FocusVisible FocusWithin GroupHover GroupPressed GroupFocusWithin Disabled Checked Invalid")

// Element and Context methods with MyGo's own look.
var bannedMethods = set("Tooltip TooltipTruncated Menu ContextMenu PopoverMenu PopoverMenuButton Toast ToastAction")

// Painter calls that no other type shares a name with.
var bannedPaints = set("ClipPath Decorate EffectBackdrop EffectColor EffectWords FillConicGradient FillGradient FillPath " +
	"FillPathConicGradient FillPathGradient FillPathRadialGradient FillRadialGradient FillRadialGradientRadii FillRadii " +
	"Glyphs GlyphShadow GlyphStroke Hole ImageRegion InsetShadow InsetShadowRadii ScrollbarThumb ScrollbarTrack " +
	"ShaderEffect ShaderFill ShaderInstances ShadowRadii StrokeDashed StrokePath StrokePathConicGradient " +
	"StrokePathGradient StrokePolyline TextColored TextSpans")

// The machine's clock, read outside the window's.
var bannedTime = set("Now Since Until")

var randomness = set("math/rand math/rand/v2 crypto/rand")

func bannedCalls(p goPackage) (seen int, faults []string) {
	p = p.code()
	x, pixel := newIndex(p), p.path == "pixel"
	fault := func(n ast.Node, format string, args ...any) {
		faults = append(faults, at(n)+": "+fmt.Sprintf(format, args...))
	}
	for _, f := range p.files {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectorExpr:
				name := n.Sel.Name
				switch x.packageOf(n.X) {
				case uiPath:
					if bannedUI[name] {
						fault(n, "banned ui.%s", name)
					}
					if wrappedUI[name] && !pixel {
						fault(n, "raw ui.%s loses the settings; use pixel.%s", name, name)
					}
				case stylePath:
					if bannedStyle[name] {
						fault(n, "banned style.%s", name)
					}
				case "time":
					if bannedTime[name] {
						fault(n, "time.%s skips the window's clock", name)
					}
				}
			case *ast.CallExpr:
				seen++
				sel, ok := bare(n.Fun).(*ast.SelectorExpr)
				if !ok {
					return true
				}
				name := sel.Sel.Name
				if path := x.packageOf(sel.X); path != "" {
					if randomness[path] && !strings.HasPrefix(name, "New") {
						fault(n, "rand.%s has no seed", name)
					}
					return true
				}
				// A row's Selected() asks; time.Time's After takes one.
				if bannedMethods[name] || bannedPaints[name] || name == "Selected" && len(n.Args) > 0 {
					fault(sel.Sel, "banned method %s", name)
				}
				if !pixel && (name == "RepaintAfter" || name == "After" && len(n.Args) == 2) {
					fault(sel.Sel, "%s outside pixel", name)
				}
			}
			return true
		})
		if !pixel {
			for _, id := range loosePainters(f.ast, x) {
				fault(id, "painter %s used outside k.Canvas; only pixel draws", id.Name)
			}
		}
	}
	return seen, faults
}

// loosePainters are *ui.Painter uses other than k.Canvas(p, …).
func loosePainters(f *ast.File, x *index) (loose []*ast.Ident) {
	painters, fine := map[*ast.Object]bool{}, map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			star, ok := n.Type.(*ast.StarExpr)
			if !ok {
				return true
			}
			if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Painter" && x.packageOf(sel.X) == uiPath {
				for _, id := range n.Names {
					painters[id.Obj], fine[id] = true, true
				}
			}
		case *ast.CallExpr:
			if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Canvas" {
				for _, a := range n.Args {
					if id, ok := a.(*ast.Ident); ok {
						fine[id] = true
					}
				}
			}
		}
		return true
	})
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Obj != nil && painters[id.Obj] && !fine[id] {
			loose = append(loose, id)
		}
		return true
	})
	return loose
}

// cmd/web drives a Tester and builds no views.
func TestNoBannedCalls(t *testing.T) {
	sweep(t, bannedCalls, func(path string) bool { return shipped(path) && path != "cmd/web" })
}

const imports = `import (
	"math/rand/v2"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)
`

func body(pkg, src string) string {
	return "package " + pkg + "\n" + imports + "func f() {\n" + src + "\n}"
}

func TestBannedCallCases(t *testing.T) {
	bad := func(name, src string, want ...string) ruleCase {
		return ruleCase{name, "input/a.go", body("input", src), want}
	}
	inPixel := func(name, src string, want ...string) ruleCase {
		return ruleCase{name, "pixel/a.go", body("pixel", src), want}
	}
	cases := []ruleCase{
		bad("a generic call with its types", `ui.Show[bool](on, a)`, "raw ui.Show"),
		bad("a func handed on", `show := ui.Dialog; show(open, a)`, "banned ui.Dialog"),
		bad("a type", `use(ui.Stripes{Width: 2})`, "banned ui.Stripes"),
		{"another import name", "input/a.go", "package input\nimport st \"" + stylePath + "\"\nvar a = st.Shadow(1)", []string{"banned style.Shadow"}},
		bad("Selected with a value", `el.Selected(on)`, "banned method Selected"),
		bad("Selected with its type", `el.Selected[bool](on)`, "banned method Selected"),
		bad("a row asking", `use(r.Selected())`),
		bad("a window timer", `c.After(time.Second, fn)`, "After outside pixel"),
		bad("a window timer, unnamed", `ui.Current().After(time.Second, fn)`, "After outside pixel"),
		bad("comparing times", `use(now.After(end))`),
		bad("a repaint timer", `g.RepaintAfter(time.Second)`, "RepaintAfter outside pixel"),
		bad("the machine's clock", `use(time.Now(), time.Since(at), time.Until(at))`, "time.Now", "time.Since", "time.Until"),
		bad("unseeded", `use(rand.IntN(6))`, "rand.IntN has no seed"),
		bad("seeded", `r := rand.New(rand.NewPCG(1, 2)); use(r.IntN(6))`),
		bad("painting", `el.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, c, 0) })`, "painter p used outside k.Canvas"),
		bad("a painter kept", `el.Draw(func(p *ui.Painter, r ui.Rect) { mine = p })`, "painter p used outside k.Canvas"),
		bad("the canvas", `el.Draw(func(p *ui.Painter, r ui.Rect) { g := k.Canvas(p, r); g.Rect(0, 0, g.W, g.H, 1) })`),
		bad("allowed", `ui.ButtonBase(); ui.Split(size, a, b).Gap(2); ui.AttachTo(el, fn); el.OnShortcut(0, 1, fn); el.AutoFocus();
			ui.Shortcut(0, 1, fn); pixel.Show(on, a); overlay.Tooltip("Tip", o, fn); s.Dynamic(v); s.Padding(k.D(2)); el.Blur(); el.Checked(on)`),
		inPixel("pixel wraps", `ui.Show(on, a); ui.DialogBase(open, fn); c.After(d, fn); p.RepaintAfter(d); p.Fill(r, c, 0)`),
		inPixel("pixel keeps the look", `ui.Text("a"); s.Shadow(1); g.p.FillPath(a, c)`, "banned ui.Text", "banned style.Shadow", "banned method FillPath"),
	}
	for _, name := range slices.Sorted(maps.Keys(bannedUI)) {
		cases = append(cases, bad("ui."+name, "ui."+name+"(a)", "banned ui."+name))
	}
	for _, name := range slices.Sorted(maps.Keys(wrappedUI)) {
		cases = append(cases, bad("ui."+name, "ui."+name+"(a)", "raw ui."+name+" loses the settings"))
	}
	for _, name := range slices.Sorted(maps.Keys(bannedStyle)) {
		cases = append(cases, bad("style."+name, "el.Style(s."+name+"(a))", "banned style."+name))
	}
	methods := maps.Clone(bannedMethods)
	maps.Copy(methods, bannedPaints)
	for _, name := range slices.Sorted(maps.Keys(methods)) {
		cases = append(cases, bad("method "+name, "el.Style(a)."+name+"(a)", "banned method "+name))
	}
	runCases(t, bannedCalls, cases)
}

// TestBannedNamesExist catches a ban MyGo renamed out of reach.
func TestBannedNamesExist(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "github.com/egoist/mygo").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := strings.TrimSpace(string(out))
	uiFuncs, uiMethods := exported(t, filepath.Join(dir, "ui"))
	styleFuncs, _ := exported(t, filepath.Join(dir, "style"))
	for _, c := range []struct {
		what         string
		names, there map[string]bool
	}{
		{"ui", bannedUI, uiFuncs}, {"ui", wrappedUI, uiFuncs}, {"style", bannedStyle, styleFuncs},
		{"method", bannedMethods, uiMethods}, {"method", bannedPaints, uiMethods},
		{"method", set("Selected After RepaintAfter Gap"), uiMethods}, {"method", owned, uiMethods},
		{"ui", splits, uiFuncs},
	} {
		for name := range c.names {
			if !c.there[name] {
				t.Errorf("MyGo has no %s %s; the ban matches nothing", c.what, name)
			}
		}
	}
}

// exported are a folder's names, methods apart.
func exported(t *testing.T, dir string) (names, methods map[string]bool) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	names, methods = map[string]bool{}, map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil {
					methods[d.Name.Name] = true
				} else {
					names[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					if ts, ok := sp.(*ast.TypeSpec); ok {
						names[ts.Name.Name] = true
					}
				}
			}
		}
	}
	return names, methods
}

var splits = set("Split SplitVertical SplitPercent SplitVerticalPercent")

// splitsSetGap wants Gap on each split or its variable.
func splitsSetGap(p goPackage) (seen int, faults []string) {
	p = p.code()
	x := newIndex(p)
	spaced := map[ast.Expr]bool{}
	var found []ast.Expr
	for _, f := range p.files {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := bare(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch path := x.packageOf(sel.X); {
			case path == uiPath && splits[sel.Sel.Name]:
				found = append(found, sel)
			case path == "" && sel.Sel.Name == "Gap":
				if split := x.maker(sel.X); split != nil {
					spaced[split] = true
				}
			}
			return true
		})
	}
	for _, split := range found {
		if !spaced[split] {
			faults = append(faults, at(split)+": a split without Gap; MyGo draws its line")
		}
	}
	return len(found), faults
}

// TestSplitsSetGap wants a split somewhere, not in every package.
func TestSplitsSetGap(t *testing.T) {
	all, err := packages()
	if err != nil {
		t.Fatal(err)
	}
	total, faults := 0, map[string][]string{}
	for _, p := range all {
		seen, found := splitsSetGap(p)
		total, faults[p.path] = total+seen, found
	}
	each(t, all, pathOf, func(t *testing.T, p goPackage) {
		for _, f := range faults[p.path] {
			t.Error(f)
		}
	})
	if total == 0 {
		t.Error("no ui.Split in the module: the check matched nothing")
	}
}

func TestSplitCases(t *testing.T) {
	one := func(name, src string, want ...string) ruleCase {
		return ruleCase{name, "layout/a.go", body("layout", src), want}
	}
	runCases(t, splitsSetGap, []ruleCase{
		one("chained", `ui.Split(size, a, b).Second().Gap(k.D(6)).Label("Files")`),
		one("on its variable", `sp := ui.SplitVertical(size, a, b); if o.Wide { sp.Gap(k.D(6)) }`),
		one("none", `ui.Split(size, a, b).Label("Files")`, "a.go:14: a split without Gap"),
		one("the style's gap", `ui.SplitPercent(size, a, b).Style(s.Gap(6))`, "without Gap"),
		one("another's gap", `ui.SplitVerticalPercent(size, a, b); sp := ui.Split(size, a, b); sp.Gap(6)`, "without Gap"),
	})
}
