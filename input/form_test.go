package input_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestEditableTextEnterKeepsEscapeReverts(t *testing.T) {
	hero, changes := ui.NewSignal("Hero"), 0
	w := view(t, 400, 200, func() {
		input.Button("before", none, input.ButtonOptions{})
		input.EditableText("Name", hero, input.EditableTextOptions{}).OnChange(func() { changes++ })
	})
	w.Click("before")
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	if _, ok := w.TextCaret(); !ok {
		t.Fatal("Enter did not open a field")
	}
	w.Key(ui.Cmd, ui.KeyA)
	w.Type("Zed")
	w.Key(0, ui.KeyEnter)
	if hero.Peek() != "Zed" || changes != 1 || !focused(t, w, "Name") {
		t.Fatalf("Enter kept %q after %d changes, focus back %v", hero.Peek(), changes, focused(t, w, "Name"))
	}
	if _, ok := w.TextCaret(); ok {
		t.Fatal("the field stayed open")
	}
	p := middle(w.Find("Name"))
	w.ClickAt(p)
	if _, ok := w.TextCaret(); ok {
		t.Fatal("a single click opened the field")
	}
	w.PressButton(p, 0, 2)
	if _, ok := w.TextCaret(); !ok {
		t.Fatal("a double click's second press did not open the field")
	}
	w.ReleaseButton(p, 0)
	if !focused(t, w, "Name") {
		t.Fatal("letting go of the double click dropped the focus")
	}
	w.Type("ox")
	w.Key(0, ui.KeyEscape)
	if hero.Peek() != "Zed" || changes != 1 {
		t.Fatalf("Escape kept %q", hero.Peek())
	}
	if _, ok := w.TextCaret(); ok {
		t.Fatal("Escape left the field open")
	}
	// Enter on an unchanged text is no edit.
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyEnter)
	if changes != 1 {
		t.Fatalf("an unchanged text made %d changes", changes)
	}
}

func TestFieldAndFieldsetLayOutTheirNotes(t *testing.T) {
	name := ui.NewSignal("")
	w := view(t, 400, 300, func() {
		input.Fieldset("Hero", input.FieldsetOptions{}, func() {
			input.Field("Call sign", input.FieldOptions{Description: "Shown on the board.", Error: pixel.Fixed("Taken!")}, func() {
				input.TextInput("sign", name, input.TextInputOptions{})
			})
		})
	})
	label, field, note, bad := w.Find("Call sign"), w.Find("sign"), w.Find("Shown on the board."), w.Find("Taken!")
	if !(label.Y < field.Y && field.Y < note.Y && note.Y < bad.Y) {
		t.Fatal("not label, control, description, error from top down")
	}
	if !slices.Contains(slots(w, ui.Rect{X: bad.X - 30, Y: bad.Y, W: 30, H: bad.H}), pixel.Bad) {
		t.Fatal("the error has no Bad sign")
	}
	set := w.Find("Hero")
	if !slices.Contains(slots(w, ui.Rect{X: set.X, Y: set.Y, W: set.W, H: 2 * pixel.LineHeight}), pixel.Accent) || label.X <= set.X {
		t.Fatal("the fieldset has no legend, or its fields sit on its edge")
	}
}

func TestJoystickDragsNudgesAndSprings(t *testing.T) {
	var x, y float64
	w := view(t, 400, 200, func() { input.Joystick("Stick", func(a, b float64) { x, y = a, b }) })
	c := middle(w.Find("Stick"))
	w.Press(c, 0)
	w.MoveTo(ui.Point{X: c.X + 60, Y: c.Y})
	if math.Abs(x-1) > 1e-9 || y != 0 {
		t.Fatalf("dragging far right gave %v, %v", x, y)
	}
	w.MoveTo(ui.Point{X: c.X, Y: c.Y - 12})
	if math.Abs(y+0.5) > 1e-9 {
		t.Fatalf("dragging up half way gave y %v", y)
	}
	w.Release(ui.Point{X: c.X, Y: c.Y - 12})
	if x != 0 || y != 0 {
		t.Fatal("letting go did not spring back")
	}
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyDown)
	if y != 0.5 {
		t.Fatalf("two nudges gave y %v", y)
	}
	w.Advance(time.Second)
	if y != 0 {
		t.Fatal("a nudge did not spring back")
	}
}

func TestCheatCodeUnlocks(t *testing.T) {
	unlocked := 0
	w := view(t, 400, 200, func() { input.CheatCode("Cheat", func() { unlocked++ }, input.CheatCodeOptions{}) })
	w.Click("Cheat")
	r := w.Find("Cheat")
	if slices.Contains(slots(w, r), pixel.Accent) {
		t.Fatal("an empty trail is lit")
	}
	for _, k := range []ui.Key{ui.KeyUp, ui.KeyUp, ui.KeyUp, ui.KeyDown, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyLeft, ui.KeyRight, ui.KeyB} {
		w.Key(0, k)
	}
	if unlocked != 0 || !slices.Contains(slots(w, r), pixel.Accent) {
		t.Fatal("unlocked early, or the trail is not lit")
	}
	w.Key(0, ui.KeyA)
	if unlocked != 1 || !slices.Contains(slots(w, r), pixel.Good) {
		t.Fatal("the code did not unlock")
	}
}

func TestCheatCodeIgnoresKeysWithoutAName(t *testing.T) {
	unlocked := 0
	w := view(t, 400, 200, func() {
		input.CheatCode("Cheat", func() { unlocked++ }, input.CheatCodeOptions{Sequence: []ui.Key{ui.KeyA, ui.KeyB}})
	})
	w.Click("Cheat")
	w.Key(0, ui.KeyA)
	w.CodeDown(0, ui.CodeCapsLock)
	w.CodeUp(0, ui.CodeCapsLock)
	w.Key(0, ui.KeyB)
	if unlocked != 1 {
		t.Fatal("Caps Lock broke A, B")
	}
}

func TestCheatCodeBreaksOnOtherKeys(t *testing.T) {
	unlocked := 0
	w := view(t, 400, 200, func() {
		input.CheatCode("Cheat", func() { unlocked++ }, input.CheatCodeOptions{Sequence: []ui.Key{ui.KeyA, ui.KeyB}})
	})
	w.Click("Cheat")
	r := w.Find("Cheat")
	w.Key(0, ui.KeyA)
	w.Key(0, ui.KeyX)
	if !slices.Contains(slots(w, r), pixel.Faint) {
		t.Fatal("the wrong key is not in the trail")
	}
	w.Key(0, ui.KeyB)
	if unlocked != 0 {
		t.Fatal("A, X, B unlocked A, B")
	}
	w.Key(0, ui.KeyA)
	w.Key(0, ui.KeyB)
	if unlocked != 1 {
		t.Fatal("A, B did not unlock")
	}
}

func TestGridCopyFollowsTheLocale(t *testing.T) {
	render := func(l pixel.Locale) (end, banner []pixel.Slot) {
		name := ui.NewSignal("")
		w := uitest.Open(t, 400, 300, uitest.Options{Locale: l}, func() {
			input.NameEntry("Initials", name, input.NameEntryOptions{})
			input.CheatCode("Cheat", none, input.CheatCodeOptions{Sequence: []ui.Key{ui.KeyA}})
		})
		w.Click("Cheat")
		w.Key(0, ui.KeyA)
		g, ch := w.Find("Initials"), w.Find("Cheat")
		end = slots(w, ui.Rect{X: g.X + g.W - 28, Y: g.Y + g.H - 32, W: 28, H: 32})
		banner = slots(w, ui.Rect{X: ch.X, Y: ch.Y + 28, W: ch.W, H: ch.H - 28})
		return end, banner
	}
	enEnd, enBanner := render(pixel.En)
	zhEnd, zhBanner := render(pixel.Zh)
	if slices.Equal(enEnd, zhEnd) || slices.Equal(enBanner, zhBanner) {
		t.Fatal("END or the unlock banner ignores the locale")
	}
}

func TestABareSwitchShowsNoText(t *testing.T) {
	lever := ui.NewSignal(false)
	w := view(t, 300, 100, func() { input.Switch("", lever, input.SwitchOptions{Label: "Fly"}) })
	w.Click("Fly")
	if !lever.Peek() || len(w.Texts()) != 1 {
		t.Fatalf("switch %v, texts %q", lever.Peek(), w.Texts())
	}
}
