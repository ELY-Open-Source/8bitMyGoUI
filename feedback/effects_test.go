package feedback_test

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	boxed   = style.Of(style.Width(40), style.Height(20))
	boxed20 = style.Of(style.Width(20), style.Height(20))
)

func TestCountUpStepsOrJumps(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		v := ui.NewSignal(0)
		tt := view(t, 400, 100, reduce, func() {
			feedback.CountUp(v.Get, feedback.CountUpOptions{Slot: pixel.Ink})
		})
		uitest.Set(tt, v, 800)
		r := tt.Find("800")
		mid := slots(t, tt.Image(), r)
		wait(tt, time.Second)
		end := slots(t, tt.Image(), r)
		if counted := !equal(mid, end); counted == reduce {
			t.Errorf("reduce %v: counted in steps %v", reduce, counted)
		}
	}
}

func TestCountUpReachesAHugeValue(t *testing.T) {
	v := ui.NewSignal(0)
	tt := view(t, 600, 100, false, func() {
		feedback.CountUp(v.Get, feedback.CountUpOptions{Slot: pixel.Ink})
		pixel.Text(strconv.Itoa(math.MaxInt64), pixel.TextOptions{})
	})
	uitest.Set(tt, v, math.MaxInt64)
	wait(tt, time.Second)
	// The count ends on the same digits as plain text.
	img := tt.Image()
	if !equal(slots(t, img, ui.Rect{W: 600, H: 32}), slots(t, img, ui.Rect{Y: 32, W: 600, H: 32})) {
		t.Fatal("the count ended on other digits")
	}
	// From -1, halfway is 4611686018427387903, across the sign.
	half := ui.NewSignal(-1)
	tt = view(t, 600, 100, false, func() {
		feedback.CountUp(half.Get, feedback.CountUpOptions{Slot: pixel.Ink})
		pixel.Text("4611686018427387903", pixel.TextOptions{})
	})
	uitest.Set(tt, half, math.MaxInt64)
	wait(tt, 4*time.Second/15+time.Millisecond)
	img = tt.Image()
	if !equal(slots(t, img, ui.Rect{W: 600, H: 32}), slots(t, img, ui.Rect{Y: 32, W: 600, H: 32})) {
		t.Fatal("halfway the count drew other digits")
	}
}

func TestPulseStopsUnderReduceMotion(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := view(t, 300, 200, reduce, func() {
			feedback.Pulse(feedback.PulseOptions{}, func() {
				ui.Box().Style(style.Width(20), style.Height(20)).Label("dot")
			}).Label("ring")
		})
		if moved := moves(t, tt, "ring", 200*time.Millisecond); moved == reduce {
			t.Errorf("reduce %v: the ring moved %v", reduce, moved)
		}
	}
}

func TestLevelUpShowsOnlyOnARise(t *testing.T) {
	lv := ui.NewSignal(4)
	tt := view(t, 500, 200, false, func() {
		feedback.LevelUp(lv.Get, feedback.LevelUpOptions{})
	})
	uitest.Set(tt, lv, 3)
	if tt.Shows("LEVEL UP! LV 3") {
		t.Fatal("LEVEL UP showed without a rise")
	}
	uitest.Set(tt, lv, 5)
	r := tt.Find("LEVEL UP! LV 5")
	if count(slots(t, tt.Image(), r), pixel.Accent) != 0 {
		t.Fatal("the banner did not start off its box")
	}
	wait(tt, time.Second)
	if count(slots(t, tt.Image(), r), pixel.Accent) == 0 {
		t.Fatal("the banner did not slide in")
	}
	wait(tt, 3*time.Second)
	if tt.Shows("LEVEL UP! LV 5") {
		t.Fatal("the banner stayed")
	}
}

func TestAchievementComesAndGoes(t *testing.T) {
	cue := ui.NewSignal(0)
	tt := view(t, 500, 200, true, func() {
		feedback.Achievement("Slime Tamer", feedback.AchievementOptions{Cue: cue.Get})
	})
	if tt.Shows("ACHIEVEMENT UNLOCKED Slime Tamer") {
		t.Fatal("the card showed before its cue")
	}
	uitest.Set(tt, cue, 1)
	tt.Find("ACHIEVEMENT UNLOCKED Slime Tamer")
	wait(tt, 3*time.Second)
	tt.Find("ACHIEVEMENT UNLOCKED Slime Tamer")
	wait(tt, 2*time.Second)
	if tt.Shows("ACHIEVEMENT UNLOCKED Slime Tamer") {
		t.Fatal("the card stayed")
	}
}

func TestComboCounterPopsOnARise(t *testing.T) {
	n := ui.NewSignal(0)
	tt := view(t, 400, 200, false, func() {
		feedback.ComboCounter(n.Get, feedback.ComboCounterOptions{})
	})
	if tt.Shows("×0 COMBO!") {
		t.Fatal("a zero combo showed")
	}
	uitest.Set(tt, n, 12)
	r := tt.Find("×12 COMBO!")
	popped := count(slots(t, tt.Image(), r), pixel.Warn)
	wait(tt, 500*time.Millisecond)
	if rest := count(slots(t, tt.Image(), r), pixel.Warn); rest >= popped {
		t.Fatalf("no pop: %d Warn dots, then %d", popped, rest)
	}
}

func TestSaveIndicatorStates(t *testing.T) {
	saving := ui.NewSignal(false)
	tt := view(t, 300, 100, false, func() {
		feedback.SaveIndicator(saving, feedback.SaveIndicatorOptions{})
	})
	if tt.Shows("SAVED") {
		t.Fatal("SAVED before any save")
	}
	uitest.Set(tt, saving, true)
	tt.Find("SAVING…")
	uitest.Set(tt, saving, false)
	tt.Find("SAVED")
}

func TestBusyOverlayBlocksInputAndGivesFocusBack(t *testing.T) {
	busy, raw, clicks := ui.NewSignal(false), ui.NewSignal(true), 0
	tt := view(t, 400, 200, false, func() {
		input.Button("top", func() {}, input.ButtonOptions{})
		feedback.BusyOverlay(busy, feedback.BusyOverlayOptions{}, func() {
			input.Button("SAVE", func() { clicks++ }, input.ButtonOptions{})
			// Plain boxes, not library controls.
			ui.Box().Style(boxed).Label("raw").OnClick(func() { clicks++ })
			pixel.Show(raw, func() {
				ui.Box().Style(boxed).Label("rawkey").Focusable().OnShortcut(0, ui.KeyEnter, func() { clicks++ })
			})
		})
		ui.Box().Style(style.Width(4), style.Height(4)).Label("elsewhere")
		input.Button("after", func() {}, input.ButtonOptions{})
	})
	// Focused counts ancestors; a sibling tells the two apart.
	own := func() bool { return tt.Focused("SAVE") && !tt.Focused("elsewhere") }
	tt.Click("rawkey")
	clicks = 0
	uitest.Set(tt, busy, true)
	tt.Key(0, ui.KeyEnter)
	if clicks != 0 || tt.Focused("rawkey") && !tt.Focused("elsewhere") {
		t.Fatal("a plain focusable inside kept the focus or its keys")
	}
	uitest.Set(tt, busy, false)
	uitest.Set(tt, raw, false)
	tt.Click("SAVE")
	uitest.Set(tt, busy, true)
	tt.Key(0, ui.KeyEnter)
	// Focus waits on the veil; Tab goes on from it.
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("after") || tt.Focused("elsewhere") {
		t.Fatal("Tab did not pass over the busy content")
	}
	// Presses land on the veil, which keeps the focus.
	r := tt.Find("SAVE") // the veil takes it
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	r = tt.Find("raw")
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if clicks != 1 || own() {
		t.Fatalf("busy content took input: %d clicks, focus %v", clicks, own())
	}
	uitest.Set(tt, busy, false)
	tt.Frame()
	if !own() {
		t.Fatal("the focus did not come back")
	}
	tt.Key(0, ui.KeyEnter)
	if clicks != 2 {
		t.Fatal("the content stayed blocked")
	}
}

func TestBusyContentIsOneTabStop(t *testing.T) {
	tt := view(t, 400, 200, false, func() {
		input.Button("before", func() {}, input.ButtonOptions{})
		feedback.BusyOverlay(true, feedback.BusyOverlayOptions{}, func() {
			ui.Box().Style(boxed).Label("raw").Focusable()
			input.Button("SAVE", func() {}, input.ButtonOptions{})
		})
		input.Button("after", func() {}, input.ButtonOptions{})
	})
	tt.Click("before")
	tt.Key(0, ui.KeyTab)
	// FocusMark rings the veil two dots outside it.
	v := tt.Find("PLEASE WAIT")
	if count(slots(t, tt.Image(), ui.Rect{X: v.X, Y: v.Y + v.H + 2, W: v.W, H: 2}), pixel.Accent) == 0 {
		t.Fatal("the focused veil showed no focus")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("after") || tt.Focused("before") {
		t.Fatal("two Tabs did not cross the busy content")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("before") || tt.Focused("after") {
		t.Fatal("two Shift+Tabs did not cross back")
	}
}

func TestReadyGoCountsAndReportsDone(t *testing.T) {
	cue, done := ui.NewSignal(0), 0
	tt := view(t, 400, 300, true, func() {
		feedback.ReadyGo(feedback.ReadyGoOptions{Cue: cue.Get, OnDone: func() { done++ }})
	})
	uitest.Set(tt, cue, 1)
	for _, want := range []string{"3", "2", "1", "GO!"} {
		tt.Find(want)
		wait(tt, 500*time.Millisecond)
		wait(tt, 500*time.Millisecond)
	}
	if tt.Shows("GO!") || done != 1 {
		t.Fatalf("GO! stayed, or Done came %d times", done)
	}
}

func TestReadyGoReportsDoneAfterAJump(t *testing.T) {
	cue, done := ui.NewSignal(0), 0
	tt := view(t, 400, 300, false, func() {
		feedback.ReadyGo(feedback.ReadyGoOptions{Cue: cue.Get, OnDone: func() { done++ }})
	})
	uitest.Set(tt, cue, 1)
	wait(tt, 5*time.Second)
	wait(tt, time.Second)
	if done != 1 {
		t.Fatalf("a jump past GO! gave Done %d times", done)
	}
	// A cue back to an earlier value counts anew.
	for i, n := range []int{2, 1, 0} {
		uitest.Set(tt, cue, n)
		wait(tt, 5*time.Second)
		if done != i+2 {
			t.Fatalf("cue %d: Done came %d times", n, done)
		}
	}
}

func TestShakeSpendsCuesUnderReduceMotion(t *testing.T) {
	cue := ui.NewSignal(0)
	tt := view(t, 300, 100, false, func() {
		feedback.Shake(feedback.ShakeOptions{Cue: cue.Get}, func() { ui.Box().Style(boxed20).Label("box") })
	})
	x := tt.Find("box").X
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	uitest.Set(tt, cue, 1)
	tt.SetPreferences(ui.Preferences{ReduceMotion: false, TextScale: 1})
	tt.Frame()
	if tt.Find("box").X != x {
		t.Fatal("a cue spent under Reduce Motion shook later")
	}
}

func TestShakeJoltsUnlessReduced(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		cue := ui.NewSignal(0)
		tt := view(t, 300, 100, reduce, func() {
			feedback.Shake(feedback.ShakeOptions{Cue: cue.Get}, func() { ui.Box().Style(boxed20).Label("box") })
		})
		x := tt.Find("box").X
		uitest.Set(tt, cue, 1)
		if jolted := tt.Find("box").X != x; jolted == reduce {
			t.Errorf("reduce %v: jolted %v", reduce, jolted)
		}
		wait(tt, time.Second)
		if tt.Find("box").X != x {
			t.Error("the box did not settle")
		}
	}
}
