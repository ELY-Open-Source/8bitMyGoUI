package input_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// options pair each ID with its label.
func options(pairs ...string) (out []input.Option) {
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, input.Option{ID: pairs[i], Label: pairs[i+1]})
	}
	return out
}

var (
	seasons = options("sp", "Spring", "su", "Summer", "au", "Autumn")
	classes = options("k", "Knight", "m", "Mage", "t", "Thief")
)

func set(ids ...string) *ui.Signal[[]string] { return ui.NewSignalFunc(ids, nil) }

// shows reports whether a box of label's holds slot.
func shows(w *uitest.Window, label string, slot pixel.Slot) bool {
	return slices.Contains(slots(w, w.Find(label)), slot)
}

func TestTogglesChecksAndSwitch(t *testing.T) {
	on, checked, lever, modes, edits := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), set("e"), map[string]int{}
	hear := func(name string) func() { return func() { edits[name]++ } }
	w := view(t, 500, 200, func() {
		input.Toggle("MUSIC", on, input.ToggleOptions{}).OnChange(hear("toggle"))
		input.Checkbox("Remember", checked).OnChange(hear("checkbox"))
		input.Switch("Power", lever, input.SwitchOptions{}).OnChange(hear("switch"))
		input.ToggleGroup(options("e", "E", "n", "N", "h", "H"), modes, input.ToggleGroupOptions{Single: true}).OnChange(hear("group"))
	})
	w.Click("MUSIC")
	w.Click("Remember")
	w.Key(0, ui.KeySpace)
	w.Click("Power")
	w.Click("H")
	if !on.Peek() || checked.Peek() || !lever.Peek() || !slices.Equal(modes.Peek(), []string{"h"}) {
		t.Fatalf("toggle %v, checkbox %v after Space, switch %v, modes %v", on.Peek(), checked.Peek(), lever.Peek(), modes.Peek())
	}
	if want := map[string]int{"toggle": 1, "checkbox": 2, "switch": 1, "group": 1}; fmt.Sprint(edits) != fmt.Sprint(want) {
		t.Fatalf("edits %v, want %v", edits, want)
	}
	w.Click("H")
	if len(modes.Peek()) != 0 {
		t.Fatalf("clicking the lone toggle again left %v", modes.Peek())
	}
}

func TestSetFromOutsideDrawsAndReportsNothing(t *testing.T) {
	on, id, many, slot, edits := ui.NewSignal(false), ui.NewSignal("sp"), set(), ui.NewSignal(pixel.Slot(3)), 0
	for name, c := range map[string]struct {
		build func() ui.Element
		turn  func(w *uitest.Window)
	}{
		"Checkbox":      {func() ui.Element { return input.Checkbox("x", on) }, func(w *uitest.Window) { uitest.Set(w, on, true) }},
		"Toggle":        {func() ui.Element { return input.Toggle("x", on, input.ToggleOptions{}) }, func(w *uitest.Window) { uitest.Set(w, on, true) }},
		"Switch":        {func() ui.Element { return input.Switch("x", on, input.SwitchOptions{}) }, func(w *uitest.Window) { uitest.Set(w, on, true) }},
		"Radio":         {func() ui.Element { return input.Radio("x", "su", id) }, func(w *uitest.Window) { uitest.Set(w, id, "su") }},
		"RadioGroup":    {func() ui.Element { return input.RadioGroup(seasons, id, input.RadioGroupOptions{}) }, func(w *uitest.Window) { uitest.Set(w, id, "su") }},
		"Segmented":     {func() ui.Element { return input.Segmented("x", seasons, id) }, func(w *uitest.Window) { uitest.Set(w, id, "su") }},
		"Select":        {func() ui.Element { return input.Select("x", id, seasons, input.SelectOptions{}) }, func(w *uitest.Window) { uitest.Set(w, id, "su") }},
		"SlotPicker":    {func() ui.Element { return input.SlotPicker("x", id, seasons) }, func(w *uitest.Window) { uitest.Set(w, id, "su") }},
		"CheckboxGroup": {func() ui.Element { return input.CheckboxGroup("x", seasons, many) }, func(w *uitest.Window) { uitest.Set(w, many, []string{"su"}) }},
		"ToggleGroup": {func() ui.Element { return input.ToggleGroup(seasons, many, input.ToggleGroupOptions{}) },
			func(w *uitest.Window) { uitest.Set(w, many, []string{"su"}) }},
		"MultiSelect": {func() ui.Element { return input.MultiSelect("x", many, seasons, input.MultiSelectOptions{}) },
			func(w *uitest.Window) { uitest.Set(w, many, []string{"su"}) }},
		"ColorSlot": {func() ui.Element { return input.ColorSlot("x", slot) }, func(w *uitest.Window) { uitest.Set(w, slot, pixel.Slot(9)) }},
	} {
		on.Set(false)
		id.Set("sp")
		many.Set(nil)
		slot.Set(3)
		w := view(t, 400, 300, func() { c.build().OnChange(func() { edits++ }) })
		all := ui.Rect{W: 400, H: 300}
		before := slots(w, all)
		c.turn(w)
		if slices.Equal(before, slots(w, all)) {
			t.Errorf("%s: the new value was not drawn", name)
		}
		night := slots(w, all)
		uitest.Set(w, w.Palette, pixel.WinterNight)
		w.Dots().Keep()
		if !slices.Equal(night, slots(w, all)) {
			t.Errorf("%s: another palette changed the slots", name)
		}
	}
	if edits != 0 {
		t.Errorf("the app's own Set reported %d edits", edits)
	}
}

func TestCheckboxGroupParent(t *testing.T) {
	checked, edits := set("k", "gone"), 0
	w := view(t, 300, 200, func() {
		input.CheckboxGroup("Party", classes, checked).OnChange(func() { edits++ })
	})
	mixed := slots(w, w.Find("Party"))
	if a, _ := w.AccessNamed("Party"); !slices.Contains(mixed, pixel.Accent) || !a.Mixed {
		t.Fatalf("a half-checked group shows no mixed mark: %+v", a)
	}
	w.Click("Party")
	if !slices.Equal(checked.Peek(), []string{"k", "gone", "m", "t"}) {
		t.Fatalf("parent on a mixed group checked %v", checked.Peek())
	}
	if slices.Equal(mixed, slots(w, w.Find("Party"))) {
		t.Fatal("full looks like mixed")
	}
	w.Click("Party")
	if !slices.Equal(checked.Peek(), []string{"gone"}) {
		t.Fatalf("parent on a full group left %v", checked.Peek())
	}
	w.Click("Mage")
	if !slices.Equal(checked.Peek(), []string{"gone", "m"}) || edits != 3 {
		t.Fatalf("a child left %v after %d edits", checked.Peek(), edits)
	}
}

func TestRadiosChoose(t *testing.T) {
	class, season, edits := ui.NewSignal("knight"), ui.NewSignal("sp"), 0
	w := view(t, 400, 200, func() {
		input.Radio("knight", "knight", class).OnChange(func() { edits++ })
		input.Radio("mage", "mage", class).OnChange(func() { edits++ })
		input.Button("before", none, input.ButtonOptions{})
		input.RadioGroup(seasons, season, input.RadioGroupOptions{}).OnChange(func() { edits += 10 })
	})
	w.Click("mage")
	w.Click("mage")
	if class.Peek() != "mage" || edits != 1 {
		t.Fatalf("radio left %q after %d edits", class.Peek(), edits)
	}
	w.Click("Autumn")
	if season.Peek() != "au" || edits != 11 {
		t.Fatalf("click chose %q, edits %d", season.Peek(), edits)
	}
	w.Click("before")
	w.Key(0, ui.KeyTab)
	if !w.Focused("Autumn") || season.Peek() != "au" {
		t.Fatal("Tab entered elsewhere than the chosen radio, or chose")
	}
	w.Key(0, ui.KeyUp)
	if season.Peek() != "su" || edits != 21 {
		t.Fatalf("Up chose %q, edits %d", season.Peek(), edits)
	}
}

func TestRadioGroupArrowsChooseAfterAClick(t *testing.T) {
	season := ui.NewSignal("sp")
	w := view(t, 400, 200, func() { input.RadioGroup(seasons, season, input.RadioGroupOptions{}) })
	w.Click("Autumn")
	w.Key(0, ui.KeyUp)
	if season.Peek() != "su" {
		t.Fatalf("Up after a click chose %q, want su", season.Peek())
	}
	// A press dragged off a radio chooses nothing.
	r := w.Find("Spring")
	w.Press(ui.Point{X: r.X + 4, Y: r.Y + r.H/2}, 0)
	w.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + 200})
	w.Release(ui.Point{X: r.X + 4, Y: r.Y + 200})
	if season.Peek() != "su" {
		t.Fatalf("a press dragged off chose %q", season.Peek())
	}
}

func TestRadioGroupLaysOut(t *testing.T) {
	season := ui.NewSignal("sp")
	for _, row := range []bool{false, true} {
		w := view(t, 500, 200, func() { input.RadioGroup(seasons, season, input.RadioGroupOptions{Row: row, Label: "Season"}) })
		x, y, wide, high := w.Box("Spring")
		nx, ny, _, _ := w.Box("Summer")
		if wide != 12+pixel.Measure("Spring") || row && (nx != x+wide+10 || ny != y) || !row && (nx != x || ny != y+high+2) {
			t.Errorf("row %v: Spring at %d,%d of %d×%d, Summer at %d,%d", row, x, y, wide, high, nx, ny)
		}
	}
}

func TestSelectPicksByClickAndKeys(t *testing.T) {
	class, changes, disabled := ui.NewSignal("k"), 0, ui.NewSignal(false)
	w := view(t, 400, 300, func() {
		input.Select("Class", class, classes, input.SelectOptions{}).Disabled(disabled).OnChange(func() { changes++ })
	})
	w.Click("Class")
	if !shows(w, "Knight", pixel.Accent) {
		t.Fatal("the chosen option is not marked")
	}
	w.Dots().Keep()
	_, top, _, high := w.Box("Class")
	if _, y, _, _ := w.Box("Knight"); y != top+high+3 {
		t.Errorf("the first option is at %d, want the panel right below %d", y, top+high)
	}
	w.MoveTo(middle(w.Find("Mage")))
	if !shows(w, "Mage", pixel.Lit) {
		t.Fatal("the option under the pointer is not lit")
	}
	w.Click("Mage")
	if class.Peek() != "m" || changes != 1 {
		t.Fatalf("click chose %q with %d changes", class.Peek(), changes)
	}
	if w.Shows("Thief") {
		t.Fatal("the popup stayed open")
	}
	w.Key(0, ui.KeyTab)
	w.Key(ui.Shift, ui.KeyTab)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if class.Peek() != "t" || changes != 2 {
		t.Fatalf("Down, Down, Enter chose %q", class.Peek())
	}
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEscape)
	if w.Shows("Mage") || !w.Focused("Class") {
		t.Fatal("Escape left the popup open or the focus elsewhere")
	}
	uitest.Set(w, disabled, true)
	w.ClickAt(middle(w.Find("Class")))
	if w.Shows("Mage") {
		t.Fatal("a disabled select opened")
	}
}

func TestBadValuesPanic(t *testing.T) {
	id, many := ui.NewSignal("a"), set()
	one, twins := options("a", "A"), options("a", "A", "a", "B")
	var text *ui.Signal[string]
	for want, build := range map[string]func(){
		"pixel: Select Width -1 is negative":                           func() { input.Select("S", id, one, input.SelectOptions{Width: -1}) },
		"pixel: MultiSelect Width -1 is negative":                      func() { input.MultiSelect("S", many, one, input.MultiSelectOptions{Width: -1}) },
		`input: SlotPicker value "a" outside 0 options`:                func() { input.SlotPicker("S", id, []input.Option{}) },
		`input: Segmented "S" duplicate key a (keys must be unique)`:   func() { input.Segmented("S", twins, id) },
		`input: ToggleGroup "S" duplicate key a (keys must be unique)`: func() { input.ToggleGroup(twins, many, input.ToggleGroupOptions{Label: "S"}) },
		"input: Checkbox requires non-nil text":                        func() { input.Checkbox(text, ui.NewSignal(false)) },
		"input: Radio requires non-nil text":                           func() { input.Radio(text, "a", id) },
		"input: unknown Size 9":                                        func() { input.Toggle("S", ui.NewSignal(false), input.ToggleOptions{Size: 9}) },
	} {
		uitest.MustPanic(t, want, func() { view(t, 200, 100, build) })
	}
}

func TestALaterBadReelValuePanics(t *testing.T) {
	id := ui.NewSignal("sp")
	view(t, 200, 200, func() { input.SlotPicker("Reel", id, seasons) })
	uitest.MustPanic(t, `input: SlotPicker value "xx" outside 3 options`, func() { id.Set("xx") })
	id.Set("su")
}

// popups are the controls that open one, by label.
func popups() map[string]func() ui.Element {
	id, many := ui.NewSignal(""), set()
	return map[string]func() ui.Element{
		"Class": func() ui.Element { return input.Select("Class", id, classes, input.SelectOptions{}) },
		"Gear":  func() ui.Element { return input.MultiSelect("Gear", many, classes, input.MultiSelectOptions{}) },
	}
}

func TestTurningOffClosesPopupsAndParksTheFocus(t *testing.T) {
	for name, build := range popups() {
		for _, veil := range []bool{true, false} {
			off := ui.NewSignal(false)
			w := view(t, 400, 300, func() { build().Disabled(off) })
			by := off
			if veil {
				by = w.Inert
			}
			w.Click(name)
			w.Find("Mage")
			uitest.Set(w, by, true)
			w.Frame()
			if w.Shows("Mage") {
				t.Fatalf("%s, veil %v: the popup stayed open", name, veil)
			}
			uitest.Set(w, by, false)
			w.Frame()
			if w.Shows("Mage") {
				t.Fatalf("%s, veil %v: the popup opened again", name, veil)
			}
			w.Key(0, ui.KeyDown)
			if !w.Shows("Mage") {
				t.Errorf("%s, veil %v: the field did not get its focus back", name, veil)
			}
		}
	}
}

func TestMultiSelectChecksAndShowsTags(t *testing.T) {
	gear, changes := set(), 0
	w := view(t, 400, 300, func() {
		input.MultiSelect("Gear", gear, options("sw", "Sword", "sh", "Shield", "po", "Potion"), input.MultiSelectOptions{}).OnChange(func() { changes++ })
	})
	trigger := w.Find("Gear")
	empty := slots(w, trigger)
	w.Click("Gear")
	w.Dots().Keep()
	w.Click("Shield")
	w.Click("Potion")
	w.Click("Shield")
	if !slices.Equal(gear.Peek(), []string{"po"}) || changes != 3 {
		t.Fatalf("checks left %q after %d changes", gear.Peek(), changes)
	}
	w.Key(0, ui.KeyEscape)
	if w.Shows("Sword") || !w.Focused("Gear") {
		t.Fatal("Escape left the popup open or the focus in it")
	}
	if slices.Equal(empty, slots(w, trigger)) {
		t.Fatal("the chosen option shows no tag")
	}
	if a, _ := w.AccessNamed("Gear"); a.Description != "Potion" {
		t.Errorf("the field is described as %q", a.Description)
	}
	w.Key(0, ui.KeyDown)
	if !w.Focused("Sword") {
		t.Fatal("opening did not focus the first option")
	}
	w.Key(0, ui.KeySpace)
	if !slices.Contains(gear.Peek(), "sw") {
		t.Fatalf("Space left %q", gear.Peek())
	}
}

func TestSegmentedClicksAndArrows(t *testing.T) {
	mode, changes := ui.NewSignal("e"), 0
	w := view(t, 400, 200, func() {
		input.Segmented("Mode", options("e", "EASY", "n", "NORMAL", "h", "HARD"), mode).OnChange(func() { changes++ })
	})
	w.Click("HARD")
	w.Key(0, ui.KeyLeft)
	if mode.Peek() != "n" || changes != 2 {
		t.Fatalf("click and Left gave %q after %d changes", mode.Peek(), changes)
	}
	// Two dots in from each segment's corner is its fill.
	fill := func(l string) pixel.Slot {
		x, y, _, _ := w.Box(l)
		return w.Dots().At(x+2, y+2)
	}
	if fill("NORMAL") != pixel.Accent || fill("HARD") == pixel.Accent {
		t.Fatal("the chosen segment is not the Accent one")
	}
	_, _, wide, _ := w.Box("Mode")
	if want := pixel.Measure("EASY") + pixel.Measure("NORMAL") + pixel.Measure("HARD") + 36; wide != want {
		t.Errorf("the track is %d dots wide, want %d", wide, want)
	}
}

func TestSlotPickerSpins(t *testing.T) {
	reel, changes := ui.NewSignal("c"), 0
	w := view(t, 400, 200, func() {
		input.SlotPicker("Reel", reel, options("c", "Cherry", "b", "Bell", "s", "Seven")).OnChange(func() { changes++ })
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyUp)
	if reel.Peek() != "s" || changes != 3 {
		t.Fatalf("Down, Up, Up gave %q after %d changes", reel.Peek(), changes)
	}
	p := middle(w.Find("Reel"))
	w.Scroll(p, 0, 2*2*pixel.LineHeight)
	if reel.Peek() != "b" {
		t.Fatalf("two rows of wheel gave %q", reel.Peek())
	}
	to := ui.Point{X: p.X, Y: p.Y + 2*pixel.LineHeight + 4}
	w.Press(p, 0)
	rest := slots(w, w.Find("Reel"))
	w.MoveTo(to)
	if reel.Peek() != "c" {
		t.Fatalf("dragging a row down gave %q", reel.Peek())
	}
	if slices.Equal(rest, slots(w, w.Find("Reel"))) {
		t.Fatal("the drag was not drawn")
	}
	w.Release(to)
	w.Dots().Keep()
	if reel.Peek() != "c" || changes != 5 {
		t.Fatalf("letting go gave %q after %d changes", reel.Peek(), changes)
	}
}

func TestColorSlotPicks(t *testing.T) {
	slot, changes := ui.NewSignal(pixel.Slot(3)), 0
	w := view(t, 400, 200, func() { input.ColorSlot("Paint", slot).OnChange(func() { changes++ }) })
	w.ClickAt(spot(w, "Paint", 6, 12+6))
	if slot.Peek() != pixel.Slot(8) {
		t.Fatalf("a click on the ninth cell gave %v", slot.Peek())
	}
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyRight)
	if slot.Peek() != pixel.Slot(1) || changes != 3 {
		t.Fatalf("Up, Right gave %v after %d changes", slot.Peek(), changes)
	}
	uitest.Set(w, slot, 5)
	w.Key(0, ui.KeyRight)
	if slot.Peek() != pixel.Slot(6) {
		t.Fatalf("Right after the app's 5 gave %v", slot.Peek())
	}
}

func TestSwitchLabelNamesABarePlate(t *testing.T) {
	lever := ui.NewSignal(false)
	w := view(t, 300, 100, func() { input.Switch("", lever, input.SwitchOptions{Label: "Fly"}) })
	w.Click("Fly")
	if a, _ := w.AccessNamed("Fly"); !lever.Peek() || a.Role != ui.RoleSwitch {
		t.Fatalf("switch %v, read as %v", lever.Peek(), a.Role)
	}
}

func TestTextIconAndLabelsFollow(t *testing.T) {
	text, art, list := ui.NewSignal("REC"), ui.NewSignal(icon.Eye), ui.NewSignalFunc(seasons, nil)
	id := ui.NewSignal("su")
	w := view(t, 600, 300, func() {
		ui.Column().Style(style.Align(style.Start)).Children(func() {
			input.Toggle(text, ui.NewSignal(false), input.ToggleOptions{Icon: art.Get})
			input.Segmented("Season", list, id)
		})
	})
	if _, _, wide, _ := w.Box("REC"); wide != pixel.Measure("REC")+icon.Eye.W+3+16 {
		t.Errorf("the toggle is %d dots wide", wide)
	}
	before := slots(w, w.Find("REC"))
	uitest.Set(w, art, icon.EyeOff)
	if slices.Equal(before, slots(w, w.Find("REC"))) {
		t.Error("the new icon was not drawn")
	}
	uitest.Set(w, text, "REC 0:01")
	if _, _, wide, _ := w.Box("REC 0:01"); wide != pixel.Measure("REC 0:01")+icon.EyeOff.W+3+16 {
		t.Errorf("the longer toggle is %d dots wide", wide)
	}
	w.Click("Summer")
	uitest.Set(w, list, options("sp", "Primavera", "su", "Estate"))
	if !w.Focused("Estate") || w.Shows("Autumn") {
		t.Errorf("a new label lost the focus, or a gone option stays: %q", w.Texts())
	}
	w.Dots().Keep()
}

func TestDisabledPickersIgnoreInput(t *testing.T) {
	on, id, many, slot := ui.NewSignal(false), ui.NewSignal("k"), set(), ui.NewSignal(pixel.Slot(3))
	state := func() string { return fmt.Sprint(on.Peek(), id.Peek(), many.Peek(), slot.Peek()) }
	for name, c := range map[string]struct {
		label string
		build func() ui.Element
	}{
		"Checkbox":      {"x", func() ui.Element { return input.Checkbox("x", on) }},
		"Toggle":        {"x", func() ui.Element { return input.Toggle("x", on, input.ToggleOptions{}) }},
		"Switch":        {"x", func() ui.Element { return input.Switch("x", on, input.SwitchOptions{}) }},
		"Radio":         {"x", func() ui.Element { return input.Radio("x", "m", id) }},
		"RadioGroup":    {"Mage", func() ui.Element { return input.RadioGroup(classes, id, input.RadioGroupOptions{}) }},
		"Segmented":     {"Mage", func() ui.Element { return input.Segmented("x", classes, id) }},
		"Select":        {"x", func() ui.Element { return input.Select("x", id, classes, input.SelectOptions{}) }},
		"SlotPicker":    {"x", func() ui.Element { return input.SlotPicker("x", id, classes) }},
		"CheckboxGroup": {"Mage", func() ui.Element { return input.CheckboxGroup("x", classes, many) }},
		"ToggleGroup":   {"Mage", func() ui.Element { return input.ToggleGroup(classes, many, input.ToggleGroupOptions{}) }},
		"MultiSelect":   {"x", func() ui.Element { return input.MultiSelect("x", many, classes, input.MultiSelectOptions{}) }},
		"ColorSlot":     {"x", func() ui.Element { return input.ColorSlot("x", slot) }},
	} {
		off := ui.NewSignal(false)
		w := view(t, 400, 300, func() { c.build().Disabled(off) })
		lit := slots(w, w.Find(c.label))
		w.ClickAt(middle(w.Find(c.label)))
		uitest.Set(w, off, true)
		w.Frame()
		if w.Focused(c.label) {
			t.Errorf("%s: disabled, it kept the focus", name)
		}
		before := state()
		w.Type("1a,")
		for _, k := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeySpace, ui.KeyEnter, ui.KeyBackspace} {
			w.Key(0, k)
		}
		w.ClickAt(middle(w.Find(c.label)))
		w.Scroll(middle(w.Find(c.label)), 0, 100)
		if now := state(); now != before {
			t.Errorf("%s: disabled, it changed %s to %s", name, before, now)
		}
		if slices.Equal(lit, slots(w, w.Find(c.label))) {
			t.Errorf("%s: disabled looks enabled", name)
		}
	}
}
