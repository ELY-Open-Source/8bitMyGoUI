package overlay_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
)

func TestDialogsHandTheFocusBack(t *testing.T) {
	kinds := map[string]func(open *ui.Signal[bool]){
		"confirm": func(open *ui.Signal[bool]) { overlay.ConfirmDialog("Sure?", open, overlay.ConfirmDialogOptions{}) },
		"choice": func(open *ui.Signal[bool]) {
			overlay.ChoicePrompt("Pick", acts("A", "B"), open, overlay.ChoicePromptOptions{})
		},
		"prompt": func(open *ui.Signal[bool]) {
			overlay.PromptDialog("Name", sig(""), open, overlay.PromptDialogOptions{})
		},
		"pause": func(open *ui.Signal[bool]) { overlay.PauseMenu(open, overlay.PauseMenuOptions{}) },
	}
	for name, show := range kinds {
		open := sig(false)
		w := view(t, 500, 400, false, func() {
			btn("Opener", func() { open.Set(true) })
			show(open)
		})
		w.Click("Opener")
		if !open.Peek() || w.Focused("Opener") {
			t.Fatalf("%s: did not open with the focus inside", name)
		}
		w.Key(0, ui.KeyEscape)
		if open.Peek() || !w.Focused("Opener") {
			t.Fatalf("%s: Escape left it open or the focus lost", name)
		}
	}
}
