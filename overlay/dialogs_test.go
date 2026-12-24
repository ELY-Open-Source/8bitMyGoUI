package overlay_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
)

func TestDialogClosesAndHandsFocusBack(t *testing.T) {
	open, got, closed := sig(false), []string{}, 0
	w := view(t, 640, 400, false, func() {
		btn("OPEN", func() { open.Set(true) })
		overlay.Dialog("Save game?", open, overlay.DialogOptions{Actions: acts("LATER", "SAVE"),
			OnAction: func(id string) { got = append(got, id) }, OnClose: func() { closed++ }}, func() { say("Slot 1 is free.") })
	})
	w.Click("OPEN")
	if !w.Shows("Slot 1 is free.") {
		t.Fatal("the dialog did not open")
	}
	w.Click("SAVE")
	if open.Peek() || !slices.Equal(got, []string{"SAVE"}) || w.Shows("Slot 1 is free.") {
		t.Fatalf("SAVE left open %v, actions %q", open.Peek(), got)
	}
	if !w.Focused("OPEN") {
		t.Fatal("closing did not hand the focus back")
	}
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyEscape)
	if open.Peek() || closed != 1 {
		t.Fatalf("Escape left open %v, %d closes", open.Peek(), closed)
	}
	w.Dots().Keep()
}

func TestAlertDialogEnterPressesDefault(t *testing.T) {
	open, got := sig(true), ""
	o := overlay.AlertDialogOptions{Buttons: acts("NO", "HEAL"), Default: 1, OnAction: func(id string) { got = id }}
	w := view(t, 640, 400, false, func() { overlay.AlertDialog("Low HP", "Heal before the boss?", open, o) })
	w.Key(0, ui.KeyEnter)
	if open.Peek() || got != "HEAL" {
		t.Fatalf("Enter pressed %q, open %v", got, open.Peek())
	}
	open.Set(true)
	w.Frame()
	w.Click("NO")
	if open.Peek() || got != "NO" {
		t.Fatalf("NO pressed %q", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("a Default past the buttons did not panic")
		}
	}()
	view(t, 100, 100, false, func() { overlay.AlertDialog("x", "y", open, overlay.AlertDialogOptions{Default: 1}) })
}

func TestConfirmDialogStartsOnNo(t *testing.T) {
	open, yes, no := sig(true), 0, 0
	w := view(t, 640, 400, false, func() {
		overlay.ConfirmDialog("Drop the sword?", open, overlay.ConfirmDialogOptions{
			OnAction: func(id string) {
				if id == "yes" {
					yes++
				} else {
					no++
				}
			},
			OnClose: func() { no++ },
		})
	})
	if !w.Shows("ARE YOU SURE?") {
		t.Fatalf("texts %q", w.Texts())
	}
	w.Key(0, ui.KeyEnter)
	if open.Peek() || yes != 0 || no != 1 {
		t.Fatalf("Enter on the start gave yes %d no %d", yes, no)
	}
	open.Set(true)
	w.Frame()
	w.Key(0, ui.KeyUp)
	w.Key(0, ui.KeyEnter)
	if open.Peek() || yes != 1 {
		t.Fatalf("Up, Enter gave yes %d", yes)
	}
	open.Set(true)
	w.Frame()
	w.Click("YES")
	w.Frame()
	open.Set(true)
	w.Frame()
	w.Key(0, ui.KeyEscape)
	if yes != 2 || no != 2 {
		t.Fatalf("click YES then Escape gave yes %d no %d", yes, no)
	}
	w.Dots().Keep()
}

func TestChoicePromptTakesDigitsArrowsAndClicks(t *testing.T) {
	open, chosen, canceled := sig(true), "", 0
	w := view(t, 640, 400, false, func() {
		overlay.ChoicePrompt("A slime appears!", acts("Fight", "Talk", "Flee"), open, overlay.ChoicePromptOptions{
			OnAction: func(id string) { chosen = id }, OnClose: func() { canceled++ }})
	})
	w.Key(0, ui.Key3)
	if open.Peek() || chosen != "Flee" {
		t.Fatalf("3 chose %q", chosen)
	}
	open.Set(true)
	w.Frame()
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeySpace)
	if chosen != "Talk" {
		t.Fatalf("Down, Space chose %q", chosen)
	}
	open.Set(true)
	w.Frame()
	w.Click("Flee")
	open.Set(true)
	w.Frame()
	w.Key(0, ui.KeyEscape)
	if chosen != "Flee" || canceled != 1 || open.Peek() {
		t.Fatalf("click Flee, Escape: chosen %q, %d cancels", chosen, canceled)
	}
}

func TestPauseMenuResumesAndChooses(t *testing.T) {
	paused, chosen := sig(true), ""
	w := view(t, 640, 400, false, func() {
		overlay.PauseMenu(paused, overlay.PauseMenuOptions{OnAction: func(id string) { chosen = id }})
	})
	if !w.Shows("PAUSED") {
		t.Fatalf("texts %q", w.Texts())
	}
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if !paused.Peek() || chosen != "options" {
		t.Fatalf("OPTIONS left paused %v, chosen %q", paused.Peek(), chosen)
	}
	w.Key(0, ui.KeyEscape)
	if paused.Peek() || chosen != "resume" {
		t.Fatalf("Escape left paused %v, chosen %q", paused.Peek(), chosen)
	}
	w.Dots().Keep()
}

func TestPromptDialogSubmitsAndCancels(t *testing.T) {
	open, name, sent, canceled := sig(true), sig(""), 0, 0
	w := view(t, 640, 400, false, func() {
		overlay.PromptDialog("ENTER YOUR NAME", name, open, overlay.PromptDialogOptions{MaxLength: 8, OnAction: func(id string) {
			if id == "ok" {
				sent++
			} else {
				canceled++
			}
		}})
	})
	w.Type("LINK")
	w.Key(0, ui.KeyEnter)
	if open.Peek() || name.Peek() != "LINK" || sent != 1 {
		t.Fatalf("typing, Enter left %q, open %v, %d sent", name.Peek(), open.Peek(), sent)
	}
	name.Set("ZELDA")
	open.Set(true)
	w.Frame()
	if info, ok := w.AccessByRole(ui.RoleTextField, "ENTER YOUR NAME"); !ok || info.Value != "ZELDA" {
		t.Fatalf("a set value does not show: %v %q", ok, info.Value)
	}
	w.Click("CANCEL")
	if open.Peek() || canceled != 1 {
		t.Fatalf("CANCEL left open %v, %d cancels", open.Peek(), canceled)
	}
}

func TestProgressDialogCancels(t *testing.T) {
	open, canceled := sig(true), 0
	w := view(t, 640, 400, false, func() {
		overlay.ProgressDialog("Saving", 0.5, open, overlay.ProgressDialogOptions{OnAction: func(string) { canceled++ }})
	})
	if !w.Shows("Saving") {
		t.Fatalf("texts %q", w.Texts())
	}
	w.Click("CANCEL")
	if open.Peek() || canceled != 1 {
		t.Fatalf("CANCEL left open %v", open.Peek())
	}
	w.Dots().Keep()
}

func TestOffDialogsTakeNoAnswers(t *testing.T) {
	for _, inert := range []bool{false, true} {
		disabled := func() bool { return !inert }
		open, taken := sig(true), ""
		take := func(id string) { taken = id }
		w := view(t, 640, 400, inert, func() {
			overlay.Dialog("Quest", open, overlay.DialogOptions{Actions: acts("ACCEPT"), Disabled: disabled, OnAction: take}, func() {})
		})
		w.ClickAt(w.Find("ACCEPT").Center())
		if taken != "" || !open.Peek() {
			t.Fatalf("inert %v: a dialog took action %q", inert, taken)
		}
		alert := sig(true)
		w = view(t, 640, 400, inert, func() {
			overlay.AlertDialog("Warn", "Careful.", alert, overlay.AlertDialogOptions{Disabled: disabled, OnAction: take})
		})
		w.Key(0, ui.KeyEnter)
		w.ClickAt(w.Find("OK").Center())
		if taken != "" || !alert.Peek() {
			t.Fatalf("inert %v: an alert took button %q", inert, taken)
		}
	}
}

func TestInertMenusTakeNoPicks(t *testing.T) {
	open, paused, picked := sig(true), sig(true), ""
	w := view(t, 640, 400, true, func() {
		overlay.ChoicePrompt("Go?", acts("Yes", "No"), open, overlay.ChoicePromptOptions{OnAction: func(id string) { picked = id }})
	})
	w.Key(0, ui.Key1)
	w.ClickAt(w.Find("No").Center())
	w2 := view(t, 640, 400, true, func() {
		overlay.PauseMenu(paused, overlay.PauseMenuOptions{OnAction: func(id string) { picked = id }})
	})
	w2.ClickAt(w2.Find("QUIT").Center())
	if picked != "" || !open.Peek() {
		t.Fatalf("inert menus picked %q", picked)
	}
}

func TestDisabledMenusAndPromptsTakeNoAnswers(t *testing.T) {
	open, sure, paused, prompt, name, picked := sig(true), sig(true), sig(true), sig(true), sig(""), ""
	take := func(id string) { picked = id }
	w := view(t, 640, 400, false, func() {
		overlay.ChoicePrompt("Go?", acts("Yes", "No"), open, overlay.ChoicePromptOptions{Disabled: on, OnAction: take})
	})
	w.Key(0, ui.Key1)
	w = view(t, 640, 400, false, func() {
		overlay.ConfirmDialog("Sure?", sure, overlay.ConfirmDialogOptions{Disabled: on, OnAction: take})
	})
	w.ClickAt(w.Find("YES").Center())
	w = view(t, 640, 400, false, func() {
		overlay.PauseMenu(paused, overlay.PauseMenuOptions{Disabled: on, OnAction: take})
	})
	w.ClickAt(w.Find("QUIT").Center())
	w = view(t, 640, 400, false, func() {
		overlay.PromptDialog("NAME", name, prompt, overlay.PromptDialogOptions{Disabled: on, OnAction: take})
	})
	w.Type("AB")
	w.ClickAt(w.Find("OK").Center())
	if picked != "" || name.Peek() != "" || !open.Peek() || !sure.Peek() || !prompt.Peek() {
		t.Fatalf("disabled answers: picked %q name %q", picked, name.Peek())
	}
}

func TestFocusComesBackAfterAnOffSpellInADialog(t *testing.T) {
	open, got := sig(true), ""
	w := view(t, 640, 400, false, func() {
		overlay.Dialog("Quest", open, overlay.DialogOptions{Actions: acts("ACCEPT"), OnAction: func(id string) { got = id }}, func() {})
	})
	w.Key(0, ui.KeyTab)
	if !w.Focused("ACCEPT") {
		t.Fatal("Tab did not reach ACCEPT")
	}
	w.Inert.Set(true)
	w.Frame()
	w.Inert.Set(false)
	w.Frame()
	w.Frame()
	w.Key(0, ui.KeyEnter)
	if got != "ACCEPT" {
		t.Fatalf("Enter after the veil gave action %q", got)
	}
	disabled, chosen, choice := sig(false), "", sig(true)
	w = view(t, 640, 400, false, func() {
		overlay.ChoicePrompt("Go?", acts("Yes", "No"), choice, overlay.ChoicePromptOptions{Disabled: disabled.Get, OnAction: func(id string) { chosen = id }})
	})
	disabled.Set(true)
	w.Frame()
	disabled.Set(false)
	w.Frame()
	w.Frame()
	w.Key(0, ui.KeyEnter)
	if chosen != "Yes" {
		t.Fatalf("Enter after a disabled spell chose %q", chosen)
	}
	name, prompt := sig(""), sig(true)
	w = view(t, 640, 400, false, func() {
		overlay.PromptDialog("NAME", name, prompt, overlay.PromptDialogOptions{Disabled: disabled.Get})
	})
	disabled.Set(true)
	w.Frame()
	disabled.Set(false)
	w.Frame()
	w.Frame()
	w.Type("AB")
	if name.Peek() != "AB" {
		t.Fatalf("typing after a disabled spell gave %q", name.Peek())
	}
}
