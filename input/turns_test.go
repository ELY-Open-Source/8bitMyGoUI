package input_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
)

// turnCase builds a control on fresh state, and reads it.
type turnCase func() (build func(), value func() string)

func TestKeysUnderAVeilTurnNothing(t *testing.T) {
	flag := func(build func(on *ui.Signal[bool])) turnCase {
		return func() (func(), func() string) {
			on := ui.NewSignal(false)
			return func() { build(on) }, func() string { return fmt.Sprint(on.Peek()) }
		}
	}
	one := func(build func(id *ui.Signal[string])) turnCase {
		return func() (func(), func() string) {
			id := ui.NewSignal("a")
			return func() { build(id) }, id.Peek
		}
	}
	many := func(build func(ids *ui.Signal[[]string])) turnCase {
		return func() (func(), func() string) {
			ids := set()
			return func() { build(ids) }, func() string { return fmt.Sprint(ids.Peek()) }
		}
	}
	abc := options("a", "A", "b", "B", "c", "C")
	for name, tc := range map[string]struct {
		mk   turnCase
		tabs int
		key  ui.Key
	}{
		"Toggle":   {flag(func(on *ui.Signal[bool]) { input.Toggle("Mute", on, input.ToggleOptions{}) }), 1, ui.KeySpace},
		"Switch":   {flag(func(on *ui.Signal[bool]) { input.Switch("Sound", on, input.SwitchOptions{}) }), 1, ui.KeySpace},
		"Checkbox": {flag(func(on *ui.Signal[bool]) { input.Checkbox("Hard", on) }), 1, ui.KeySpace},
		"Radio": {one(func(id *ui.Signal[string]) {
			input.Radio("A", "a", id)
			input.Radio("B", "b", id)
		}), 2, ui.KeySpace},
		"RadioGroup": {one(func(id *ui.Signal[string]) { input.RadioGroup(abc, id, input.RadioGroupOptions{}) }), 1, ui.KeyDown},
		"Rating": {func() (func(), func() string) {
			v := ui.NewSignal(2)
			return func() { input.Rating("Stars", v, input.RatingOptions{}) }, func() string { return fmt.Sprint(v.Peek()) }
		}, 1, ui.KeyRight},
		"CheckboxGroup": {many(func(ids *ui.Signal[[]string]) { input.CheckboxGroup("All", abc, ids) }), 1, ui.KeySpace},
		"ToggleGroup":   {many(func(ids *ui.Signal[[]string]) { input.ToggleGroup(abc, ids, input.ToggleGroupOptions{}) }), 1, ui.KeySpace},
		"Segmented":     {one(func(id *ui.Signal[string]) { input.Segmented("View", abc, id) }), 1, ui.KeyRight},
		"SlotPicker":    {one(func(id *ui.Signal[string]) { input.SlotPicker("Reel", id, abc) }), 1, ui.KeyDown},
	} {
		for _, veil := range []bool{false, true} {
			build, value := tc.mk()
			w := view(t, 400, 300, build)
			for range tc.tabs {
				w.Key(0, ui.KeyTab)
			}
			before := value()
			uitest.Set(w, w.Inert, veil)
			w.Key(0, tc.key)
			if turned := value() != before; turned == veil {
				t.Errorf("%s: veiled %v, the key turned %s to %s", name, veil, before, value())
			}
			if !veil {
				continue
			}
			// The focus comes back with the veil's end.
			uitest.Set(w, w.Inert, false)
			w.Frame()
			w.Key(0, tc.key)
			if value() == before {
				t.Errorf("%s: after the veil the key turned nothing", name)
			}
		}
	}
}

func TestVeilHoldsAReel(t *testing.T) {
	id := ui.NewSignal("sp")
	w := view(t, 400, 200, func() { input.SlotPicker("Reel", id, seasons) })
	p := middle(w.Find("Reel"))
	uitest.Set(w, w.Inert, true)
	w.Scroll(p, 0, 40)
	if id.Peek() != "sp" {
		t.Fatalf("the wheel turned a veiled reel to %q", id.Peek())
	}
	uitest.Set(w, w.Inert, false)
	w.Scroll(p, 0, 40)
	if id.Peek() != "su" {
		t.Fatalf("the wheel turned the reel to %q", id.Peek())
	}
	down := func(y float32) ui.Point { return ui.Point{X: p.X, Y: p.Y + y} }
	w.Press(p, 0)
	w.MoveTo(down(-40))
	moved := id.Peek()
	if moved != "au" {
		t.Fatalf("the drag gave %q", moved)
	}
	uitest.Set(w, w.Inert, true)
	w.MoveTo(down(-80))
	uitest.Set(w, w.Inert, false)
	w.MoveTo(down(-120))
	w.Release(down(-120))
	if id.Peek() != moved {
		t.Errorf("a drag cut off by the veil went on to %q", id.Peek())
	}
}
