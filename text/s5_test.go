package text_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

func TestTypewriterKeepsItsSpeedOnS5Steps(t *testing.T) {
	done := 0
	// Twenty letters at the default twenty a second.
	w := open(t, 400, 100, func() {
		text.Typewriter("ABCDEFGHIJKLMNOPQRST", text.TypewriterOptions{OnDone: func() { done++ }})
	})
	at(t, w, 900*time.Millisecond)
	if done != 0 {
		t.Fatal("the text was out early")
	}
	at(t, w, 1050*time.Millisecond)
	if done != 1 {
		t.Fatal("the text was not out after a second")
	}
}

func TestTypewriterEndsOutOfView(t *testing.T) {
	done := 0
	w := open(t, 200, 100, func() {
		ui.Box().Style(style.Height(400), style.NoShrink(true))
		text.Typewriter("ABCDE", text.TypewriterOptions{OnDone: func() { done++ }})
	})
	w.Advance(time.Second)
	if done != 1 {
		t.Fatalf("out of view done fired %d times", done)
	}
}

func TestAnimationsRestOnceDone(t *testing.T) {
	for name, view := range map[string]func(){
		"scramble": func() { text.ScrambleText("AB", text.ScrambleTextOptions{}) },
		"odometer": func() { text.Odometer(func() int { return 7 }, text.OdometerOptions{}) },
		"kbd":      func() { text.Kbd("A", text.KbdOptions{}) },
	} {
		w := open(t, 200, 100, view)
		w.Advance(time.Second)
		if w.Timers() != 0 || w.FrameRequested() {
			t.Errorf("%s: %d timers, frame asked %v", name, w.Timers(), w.FrameRequested())
		}
	}
	still := uitest.Open(t, 200, 100, uitest.Options{Reduce: true}, func() {
		text.Typewriter("AB", text.TypewriterOptions{})
		text.Marquee("AB", text.MarqueeOptions{})
		text.ScrambleText("AB", text.ScrambleTextOptions{})
	})
	if still.Timers() != 0 || still.FrameRequested() {
		t.Errorf("under Reduce Motion: %d timers, frame asked %v", still.Timers(), still.FrameRequested())
	}
}

func TestTypewriterDoneAtOnceTellsOnce(t *testing.T) {
	for _, c := range []struct {
		name, s string
		reduce  bool
	}{{"Reduce Motion", "AB", true}, {"empty", "", false}} {
		done := ui.NewSignal(0)
		w := uitest.Open(t, 200, 100, uitest.Options{Reduce: c.reduce}, func() {
			text.Typewriter(c.s, text.TypewriterOptions{OnDone: func() { done.Set(done.Peek() + 1) }})
		})
		first := done.Peek()
		w.Advance(time.Second)
		if first != 1 || done.Peek() != 1 {
			t.Errorf("%s: done fired %d times at first, %d in all", c.name, first, done.Peek())
		}
	}
}
