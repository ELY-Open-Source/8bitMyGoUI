package feedback_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestAlertAndBannerReportClicks(t *testing.T) {
	closed, action, dismissed := 0, "", 0
	tt := view(t, 500, 300, false, func() {
		feedback.Alert("Low HP", "Drink a potion.", feedback.AlertOptions{Kind: feedback.Danger, Closable: true, OnClose: func() { closed++ }})
		feedback.Banner("New quest!", feedback.BannerOptions{Kind: feedback.Info, Actions: []input.Option{{ID: "view", Label: "VIEW"}},
			OnAction: func(id string) { action = id }, Dismissable: true, OnDismiss: func() { dismissed++ }})
	})
	if count(slots(t, tt.Image(), tt.Find("Low HP")), pixel.Bad) == 0 {
		t.Fatal("a danger alert shows no Bad")
	}
	tt.Click("CLOSE")
	tt.Click("VIEW")
	if closed != 1 || action != "view" || dismissed != 0 {
		t.Fatalf("closed %d, action %q, dismissed %d", closed, action, dismissed)
	}
	tt = view(t, 500, 100, false, func() {
		feedback.Banner("New quest!", feedback.BannerOptions{Dismissable: true, OnDismiss: func() { dismissed++ }})
	})
	tt.Click("CLOSE")
	if dismissed != 1 {
		t.Fatal("the banner's × did not dismiss it")
	}
}

func TestAlertFollowsItsWords(t *testing.T) {
	title, message := ui.NewSignal("Low HP"), ui.NewSignal("Drink.")
	tt := view(t, 500, 300, false, func() { feedback.Alert(title, message, feedback.AlertOptions{}) })
	high := tt.Find("Low HP").H
	uitest.Set(tt, title, "No HP")
	uitest.Set(tt, message, "Drink a potion.\nThen another.\nAnd one more.")
	if got := tt.Find("No HP").H; got <= high {
		t.Fatalf("the alert did not grow: %v then %v", high, got)
	}
}

func TestBannerTwinActionsPanic(t *testing.T) {
	uitest.MustPanic(t, `feedback: Banner "B" duplicate key go (keys must be unique)`, func() {
		view(t, 100, 100, false, func() {
			feedback.Banner("B", feedback.BannerOptions{Actions: []input.Option{{ID: "go", Label: "A"}, {ID: "go", Label: "B"}}})
		})
	})
}

func TestEmptyStateAction(t *testing.T) {
	acted := 0
	tt := view(t, 400, 300, false, func() {
		feedback.EmptyState("Your bag is empty.", feedback.EmptyStateOptions{Action: "SHOP", OnAction: func() { acted++ }})
	})
	tt.Find("NO ITEMS")
	tt.Click("SHOP")
	if acted != 1 {
		t.Fatal("the action did not report")
	}
}

func TestErrorStateCountsDownAndContinues(t *testing.T) {
	cont := 0
	tt := view(t, 600, 500, true, func() {
		feedback.ErrorState("The slime won.", feedback.ErrorStateOptions{OnContinue: func() { cont++ }})
	})
	tt.Find("CONTINUE? 9")
	wait(tt, 3*time.Second)
	tt.Find("CONTINUE? 6")
	wait(tt, 10*time.Second)
	tt.Find("CONTINUE? 0")
	tt.Click("CONTINUE")
	if cont != 1 {
		t.Fatal("CONTINUE did not report Continue")
	}
}

func TestSuccessStateStarsPopInTurn(t *testing.T) {
	stars := func(reduce bool, d time.Duration) int {
		tt := view(t, 600, 400, reduce, func() {
			feedback.SuccessState("All coins found.", feedback.SuccessStateOptions{Stars: 3})
		})
		wait(tt, d)
		return count(slots(t, tt.Image(), tt.Find("STAGE CLEAR!")), pixel.Warn)
	}
	early, late := stars(false, 300*time.Millisecond), stars(false, 2*time.Second)
	if early == 0 || early >= late {
		t.Fatalf("stars did not pop in turn: %d then %d", early, late)
	}
	if stars(true, 0) != late {
		t.Fatal("Reduce Motion did not show every star at once")
	}
}

func TestInlineMessageMarks(t *testing.T) {
	tt := view(t, 400, 100, false, func() {
		feedback.InlineMessage("Name taken", feedback.InlineMessageOptions{Kind: feedback.Danger})
		feedback.InlineMessage("Looks good", feedback.InlineMessageOptions{Kind: feedback.Success})
	})
	bad, good := slots(t, tt.Image(), tt.Find("Name taken")), slots(t, tt.Image(), tt.Find("Looks good"))
	if count(bad, pixel.Bad) == 0 || count(good, pixel.Good) == 0 {
		t.Fatal("marks do not take their kind's slot")
	}
	// The mark is the first seven dots across.
	mark := func(l string, ink pixel.Slot) (out []bool) {
		r := tt.Find(l)
		for _, v := range slots(t, tt.Image(), ui.Rect{X: r.X, Y: r.Y, W: 14, H: r.H}) {
			out = append(out, v == ink)
		}
		return out
	}
	if equal(mark("Name taken", pixel.Bad), mark("Looks good", pixel.Good)) {
		t.Fatal("✓ and ! look alike")
	}
}

func TestToastsQueueExpireAndAct(t *testing.T) {
	q := ui.NewSignalFunc([]feedback.Toast{{ID: "1", Message: "one"}, {ID: "2", Message: "two"},
		{ID: "3", Message: "three", For: 5 * time.Second}, {ID: "4", Message: "four", Action: "UNDO"}}, nil)
	acted := ""
	tt := view(t, 500, 400, false, func() {
		feedback.Toasts(q, feedback.ToastsOptions{OnAction: func(id string) { acted = id }})
	})
	tt.Frame()
	// Toasts sit centered, at the bottom, 200 dots wide.
	if r := tt.Find("three"); r.X != 50 || r.W != 400 || r.Y+r.H != 400-16 {
		t.Fatalf("the last toast is at %+v", r)
	}
	tt.Find("one")
	if tt.Shows("four") || len(q.Peek()) != 4 {
		t.Fatal("more than three toasts showed")
	}
	wait(tt, 3*time.Second)
	tt.Find("three")
	tt.Find("four")
	if tt.Shows("one") || len(q.Peek()) != 2 {
		t.Fatalf("toasts did not leave on time: %d left", len(q.Peek()))
	}
	tt.Click("UNDO")
	if acted != "4" || len(q.Peek()) != 1 || tt.Shows("four") {
		t.Fatalf("the action did not report or clear its toast: %q, %d left", acted, len(q.Peek()))
	}
	wait(tt, 3*time.Second)
	if len(q.Peek()) != 0 || tt.Shows("three") {
		t.Fatal("a five-second toast outlived its time")
	}
}

func TestToastsFollowTheQueue(t *testing.T) {
	q := ui.NewSignalFunc[[]feedback.Toast](nil, nil)
	closed := ""
	tt := view(t, 500, 400, false, func() {
		feedback.Toasts(q, feedback.ToastsOptions{OnClose: func(id string) { closed = id }})
	})
	uitest.Set(tt, q, []feedback.Toast{{ID: "a", Message: "first", Action: "UNDO"}})
	tt.Find("first")
	uitest.Set(tt, q, []feedback.Toast{{ID: "a", Message: "changed", Action: "UNDO"}})
	if tt.Shows("first") || !tt.Shows("changed") {
		t.Fatalf("the toast did not follow: %q", tt.Texts())
	}
	// Escape with the focus in it is the user's closing.
	for range 3 {
		if tt.Focused("UNDO") {
			break
		}
		tt.Key(0, ui.KeyTab)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if closed != "a" || len(q.Peek()) != 0 || tt.Shows("changed") {
		t.Fatalf("Escape: closed %q, %d left", closed, len(q.Peek()))
	}
	closed = ""
	uitest.Set(tt, q, []feedback.Toast{{ID: "b", Message: "second"}})
	uitest.Set(tt, q, nil)
	if tt.Shows("second") || closed != "" {
		t.Fatalf("the app's own removal: shows %v, closed %q", tt.Shows("second"), closed)
	}
}

func TestToastsGoWithTheirBranch(t *testing.T) {
	on := ui.NewSignal(true)
	q := ui.NewSignalFunc([]feedback.Toast{{ID: "a", Message: "kept"}}, nil)
	tt := view(t, 500, 400, false, func() {
		pixel.Show(on, func() { feedback.Toasts(q, feedback.ToastsOptions{}) })
	})
	tt.Frame()
	tt.Find("kept")
	uitest.Set(tt, on, false)
	tt.Frame()
	if tt.Shows("kept") || len(q.Peek()) != 1 {
		t.Fatal("the toast stayed without its component")
	}
}

func TestToastPanics(t *testing.T) {
	ran := 0
	for want, list := range map[string][]feedback.Toast{
		"feedback: Toast For is negative":                        {{ID: "a", For: -1}},
		"feedback: Toasts duplicate key a (keys must be unique)": {{ID: "a"}, {ID: "a"}},
	} {
		ran++
		uitest.MustPanic(t, want, func() {
			view(t, 300, 200, false, func() { feedback.Toasts(ui.NewSignalFunc(list, nil), feedback.ToastsOptions{}) })
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestContinuePromptAnswersOrTimesOut(t *testing.T) {
	var yes, no, timedOut int
	o := feedback.ContinuePromptOptions{Seconds: 5, OnYes: func() { yes++ }, OnNo: func() { no++ }, OnTimeout: func() { timedOut++ }}
	tt := view(t, 400, 400, false, func() { feedback.ContinuePrompt(o) })
	tt.Find("5")
	wait(tt, 2*time.Second)
	tt.Find("3")
	wait(tt, 4*time.Second)
	wait(tt, time.Second)
	tt.Click("YES")
	if timedOut != 1 || yes != 0 || no != 0 {
		t.Fatalf("timed out %d times; YES after time counted %d", timedOut, yes)
	}
	o.Seconds, timedOut = 0, 0
	tt = view(t, 400, 400, false, func() { feedback.ContinuePrompt(o) })
	tt.Click("YES")
	wait(tt, 20*time.Second)
	// The number stands where the answer stopped it.
	tt.Find("10")
	if yes != 1 || timedOut != 0 {
		t.Fatalf("YES counted %d, then timed out %d", yes, timedOut)
	}
}

func TestTwinToastsBothShow(t *testing.T) {
	q := ui.NewSignalFunc([]feedback.Toast{{ID: "a", Message: "same"}, {ID: "b", Message: "same"}}, nil)
	tt := view(t, 500, 300, false, func() { feedback.Toasts(q, feedback.ToastsOptions{}) })
	tt.Frame()
	n := 0
	for _, s := range tt.Texts() {
		if s == "same" {
			n++
		}
	}
	// Each toast and its text both carry the message.
	if n != 4 {
		t.Fatalf("%d labels for two twin toasts: %q", n, tt.Texts())
	}
}

func TestDisabledFeedbackButtonsDoNothing(t *testing.T) {
	events := 0
	on := func() { events++ }
	id := func(string) { events++ }
	q := ui.NewSignalFunc([]feedback.Toast{{ID: "a", Message: "dropped", Action: "UNDO"}}, nil)
	tt := view(t, 800, 2000, false, func() {
		feedback.Alert("A", "a", feedback.AlertOptions{Closable: true, OnClose: on}).Disabled(true)
		feedback.Banner("B", feedback.BannerOptions{Actions: []input.Option{{ID: "go", Label: "GO"}}, OnAction: id}).Disabled(true)
		feedback.EmptyState("E", feedback.EmptyStateOptions{Action: "SHOP", OnAction: on}).Disabled(true)
		feedback.ErrorState("X", feedback.ErrorStateOptions{OnContinue: on}).Disabled(true)
		feedback.ContinuePrompt(feedback.ContinuePromptOptions{OnYes: on}).Disabled(true)
		feedback.Toasts(q, feedback.ToastsOptions{Disabled: pixel.Fixed(true), OnAction: id})
	})
	tt.Frame()
	for _, l := range []string{"CLOSE", "GO", "SHOP", "CONTINUE", "YES", "UNDO"} {
		tt.Click(l)
	}
	if events != 0 {
		t.Fatalf("disabled buttons reported %d events", events)
	}
}
