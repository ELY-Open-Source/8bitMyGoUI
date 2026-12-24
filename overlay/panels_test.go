package overlay_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestDrawerSlidesInInSteps(t *testing.T) {
	open, closed := sig(false), 0
	w := view(t, 640, 400, false, func() {
		btn("MENU", func() { open.Set(true) })
		overlay.Drawer("Menu", open, overlay.DrawerOptions{Side: display.Right, Size: 100, OnClose: func() { closed++ }}, func() { say("Items") })
	})
	w.Click("MENU")
	if !open.Peek() {
		t.Fatal("MENU did not open it")
	}
	var xs []float32
	for range 5 {
		xs = append(xs, w.Find("Items").X)
		// Advance ends on one more 16 ms frame.
		w.Advance(54 * time.Millisecond)
	}
	// Four 50-pixel steps, then rest at 640-200+16.
	want := []float32{456 + 200, 456 + 150, 456 + 100, 456 + 50, 456}
	for i := range want {
		if xs[i] != want[i] {
			t.Fatalf("x by step %v, want %v", xs, want)
		}
	}
	w.Dots().Keep()
	w.Key(0, ui.KeyEscape)
	if open.Peek() || closed != 1 {
		t.Fatal("Escape left it open")
	}
	left := sig(true)
	w = view(t, 640, 400, false, func() {
		overlay.Drawer("Menu", left, overlay.DrawerOptions{Side: display.Left, Size: 100}, func() { say("Items") })
	})
	if x := w.Find("Items").X; x != 16 {
		t.Fatalf("a left drawer opened at %v", x)
	}
}

func TestDrawerOpenedUnderReduceMotionNeverSlides(t *testing.T) {
	open := sig(false)
	w := view(t, 640, 400, false, func() {
		overlay.Drawer("Menu", open, overlay.DrawerOptions{Side: display.Right, Size: 100}, func() { say("Items") })
	})
	w.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	open.Set(true)
	// At rest the panel's text sits at 640-200+16.
	for _, reduce := range []bool{true, false} {
		w.SetPreferences(ui.Preferences{ReduceMotion: reduce, TextScale: 1})
		w.Frame()
		if x := w.Find("Items").X; x != 456 {
			t.Fatalf("reduce %v: the drawer's text is at %v", reduce, x)
		}
	}
}

func TestSheetClosesOnALongPull(t *testing.T) {
	open, closed := sig(true), 0
	w := view(t, 640, 400, false, func() {
		overlay.Sheet("Options", open, overlay.SheetOptions{Height: 120, OnClose: func() { closed++ }}, func() { say("Sound: ON") })
	})
	// The bar tops the sheet, which is 240 pixels.
	top := float32(400 - 240)
	w.Press(ui.Point{X: 320, Y: top + 8}, 0)
	w.MoveTo(ui.Point{X: 320, Y: top + 40})
	w.Release(ui.Point{X: 320, Y: top + 40})
	if !open.Peek() || w.Find("Sound: ON").Y > top+40 {
		t.Fatal("a short pull closed or moved the sheet")
	}
	w.Press(ui.Point{X: 320, Y: top + 8}, 0)
	w.MoveTo(ui.Point{X: 320, Y: top + 60})
	w.MoveTo(ui.Point{X: 320, Y: top + 120})
	w.Release(ui.Point{X: 320, Y: top + 120})
	if open.Peek() || closed != 1 {
		t.Fatalf("a long pull left open %v", open.Peek())
	}
}

type scene struct{ id, name string }

func scenes() []scene { return []scene{{"a", "Castle"}, {"b", "Cave"}, {"c", "Coast"}} }

func gallery(at *ui.Signal[string], open *ui.Signal[bool], o overlay.LightboxOptions) {
	overlay.Lightbox("Gallery", scenes(), func(s scene) string { return s.id }, at, open, o, func(s scene) { say(s.name) })
}

func TestLightboxTurnsWrapsAndCloses(t *testing.T) {
	open, at, closed, changes := sig(true), sig("a"), 0, 0
	w := view(t, 640, 400, false, func() {
		gallery(at, open, overlay.LightboxOptions{OnChange: func() { changes++ }, OnClose: func() { closed++ }})
	})
	w.Key(0, ui.KeyLeft)
	if at.Peek() != "c" || !w.Shows("Coast") || !w.Shows("3 / 3") || changes != 1 {
		t.Fatalf("Left from the first went to %q, %d changes", at.Peek(), changes)
	}
	w.Click("NEXT")
	w.Key(0, ui.KeyRight)
	if at.Peek() != "b" || !w.Shows("Cave") {
		t.Fatalf("▶, Right went to %q", at.Peek())
	}
	w.Dots().Keep()
	uitest.Set(w, at, "c")
	if !w.Shows("Coast") || changes != 3 {
		t.Fatalf("a set picture did not show, %d changes", changes)
	}
	w.Click("CLOSE")
	if open.Peek() || closed != 1 {
		t.Fatal("× did not close it")
	}
}

func talk(pages []string, page *ui.Signal[int], o overlay.DialogueBoxOptions) ui.Element {
	return overlay.DialogueBox(pages, page, o)
}

func TestDialogueBoxTypesThenTurns(t *testing.T) {
	page, done, changes := sig(0), 0, 0
	pages := []string{"It is dangerous to go alone!", "Take this."}
	w := view(t, 640, 400, false, func() {
		talk(pages, page, overlay.DialogueBoxOptions{Name: "OLD MAN", Portrait: icon.User, OnDone: func() { done++ }}).OnChange(func() { changes++ })
	})
	r := w.Find("OLD MAN " + pages[0])
	w.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	if page.Peek() != 0 {
		t.Fatal("the first press turned the page before the text was out")
	}
	w.Key(0, ui.KeyEnter)
	if page.Peek() != 1 || !w.Shows("OLD MAN Take this.") || changes != 1 {
		t.Fatalf("Enter after the text left page %d, %d changes", page.Peek(), changes)
	}
	w.Advance(2 * time.Second)
	w.Key(0, ui.KeyEnter)
	if done != 1 || !w.Shows("OLD MAN Take this.") {
		t.Fatalf("Enter on the last page: done %d", done)
	}
	w.Dots().Keep()
	uitest.Set(w, page, 0)
	if !w.Shows("OLD MAN "+pages[0]) || changes != 1 {
		t.Fatalf("a set page did not show, %d changes", changes)
	}
}

func TestDialogueBoxUnderReduceMotionTurnsAtOnce(t *testing.T) {
	page := sig(0)
	w := view(t, 640, 400, false, func() { talk([]string{"One.", "Two.", "Three."}, page, overlay.DialogueBoxOptions{}) })
	w.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	w.Click("One.")
	w.Key(0, ui.KeyEnter)
	if page.Peek() != 2 {
		t.Fatalf("two presses under Reduce Motion reached page %d", page.Peek())
	}
}

func TestNotificationsExpireAndDismiss(t *testing.T) {
	queue := ui.NewSignalFunc([]overlay.Notification{{ID: "s", Title: "Saved", Text: "Slot 1."}, {ID: "l", Icon: icon.Mail, Title: "Letter", Text: "From mom.", For: 10 * time.Second}}, nil)
	dismissed, changes := "", 0
	w := view(t, 640, 400, false, func() {
		overlay.Notifications(queue, overlay.NotificationsOptions{OnDismiss: func(n overlay.Notification) { dismissed = n.Title }}).OnChange(func() { changes++ })
	})
	a, b := w.Find("Saved"), w.Find("Letter")
	if a.X+a.W != 640-16 || b.Y <= a.Y {
		t.Fatalf("cards at %v and %v", a, b)
	}
	w.Advance(6 * time.Second)
	if w.Shows("Saved") || len(queue.Peek()) != 1 || changes != 1 {
		t.Fatalf("the first card outlived five seconds: %d left, %d changes", len(queue.Peek()), changes)
	}
	w.Click("CLOSE")
	if dismissed != "Letter" || len(queue.Peek()) != 0 || changes != 2 {
		t.Fatalf("× dismissed %q, %d changes", dismissed, changes)
	}
	queue.Set([]overlay.Notification{{ID: "n", Title: "New", Text: "One."}})
	w.Frame()
	if !w.Shows("New") || changes != 2 {
		t.Fatalf("a set queue did not show, %d changes", changes)
	}
}

func TestKeyHintsDrawPadButtonsAndKeycaps(t *testing.T) {
	w := view(t, 640, 100, false, func() {
		overlay.KeyHints([]overlay.KeyHint{{ID: "a", Key: "A", Action: "CONFIRM"}, {ID: "s", Key: "START", Action: "MENU"}}, overlay.KeyHintsOptions{})
	})
	r := w.Find("A CONFIRM")
	if s := w.Dots().At((int(r.X)+18)/2, (int(r.Y)+int(r.H/2))/2); s != pixel.Ink {
		t.Fatalf("pad button is %v", s)
	}
	if !w.Shows("START") || !w.Shows("MENU") {
		t.Fatalf("texts %q", w.Texts())
	}
	w.Dots().Keep()
}

func TestTitleCardDithersInHoldsAndGoes(t *testing.T) {
	cue := sig(5)
	w := view(t, 320, 200, false, func() {
		ui.Box().Style(s.Size(300, s.Length(160))).Children(func() {
			overlay.TitleCard("WORLD 1-1", overlay.TitleCardOptions{Cue: cue.Get, Hold: time.Second})
		})
	})
	area := ui.Rect{X: 0, Y: 0, W: 300, H: 160}
	if n := count(w, area, pixel.Ink); n != 0 || w.Shows("WORLD 1-1") {
		t.Fatal("the card showed before its cue")
	}
	uitest.Set(w, cue, 6)
	var inks []int
	for range 4 {
		inks = append(inks, count(w, area, pixel.Ink))
		w.Advance(time.Second / 8)
	}
	if !(inks[0] < inks[1] && inks[1] < inks[2] && inks[2] < inks[3]) || !w.Shows("WORLD 1-1") {
		t.Fatalf("ink by step %v", inks)
	}
	w.Advance(2 * time.Second)
	if w.Shows("WORLD 1-1") || count(w, area, pixel.Ink) != 0 {
		t.Fatal("the card stayed past its hold")
	}
}

func TestOffDialogueBoxStaysPut(t *testing.T) {
	for _, inert := range []bool{false, true} {
		page := sig(0)
		w := view(t, 640, 400, inert, func() {
			el := talk([]string{"One.", "Two."}, page, overlay.DialogueBoxOptions{})
			if !inert {
				el.Disabled(true)
			}
		})
		w.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
		w.ClickAt(w.Find("One.").Center())
		w.ClickAt(w.Find("One.").Center())
		w.Key(0, ui.KeyEnter)
		if page.Peek() != 0 {
			t.Fatalf("inert %v: an off box turned to page %d", inert, page.Peek())
		}
	}
}

func TestSheetVanishesOnTheReleaseThatClosesIt(t *testing.T) {
	open := sig(true)
	w := view(t, 640, 400, false, func() {
		overlay.Sheet("Options", open, overlay.SheetOptions{Height: 120}, func() { say("Sound: ON") })
	})
	top := float32(400 - 240)
	w.Press(ui.Point{X: 320, Y: top + 8}, 0)
	w.MoveTo(ui.Point{X: 320, Y: top + 120})
	w.Release(ui.Point{X: 320, Y: top + 120})
	if open.Peek() || w.Shows("Sound: ON") {
		t.Fatal("the sheet stayed on screen after the pull closed it")
	}
}

func TestPanelsWithoutControlsTakeTheFocus(t *testing.T) {
	for _, kind := range []string{"drawer", "sheet", "dialog", "alert", "confirm", "choice", "pause", "prompt", "progress"} {
		open, opened := sig(false), 0
		w := view(t, 640, 400, false, func() {
			btn("OPEN", func() { open.Set(true); opened++ })
			body := func() { say("Just words.") }
			switch kind {
			case "drawer":
				overlay.Drawer("Menu", open, overlay.DrawerOptions{Side: display.Left}, body)
			case "sheet":
				overlay.Sheet("Menu", open, overlay.SheetOptions{}, body)
			case "dialog":
				overlay.Dialog("Menu", open, overlay.DialogOptions{}, body)
			case "alert":
				overlay.AlertDialog("Menu", "Hi.", open, overlay.AlertDialogOptions{Disabled: on})
			case "confirm":
				overlay.ConfirmDialog("Hi.", open, overlay.ConfirmDialogOptions{Disabled: on})
			case "choice":
				overlay.ChoicePrompt("Menu", acts("A"), open, overlay.ChoicePromptOptions{Disabled: on})
			case "pause":
				overlay.PauseMenu(open, overlay.PauseMenuOptions{Disabled: on})
			case "prompt":
				overlay.PromptDialog("Menu", sig(""), open, overlay.PromptDialogOptions{Disabled: on})
			case "progress":
				overlay.ProgressDialog("Menu", 0.5, open, overlay.ProgressDialogOptions{Disabled: on})
			}
		})
		w.Click("OPEN")
		w.Key(0, ui.KeyEnter)
		if opened != 1 || w.Focused("OPEN") {
			t.Fatalf("%s: Enter reached the opener behind it (%d opens)", kind, opened)
		}
	}
}

func TestOffSheetTakesNoPull(t *testing.T) {
	for _, inert := range []bool{false, true} {
		open := sig(true)
		w := view(t, 640, 400, inert, func() {
			overlay.Sheet("Options", open, overlay.SheetOptions{Height: 120, Disabled: func() bool { return !inert }}, func() {})
		})
		top := float32(400 - 240)
		w.Press(ui.Point{X: 320, Y: top + 8}, 0)
		w.MoveTo(ui.Point{X: 320, Y: top + 120})
		w.Release(ui.Point{X: 320, Y: top + 120})
		if !open.Peek() {
			t.Fatalf("inert %v: a pull closed an off sheet", inert)
		}
	}
}

func TestDisabledPanelsTakeNoClicks(t *testing.T) {
	open, at, saving, next := sig(true), sig("a"), sig(true), 0
	queue := ui.NewSignalFunc([]overlay.Notification{{ID: "s", Title: "Saved", Text: "Slot 1."}}, nil)
	w := view(t, 640, 400, false, func() { gallery(at, open, overlay.LightboxOptions{Disabled: on}) })
	w.Key(0, ui.KeyRight)
	w.ClickAt(w.Find("NEXT").Center())
	w.ClickAt(w.Find("CLOSE").Center())
	w = view(t, 640, 400, false, func() {
		overlay.ProgressDialog("Saving", 0.2, saving, overlay.ProgressDialogOptions{Disabled: on})
	})
	w.ClickAt(w.Find("CANCEL").Center())
	w = view(t, 640, 400, false, func() {
		ui.Column().Style(s.Padding(40), s.Align(s.Start)).Children(func() {
			b := btn("BAG", func() {})
			overlay.Coachmark(b, "Bag.", pixel.Fixed(1), pixel.Fixed(2), func() { next++ }).Disabled(true)
		})
		overlay.Notifications(queue, overlay.NotificationsOptions{}).Disabled(true)
	})
	w.ClickAt(w.Find("NEXT ▶").Center())
	w.ClickAt(w.Find("CLOSE").Center())
	if at.Peek() != "a" || !open.Peek() || !saving.Peek() || next != 0 || len(queue.Peek()) != 1 {
		t.Fatalf("disabled: at %q open %v saving %v next %d queue %d", at.Peek(), open.Peek(), saving.Peek(), next, len(queue.Peek()))
	}
}

func TestDialogueBoxKeepsItsSpeedOnS5Steps(t *testing.T) {
	for _, wait := range []time.Duration{900 * time.Millisecond, 1050 * time.Millisecond} {
		page := sig(0)
		// Thirty letters at the default thirty a second.
		pages := []string{"ABCDEFGHIJKLMNOPQRSTUVWXYZ1234", "NEXT"}
		w := view(t, 640, 400, false, func() { talk(pages, page, overlay.DialogueBoxOptions{}) })
		w.Advance(wait)
		r := w.Find(pages[0])
		w.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
		// A press on typed-out text turns the page.
		if turned := page.Peek() == 1; turned != (wait > time.Second) {
			t.Errorf("after %v a press left page %d", wait, page.Peek())
		}
	}
}

func TestPausedBlinksOnceASecond(t *testing.T) {
	paused := sig(true)
	w := view(t, 640, 400, false, func() { overlay.PauseMenu(paused, overlay.PauseMenuOptions{}) })
	var ink []int
	var past time.Duration
	for _, at := range []time.Duration{100, 350, 600} {
		w.Advance(at*time.Millisecond - past)
		past = at * time.Millisecond
		ink = append(ink, count(w, w.Find("PAUSED"), pixel.Back))
	}
	if ink[0] != ink[1] || ink[1] == ink[2] {
		t.Fatalf("PAUSED ink at .1, .35 and .6 s: %v", ink)
	}
}

func TestDialogueBoxSpeedHasACeiling(t *testing.T) {
	defer func() {
		if r := fmt.Sprint(recover()); !strings.HasPrefix(r, "overlay: DialogueBox CPS") {
			t.Fatalf("CPS 1001 gave %q", r)
		}
	}()
	view(t, 640, 400, false, func() { talk([]string{"HI"}, sig(0), overlay.DialogueBoxOptions{CPS: 1001}) })
}

func TestPanics(t *testing.T) {
	key := func(s scene) string { return s.id }
	pic := func(scene) {}
	for want, show := range map[string]func(){
		"overlay: Lightbox picture -1 of 3": func() { gallery(sig("z"), sig(false), overlay.LightboxOptions{}) },
		`overlay: Lightbox "G" duplicate key a (keys must be unique)`: func() {
			overlay.Lightbox("G", []scene{{"a", "x"}, {"a", "y"}}, key, sig("a"), sig(true), overlay.LightboxOptions{}, pic)
		},
		"overlay: KeyHints duplicate key a (keys must be unique)": func() {
			overlay.KeyHints([]overlay.KeyHint{{ID: "a"}, {ID: "a"}}, overlay.KeyHintsOptions{})
		},
		"overlay: Notifications duplicate key a (keys must be unique)": func() {
			overlay.Notifications(ui.NewSignalFunc([]overlay.Notification{{ID: "a"}, {ID: "a"}}, nil), overlay.NotificationsOptions{})
		},
		`overlay: ChoicePrompt "Q" duplicate key a (keys must be unique)`: func() {
			overlay.ChoicePrompt("Q", acts("a", "a"), sig(true), overlay.ChoicePromptOptions{})
		},
		"overlay: DialogueBox page 1 of 1": func() { talk([]string{"a"}, sig(1), overlay.DialogueBoxOptions{}) },
		"overlay: ChoicePrompt has no choices": func() {
			overlay.ChoicePrompt("Q", []overlay.Action{}, sig(false), overlay.ChoicePromptOptions{})
		},
		"overlay: TitleCard Hold is negative": func() { overlay.TitleCard("T", overlay.TitleCardOptions{Hold: -1}) },
		"overlay: Notification For is negative": func() {
			overlay.Notifications(ui.NewSignalFunc([]overlay.Notification{{ID: "a", For: -1}}, nil), overlay.NotificationsOptions{})
		},
		`overlay: Popconfirm "X" requires non-nil onConfirm`: func() { overlay.Popconfirm("X", "?", nil, overlay.PopconfirmOptions{}) },
		`overlay: Drawer "M" requires non-nil open`:          func() { overlay.Drawer("M", nil, overlay.DrawerOptions{}, func() {}) },
		"overlay: unknown Drawer Side":                       func() { overlay.Drawer("M", sig(false), overlay.DrawerOptions{Side: 9}, func() {}) },
	} {
		uitest.MustPanic(t, want, func() { uitest.Open(t, 200, 200, uitest.Options{}, show) })
	}
}
