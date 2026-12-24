package overlay_test

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// save is a window with an opener and a dialog.
type save struct {
	*uitest.Window
	open, disabled *ui.Signal[bool]
	title          *ui.Signal[string]
	opens, closes  int
	made, inside   int
	acts           []string
	onClose        func()
}

func openSave(t *testing.T, o uitest.Options, open bool) *save {
	t.Helper()
	d := &save{open: ui.NewSignal(open), disabled: ui.NewSignal(false), title: ui.NewSignal("Save game?"), onClose: func() {}}
	d.Window = uitest.Open(t, 640, 400, o, func() {
		input.Button("OPEN", func() { d.opens++; d.open.Set(true) }, input.ButtonOptions{Size: input.Medium})
		overlay.Dialog(d.title, d.open, overlay.DialogOptions{
			Actions:  []overlay.Action{{ID: "later", Label: "LATER"}, {ID: "save", Label: "SAVE"}},
			Disabled: d.disabled.Get,
			OnAction: func(id string) {
				if d.open.Peek() {
					t.Errorf("%s was reported before the dialog closed", id)
				}
				d.acts = append(d.acts, id)
			},
			OnClose: func() { d.closes++; d.onClose() },
		}, func() {
			d.made++
			pixel.Text("Slot 1 is free.", pixel.TextOptions{})
			input.Button("RENAME", func() { d.inside++ }, input.ButtonOptions{Size: input.Small})
		})
	})
	return d
}

// want checks what shows and what the caller heard.
func (d *save) want(t *testing.T, what string, open bool, closes int, acts ...string) {
	t.Helper()
	if d.open.Peek() != open || d.Shows("Slot 1 is free.") != open || d.closes != closes || !slices.Equal(d.acts, acts) {
		t.Fatalf("%s: open %v, shown %v, %d closes, actions %q", what, d.open.Peek(), d.Shows("Slot 1 is free."), d.closes, d.acts)
	}
}

func TestDialogActsClosesAndHandsFocusBack(t *testing.T) {
	d := openSave(t, uitest.Options{}, false)
	d.want(t, "at first", false, 0)
	d.Click("OPEN")
	d.want(t, "opened", true, 0)
	d.Click("SAVE")
	d.want(t, "SAVE", false, 0, "save")
	if !d.Focused("OPEN") {
		t.Fatal("closing did not hand the focus back")
	}
	d.Key(0, ui.KeyEnter)
	d.want(t, "Enter on the opener", true, 0, "save")
	d.Key(0, ui.KeyEscape)
	d.want(t, "Escape", false, 1, "save")
	if !d.Focused("OPEN") {
		t.Fatal("Escape did not hand the focus back")
	}
	d.Dots().Keep()
}

func TestPressOutsideClosesOnce(t *testing.T) {
	d := openSave(t, uitest.Options{}, true)
	d.ClickAt(d.Find("Slot 1 is free.").Center())
	d.want(t, "a click inside", true, 0)
	d.ClickAt(d.Find("OPEN").Center())
	d.want(t, "a click outside", false, 1)
	if d.opens != 0 {
		t.Fatal("the click went through to the opener")
	}
}

func TestAppClosesInSilence(t *testing.T) {
	d := openSave(t, uitest.Options{}, false)
	uitest.Set(d.Window, d.open, true)
	d.want(t, "set open", true, 0)
	uitest.Set(d.Window, d.open, false)
	d.want(t, "set closed", false, 0)
}

func TestCloseCanBeRefused(t *testing.T) {
	d := openSave(t, uitest.Options{}, true)
	d.onClose = func() { d.open.Set(true) }
	d.Key(0, ui.KeyEscape)
	d.want(t, "refused", true, 1)
	if d.made != 1 {
		t.Fatalf("the content was made %d times", d.made)
	}
	d.onClose = func() {}
	d.Key(0, ui.KeyEscape)
	d.want(t, "let go", false, 2)
	uitest.Set(d.Window, d.open, true)
	if d.made != 2 {
		t.Fatalf("a new opening made the content %d times", d.made)
	}
}

func TestKeyboardStaysInTheDialog(t *testing.T) {
	d := openSave(t, uitest.Options{}, false)
	d.Key(0, ui.KeyTab)
	d.Key(0, ui.KeyEnter)
	for i, label := range []string{"RENAME", "LATER", "SAVE", "RENAME"} {
		if !d.Focused(label) {
			t.Fatalf("stop %d is not %s", i, label)
		}
		d.Key(0, ui.KeyTab)
	}
	d.Key(ui.Shift, ui.KeyTab)
	d.Key(0, ui.KeySpace)
	if d.inside != 1 {
		t.Fatalf("Space pressed RENAME %d times", d.inside)
	}
	d.Key(ui.Shift, ui.KeyTab)
	d.Key(0, ui.KeyEnter)
	d.want(t, "Enter on SAVE", false, 0, "save")
	if d.opens != 1 {
		t.Fatalf("%d opens", d.opens)
	}
}

func TestHeldEnterOpensOnceAndAnswersNothing(t *testing.T) {
	open, opens, acts := ui.NewSignal(false), 0, []string{}
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		input.Button("OPEN", func() { opens++; open.Set(true) }, input.ButtonOptions{Size: input.Medium})
		overlay.Dialog("Quest", open, overlay.DialogOptions{
			Actions:  []overlay.Action{{ID: "declined", Label: "DECLINE"}, {ID: "accepted", Label: "ACCEPT"}},
			OnAction: func(id string) { acts = append(acts, id) },
		}, func() { pixel.Text("Just words.", pixel.TextOptions{}) })
	})
	w.Key(0, ui.KeyTab)
	w.KeyPress(0, ui.KeyEnter)
	for range 5 {
		w.KeyRepeat(0, ui.KeyEnter)
	}
	w.KeyRelease(0, ui.KeyEnter)
	if opens != 1 || len(acts) != 0 || !open.Peek() {
		t.Fatalf("held: %d opens, actions %q, open %v", opens, acts, open.Peek())
	}
	w.Key(0, ui.KeyEnter)
	if opens != 1 || !slices.Equal(acts, []string{"declined"}) || open.Peek() || !w.Focused("OPEN") {
		t.Fatalf("a fresh Enter: %d opens, actions %q, open %v, opener focused %v", opens, acts, open.Peek(), w.Focused("OPEN"))
	}
}

func TestDialogWithoutControlsKeepsTheKeys(t *testing.T) {
	open, opens := ui.NewSignal(false), 0
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		input.Button("OPEN", func() { opens++; open.Set(true) }, input.ButtonOptions{Size: input.Medium})
		overlay.Dialog("Menu", open, overlay.DialogOptions{}, func() { pixel.Text("Just words.", pixel.TextOptions{}) })
	})
	w.Click("OPEN")
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	if opens != 1 || w.Focused("OPEN") || !w.Focused("Menu") {
		t.Fatalf("%d opens, opener focused %v, dialog focused %v", opens, w.Focused("OPEN"), w.Focused("Menu"))
	}
	w.Key(0, ui.KeyEscape)
	if open.Peek() || !w.Focused("OPEN") {
		t.Fatal("Escape did not close it and hand the focus back")
	}
}

// offs are the two ways a dialog turns off.
var offs = map[string]func(d *save) *ui.Signal[bool]{
	"disabled": func(d *save) *ui.Signal[bool] { return d.disabled },
	"inert":    func(d *save) *ui.Signal[bool] { return d.Inert },
}

func TestOffDialogTakesNoAnswers(t *testing.T) {
	for name, off := range offs {
		d := openSave(t, uitest.Options{}, true)
		uitest.Set(d.Window, off(d), true)
		d.Click("SAVE")
		d.Click("RENAME")
		d.Key(0, ui.KeyTab)
		d.Key(0, ui.KeyEnter)
		d.want(t, name, true, 0)
		if d.inside != 0 {
			t.Fatalf("%s: the content took %d clicks", name, d.inside)
		}
		d.Key(0, ui.KeyEscape)
		d.want(t, name+", Escape", false, 1)
	}
}

func TestOnlyDisabledActionsDither(t *testing.T) {
	d := openSave(t, uitest.Options{}, true)
	ink := func(label string) int {
		x, y, w, h := d.Box(label)
		return d.Dots().Count(x, y, w, h, pixel.Ink)
	}
	save, rename := ink("SAVE"), ink("RENAME")
	uitest.Set(d.Window, d.Inert, true)
	if ink("SAVE") != save || ink("RENAME") != rename {
		t.Fatal("a veil dithered the dialog")
	}
	uitest.Set(d.Window, d.Inert, false)
	uitest.Set(d.Window, d.disabled, true)
	if ink("SAVE") >= save || ink("RENAME") != rename {
		t.Fatalf("disabled: SAVE has %d of %d ink dots, RENAME %d of %d", ink("SAVE"), save, ink("RENAME"), rename)
	}
}

func TestFocusComesBackAfterAnOffSpell(t *testing.T) {
	for name, off := range offs {
		for tabs, label := range []string{"RENAME", "LATER"} {
			d := openSave(t, uitest.Options{}, true)
			for range tabs {
				d.Key(0, ui.KeyTab)
			}
			if !d.Focused(label) {
				t.Fatalf("%s: %s has no focus", name, label)
			}
			uitest.Set(d.Window, off(d), true)
			if d.Focused(label) {
				t.Fatalf("%s: %s kept the focus while off", name, label)
			}
			uitest.Set(d.Window, off(d), false)
			d.Frame()
			if !d.Focused(label) {
				t.Fatalf("%s: %s did not get the focus back", name, label)
			}
		}
	}
}

func TestTitleFollows(t *testing.T) {
	d := openSave(t, uitest.Options{}, true)
	uitest.Set(d.Window, d.title, "Overwrite?")
	info, ok := d.AccessByRole(ui.RoleDialog, "Overwrite?")
	if !ok || info.Name != "Overwrite?" || d.Shows("Save game?") {
		t.Fatalf("the title reads %q in %q", info.Name, d.Texts())
	}
	if _, ok := d.AccessByRole(ui.RoleGroup, "Overwrite?"); !ok {
		t.Fatal("the window is no group of that title")
	}
	fresh := openSave(t, uitest.Options{}, false)
	uitest.Set(fresh.Window, fresh.title, "Overwrite?")
	uitest.Set(fresh.Window, fresh.open, true)
	if !bytes.Equal(d.Image().Pix, fresh.Image().Pix) {
		t.Fatal("the changed title looks unlike one there from the start")
	}
	at := d.Find("Slot 1 is free.").Y
	for _, title := range []string{"", "Overwrite?"} {
		uitest.Set(d.Window, d.title, title)
		// The window is centered: half the tab is odd DIPs.
		now := d.Find("Slot 1 is free.").Y
		if moved := max(at-now, now-at); moved != (pixel.LineHeight+2)-1 {
			t.Fatalf("title %q moved the text by %v DIPs, want %d", title, moved, (pixel.LineHeight+2)-1)
		}
		at = now
		d.Dots().Keep()
	}
}

func TestGrownContentKeepsWholeDots(t *testing.T) {
	high := ui.NewSignal(float32(0))
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		overlay.Dialog("Quest", ui.NewSignal(true), overlay.DialogOptions{Actions: []overlay.Action{{ID: "ok", Label: "OK"}}}, func() {
			ui.Box().Style(s.Height(high.Get))
		})
	})
	w.Dots().Keep()
	top := w.Find("Quest").Y
	for _, grown := range []float32{2, 6, 14} {
		uitest.Set(w, high, grown)
		if now := w.Find("Quest").Y; top-now != grown/2 {
			t.Fatalf("grown by %v, the window rose by %v", grown, top-now)
		}
		w.Dots().Keep()
	}
}

func TestOpenDialogFollowsThePalette(t *testing.T) {
	d := openSave(t, uitest.Options{}, true)
	for _, p := range pixel.Palettes {
		uitest.Set(d.Window, d.Palette, p)
		d.Dots().Keep()
		x, y, w, h := d.Box("Save game?")
		// The box's half dot paints rounded up.
		if dots := d.Dots(); dots.At(x+w/2, y+h) != pixel.Edge || dots.At(x+w/2, y+h-6) != pixel.Face {
			t.Fatalf("%s: the window is not framed in its slots", p.Name)
		}
	}
}

func TestDialogKeepsItsScope(t *testing.T) {
	open, off, acts := ui.NewSignal(false), ui.NewSignal(true), 0
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		night := func() *pixel.Palette { return pixel.WinterNight }
		pixel.Scope(pixel.Settings{Palette: night, Inert: off.Get}, func() {
			overlay.Dialog("Scoped", open, overlay.DialogOptions{Actions: []overlay.Action{{ID: "go", Label: "GO"}}, OnAction: func(string) { acts++ }}, func() {})
		})
	})
	uitest.Set(w, open, true)
	x, y, wide, h := w.Box("Scoped")
	got, face := w.Image().RGBAAt(2*(x+wide/2), 2*(y+h-6)), pixel.WinterNight.C(pixel.Face)
	if got.R != face.R || got.G != face.G || got.B != face.B {
		t.Fatalf("the window is %v, want the scope's %v", got, face)
	}
	w.Click("GO")
	if acts != 0 {
		t.Fatal("the scope's veil let an action through")
	}
	uitest.Set(w, off, false)
	w.Click("GO")
	if acts != 1 || open.Peek() {
		t.Fatalf("%d actions, open %v", acts, open.Peek())
	}
}

func TestDialogRests(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		d := openSave(t, uitest.Options{Reduce: reduce}, false)
		rests := func(what string, timers int) {
			t.Helper()
			d.Advance(1e9)
			if d.Animating() || d.FrameRequested() || d.Timers() != timers {
				t.Fatalf("reduce %v, %s: animating %v, asked %v, %d timers, want %d", reduce, what, d.Animating(), d.FrameRequested(), d.Timers(), timers)
			}
		}
		rests("closed", 0)
		d.Click("OPEN")
		rests("open", 0)
		// The hand by a keyboard's focus steps at 4 fps.
		hand := 1
		if reduce {
			hand = 0
		}
		d.Key(0, ui.KeyTab)
		rests("a focus mark", hand)
		d.Key(0, ui.KeyEscape)
		uitest.Set(d.Window, d.open, false)
		d.ClickAt(ui.Point{X: 600, Y: 390})
		rests("closed again", 0)
	}
}

func TestDialogPanics(t *testing.T) {
	open, body := ui.NewSignal(false), func() {}
	var title *ui.Signal[string]
	for want, show := range map[string]func(){
		"overlay: Dialog requires non-nil title":           func() { overlay.Dialog(title, open, overlay.DialogOptions{}, body) },
		`overlay: Dialog "Quest" requires non-nil open`:    func() { overlay.Dialog("Quest", nil, overlay.DialogOptions{}, body) },
		`overlay: Dialog "Quest" requires non-nil content`: func() { overlay.Dialog("Quest", open, overlay.DialogOptions{}, nil) },
		`overlay: Dialog "Quest" action "ok" requires non-empty Label`: func() {
			overlay.Dialog("Quest", open, overlay.DialogOptions{Actions: []overlay.Action{{ID: "ok"}}}, body)
		},
		`overlay: Dialog "Quest" duplicate action ID "ok" (IDs must be unique)`: func() {
			overlay.Dialog("Quest", open, overlay.DialogOptions{Actions: []overlay.Action{{"ok", "OK"}, {"ok", "YES"}}}, body)
		},
		"pixel: Dialog Width -1 is negative": func() { overlay.Dialog("Quest", open, overlay.DialogOptions{Width: -1}, body) },
	} {
		uitest.MustPanic(t, want, func() { uitest.Open(t, 100, 100, uitest.Options{}, show) })
	}
}
