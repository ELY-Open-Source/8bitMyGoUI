package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
)

func TestCheckboxIgnoresAKeyAsItTurnsOff(t *testing.T) {
	for _, inert := range []bool{false, true} {
		on, off, changed := ui.NewSignal(false), ui.NewSignal(false), false
		w := view(t, 300, 100, func() {
			input.Checkbox("Box", on).Disabled(off).OnChange(func() { changed = true })
		})
		w.Key(0, ui.KeyTab)
		// Space, sent while on, lands as the box turns off.
		if inert {
			w.Inert.Set(true)
		} else {
			off.Set(true)
		}
		w.Key(0, ui.KeySpace)
		if on.Peek() || changed {
			t.Errorf("inert %v: Space turned the box to %v, changed %v", inert, on.Peek(), changed)
		}
	}
}
