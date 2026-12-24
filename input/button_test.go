package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// inRow leaves room for the focus mark around a button.
func inRow(build func()) func() {
	return func() { ui.Row().Style(s.Padding(40), s.Gap(40)).Children(build) }
}

// focused asks for label's own focus, not its parent's.
func focused(t *testing.T, w *uitest.Window, label string) bool {
	t.Helper()
	a, ok := w.AccessNamed(label)
	if !ok {
		t.Fatalf("no %q to read", label)
	}
	return a.Focused
}

func TestButtonClicksKeysLoadingAndSizes(t *testing.T) {
	clicks, loading, off := 0, ui.NewSignal(false), ui.NewSignal(false)
	w := uitest.Open(t, 500, 200, uitest.Options{}, inRow(func() {
		input.Button("GO", func() { clicks++ }, input.ButtonOptions{Variant: pixel.Fixed(input.Primary), Loading: loading.Get}).Disabled(off)
		input.Button("S", none, input.ButtonOptions{Size: input.Small})
		input.Button("L", none, input.ButtonOptions{Size: input.Large})
	}))
	w.Click("GO")
	if clicks != 1 {
		t.Fatalf("one click ran the action %d times", clicks)
	}
	w.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatalf("click and Enter ran the action %d times", clicks)
	}
	x, y, wide, high := w.Box("GO")
	if w.Dots().Count(x, y, wide, high, pixel.Accent) == 0 {
		t.Error("a primary button has no Accent face")
	}
	if _, _, sw, sh := w.Box("S"); sw != pixel.Measure("S")+8 || sh != pixel.LineHeight {
		t.Errorf("small is %d×%d dots", sw, sh)
	}
	if _, _, lw, lh := w.Box("L"); lw != 2*pixel.Measure("L")+24 || lh != 2*pixel.LineHeight+4 {
		t.Errorf("large is %d×%d dots", lw, lh)
	}
	p := middle(w.Find("GO"))
	top := func() pixel.Slot { return w.Dots().At(x+wide/2, y) }
	if got := top(); got != pixel.Edge {
		t.Errorf("the resting top row is %v", got)
	}
	w.Press(p, 0)
	if got := top(); got != pixel.Back {
		t.Errorf("pressing did not sink the face: %v", got)
	}
	w.Release(p)
	if clicks != 3 {
		t.Fatalf("press and release made %d clicks", clicks)
	}
	uitest.Set(w, loading, true)
	w.Click("GO")
	w.Key(0, ui.KeyEnter)
	uitest.Set(w, loading, false)
	uitest.Set(w, off, true)
	w.Click("GO")
	if clicks != 3 {
		t.Errorf("loading or disabled clicked: %d clicks", clicks)
	}
}

func TestKeysClickOnce(t *testing.T) {
	clicks := 0
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		input.Button("A", func() { clicks++ }, input.ButtonOptions{})
		input.Button("B", none, input.ButtonOptions{})
	}))
	w.Key(0, ui.KeyTab)
	if !focused(t, w, "A") {
		t.Fatal("Tab did not reach the button")
	}
	w.KeyPress(0, ui.KeySpace)
	w.KeyRepeat(0, ui.KeySpace)
	if clicks != 0 {
		t.Errorf("Space clicked %d times before its release", clicks)
	}
	w.KeyRelease(0, ui.KeySpace)
	if clicks != 1 {
		t.Errorf("Space clicked %d times", clicks)
	}
	w.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Errorf("Space and Enter clicked %d times", clicks)
	}
	w.Key(0, ui.KeyTab)
	if !focused(t, w, "B") {
		t.Error("Tab did not leave the button")
	}
}

func TestTextFollows(t *testing.T) {
	// Text still on its way is empty, and no mistake.
	text := ui.NewSignal("")
	w := uitest.Open(t, 500, 120, uitest.Options{}, inRow(func() {
		input.Button(text, none, input.ButtonOptions{})
		input.Button(text, none, input.ButtonOptions{Label: "wide"}).Style(s.Width(200))
	}))
	uitest.Set(w, text, "GO")
	_, _, wide, high := w.Box("GO")
	if want := pixel.Measure("GO") + 16; wide != want {
		t.Errorf("GO is %d dots wide, want %d", wide, want)
	}
	// Under a fixed name and width only the drawing changes.
	fx, fy, _, _ := w.Box("wide")
	left := func() int { return w.Dots().Count(fx+3, fy+3, wide/2-3, high-6, pixel.Ink) }
	before := left()
	uitest.Set(w, text, "OG")
	if w.Shows("GO") {
		t.Error("the old name stayed")
	}
	if left() == before {
		t.Error("a text of the same width was not drawn again")
	}
	uitest.Set(w, text, "GO ON NOW")
	if _, _, got, _ := w.Box("GO ON NOW"); got != pixel.Measure("GO ON NOW")+16 {
		t.Errorf("GO ON NOW is %d dots wide", got)
	}
	if got := w.Find("wide").W; got != 200 {
		t.Errorf("the caller's width became %v", got)
	}
	uitest.Set(w, text, "")
	uitest.Set(w, text, "BACK")
	if _, _, got, _ := w.Box("BACK"); got != pixel.Measure("BACK")+16 {
		t.Errorf("after an empty text BACK is %d dots wide", got)
	}
}

// face is label's fill, read beside its text.
func face(w *uitest.Window, label string) pixel.Slot {
	x, y, _, _ := w.Box(label)
	return w.Dots().At(x+4, y+4)
}

func TestVariantFollowsUnderAPress(t *testing.T) {
	for _, space := range []bool{false, true} {
		clicks, v := 0, ui.NewSignal(input.Primary)
		w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
			input.Button("GO", func() { clicks++ }, input.ButtonOptions{Variant: v.Get})
		}))
		if got := face(w, "GO"); got != pixel.Accent {
			t.Fatalf("a primary face is %v", got)
		}
		w.Key(0, ui.KeyTab)
		p := middle(w.Find("GO"))
		if space {
			w.KeyPress(0, ui.KeySpace)
		} else {
			w.Press(p, 0)
		}
		uitest.Set(w, v, input.Danger)
		if got := face(w, "GO"); got != pixel.Bad {
			t.Errorf("Space %v: changed while held, the face is %v", space, got)
		}
		if space {
			w.KeyRelease(0, ui.KeySpace)
		} else {
			w.Release(p)
		}
		if clicks != 1 || !focused(t, w, "GO") {
			t.Errorf("Space %v: %d clicks, focused %v", space, clicks, focused(t, w, "GO"))
		}
	}
}

func TestVariantFollowsUnderItsDialog(t *testing.T) {
	open := ui.NewSignal(false)
	w := uitest.Open(t, 400, 300, uitest.Options{}, inRow(func() {
		input.Button("OPEN", func() { open.Set(true) }, input.ButtonOptions{Variant: func() input.Variant {
			if open.Get() {
				return input.Danger
			}
			return input.Normal
		}})
		pixel.DialogBase(open, func(_, _ ui.Element) {
			input.Button("OK", func() { open.Set(false) }, input.ButtonOptions{})
		})
	}))
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	if !focused(t, w, "OK") || face(w, "OPEN") != pixel.Bad {
		t.Fatalf("open: OK focused %v, the opener's face is %v", focused(t, w, "OK"), face(w, "OPEN"))
	}
	w.Key(0, ui.KeyEscape)
	w.Frame()
	if open.Peek() || !focused(t, w, "OPEN") || face(w, "OPEN") != pixel.Face {
		t.Errorf("closed: open %v, opener focused %v, its face is %v", open.Peek(), focused(t, w, "OPEN"), face(w, "OPEN"))
	}
}

func TestIconFollows(t *testing.T) {
	art := ui.NewSignal[*pixel.Sprite](nil)
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		input.Button("GO", none, input.ButtonOptions{Icon: art.Get})
	}))
	wide := func() int { _, _, n, _ := w.Box("GO"); return n }
	bare := wide()
	uitest.Set(w, art, icon.Eye)
	if got := wide(); got != bare+icon.Eye.W+3 {
		t.Errorf("an icon made it %d dots wide from %d", got, bare)
	}
	x, y, n, high := w.Box("GO")
	ink := func() int { return w.Dots().Count(x+3, y+3, n-6, high-6, pixel.Ink) }
	before := ink()
	if icon.EyeOff.W != icon.Eye.W {
		t.Fatal("the icons differ in width")
	}
	uitest.Set(w, art, icon.EyeOff)
	if ink() == before {
		t.Error("an icon of the same width was not drawn again")
	}
	uitest.Set(w, art, nil)
	if got := wide(); got != bare {
		t.Errorf("without its icon it is %d dots wide, want %d", got, bare)
	}
}

func TestLoadingFollows(t *testing.T) {
	loading, off := ui.NewSignal(false), ui.NewSignal(false)
	w := uitest.Open(t, 500, 120, uitest.Options{}, inRow(func() {
		input.Button("Save", none, input.ButtonOptions{Icon: pixel.Fixed(icon.Save), Loading: loading.Get})
		input.Button("GO", none, input.ButtonOptions{Loading: loading.Get}).Disabled(off)
	}))
	x, y, wide, high := w.Box("GO")
	sx, sy, saveWide, _ := w.Box("Save")
	edge := func() int { return w.Dots().Count(x+1, y, wide-2, 1, pixel.Edge) }
	if got := edge(); got != wide-2 {
		t.Fatalf("a resting edge has %d of %d dots", got, wide-2)
	}
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyTab)
	uitest.Set(w, loading, true)
	if _, _, got, _ := w.Box("GO"); got != wide+6 {
		t.Errorf("the spinner made it %d dots wide from %d", got, wide)
	}
	if _, _, got, _ := w.Box("Save"); got != saveWide {
		t.Errorf("the spinner in the icon's place moved the width %d to %d", saveWide, got)
	}
	if got := w.Dots().Count(sx+1, sy, saveWide-2, 1, pixel.Edge); got >= saveWide-2 {
		t.Errorf("a loading icon button kept all %d edge dots", got)
	}
	if got := edge(); got != (wide-1)/2 {
		t.Errorf("a loading edge has %d of %d dots", got, wide-2)
	}
	a, _ := w.AccessNamed("GO")
	if !a.Busy || a.Disabled || !a.Focused || a.Role != ui.RoleButton {
		t.Errorf("loading reads busy %v, disabled %v, focused %v, role %v", a.Busy, a.Disabled, a.Focused, a.Role)
	}
	p := middle(w.Find("GO"))
	still := w.Dots().Count(x, y, wide, high, pixel.Edge)
	w.Press(p, 0)
	if got := w.Dots().Count(x, y, wide, high, pixel.Edge); got != still {
		t.Errorf("a loading button sank: %d Edge dots, then %d", still, got)
	}
	w.Release(p)
	// The end of loading leaves the caller's Disabled alone.
	uitest.Set(w, off, true)
	uitest.Set(w, loading, false)
	if a, _ := w.AccessNamed("GO"); a.Busy || !a.Disabled {
		t.Errorf("after loading: busy %v, disabled %v", a.Busy, a.Disabled)
	}
}

// Only a ghost shows it: dither hides the others' veil.
func TestALoadingGhostDoesNotLightUp(t *testing.T) {
	loading := ui.NewSignal(false)
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		input.Button("GO", none, input.ButtonOptions{Variant: pixel.Fixed(input.Ghost), Loading: loading.Get})
	}))
	lit := func() int {
		x, y, wide, high := w.Box("GO")
		return w.Dots().Count(x, y, wide, high, pixel.Lit)
	}
	w.MoveTo(middle(w.Find("GO")))
	if lit() == 0 {
		t.Fatal("a hovered ghost has no face")
	}
	uitest.Set(w, loading, true)
	if n := lit(); n != 0 {
		t.Errorf("a hovered ghost keeps %d Lit dots while loading", n)
	}
}

func TestLoadingBegunUnderAPressDropsTheClick(t *testing.T) {
	clicks, loading := 0, ui.NewSignal(false)
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		input.Button("GO", func() { clicks++; loading.Set(true) }, input.ButtonOptions{Loading: loading.Get})
	}))
	p := middle(w.Find("GO"))
	w.Press(p, 0)
	uitest.Set(w, loading, true)
	w.Release(p)
	if clicks != 0 {
		t.Fatalf("a press from before loading clicked %d times", clicks)
	}
	uitest.Set(w, loading, false)
	w.Click("GO")
	w.Click("GO")
	if clicks != 1 {
		t.Errorf("an action that starts loading ran %d times", clicks)
	}
}

func TestTheCallerDisables(t *testing.T) {
	clicks, off := 0, ui.NewSignal(false)
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		el := input.Button("GO", func() { clicks++ }, input.ButtonOptions{}).Disabled(off)
		pixel.Park(el, off.Get)
	}))
	x, y, wide, _ := w.Box("GO")
	edge := func() int { return w.Dots().Count(x+1, y, wide-2, 1, pixel.Edge) }
	w.Key(0, ui.KeyTab)
	uitest.Set(w, off, true)
	if got := edge(); got != (wide-1)/2 {
		t.Errorf("a disabled edge has %d of %d dots", got, wide-2)
	}
	w.Key(0, ui.KeyEnter)
	w.ClickAt(middle(w.Find("GO")))
	if clicks != 0 || focused(t, w, "GO") {
		t.Errorf("disabled: %d clicks, focused %v", clicks, focused(t, w, "GO"))
	}
	uitest.Set(w, off, false)
	w.Frame()
	if got := edge(); got != wide-2 || !focused(t, w, "GO") {
		t.Errorf("on again: %d of %d edge dots, focused %v", got, wide-2, focused(t, w, "GO"))
	}
}

func TestAVeilKeepsTheLookAndParksTheFocus(t *testing.T) {
	clicks := 0
	w := uitest.Open(t, 300, 120, uitest.Options{}, inRow(func() {
		input.Button("GO", func() { clicks++ }, input.ButtonOptions{})
	}))
	x, y, wide, high := w.Box("GO")
	look := func() (out []pixel.Slot) {
		d := w.Dots()
		for j := range high {
			for i := range wide {
				out = append(out, d.At(x+i, y+j))
			}
		}
		return out
	}
	rest := look()
	w.Key(0, ui.KeyTab)
	uitest.Set(w, w.Inert, true)
	for i, got := range look() {
		if got != rest[i] {
			t.Fatalf("the veil turned dot %d from %v to %v", i, rest[i], got)
		}
	}
	w.Key(0, ui.KeyEnter)
	w.ClickAt(middle(w.Find("GO")))
	if clicks != 0 || focused(t, w, "GO") {
		t.Errorf("veiled: %d clicks, focused %v", clicks, focused(t, w, "GO"))
	}
	uitest.Set(w, w.Inert, false)
	w.Frame()
	if !focused(t, w, "GO") {
		t.Error("the focus did not come back")
	}
}
