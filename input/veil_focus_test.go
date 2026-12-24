package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestMultiSelectGivesPopupFocusBackAfterAVeil(t *testing.T) {
	chosen, inert := ui.NewSignalFunc([]string{}, slices.Equal[[]string]), ui.NewSignal(false)
	w := view(t, 400, 300, func() {
		veiled(inert, func() {
			input.MultiSelect("Party", chosen, []input.Option{{ID: "m", Label: "Mage"}, {ID: "r", Label: "Rogue"}}, input.MultiSelectOptions{})
		})
		pixel.Text("Elsewhere", pixel.TextOptions{})
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyDown)
	// Focus on Mage, not the root that holds everything.
	if !w.Focused("Mage") || w.Focused("Elsewhere") {
		t.Fatalf("focus is not in the popup: %q", w.Texts())
	}
	uitest.Set(w, inert, true)
	w.Frame()
	uitest.Set(w, inert, false)
	w.Frame()
	w.Key(0, ui.KeyDown)
	if !w.HasText("Rogue") {
		t.Fatal("the field did not get its focus back after the veil")
	}
}
