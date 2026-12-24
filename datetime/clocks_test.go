package datetime_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestAnalogClockHandsPoint(t *testing.T) {
	three := time.Date(2026, 10, 11, 3, 0, 0, 0, time.UTC)
	tt := view(t, 200, 200, three, false, func() { datetime.AnalogClock(datetime.AnalogClockOptions{Size: 48}) })
	r, img := find(t, tt, "03:00:00"), tt.Image()
	cx, cy := int(r.X)+48, int(r.Y)+48
	// Three o'clock: the hour hand runs right, the others up.
	if slot(t, img, cx+20, cy) != pixel.Ink || slot(t, img, cx, cy-30) != pixel.Accent {
		t.Fatal("the hands do not point at three o'clock")
	}
	tt.Advance(15 * time.Second)
	if !shows(tt, "03:00:15") || slot(t, tt.Image(), cx+30, cy) != pixel.Accent {
		t.Fatal("the second hand did not reach fifteen")
	}
	keeps(t, tt.Image())
}

func TestDigitalClockBlinksItsColons(t *testing.T) {
	tt := view(t, 400, 100, start, false, func() { datetime.DigitalClock(datetime.DigitalClockOptions{}) })
	r := find(t, tt, "09:30:00")
	// Two digits take 64 pixels, then an 8-pixel gap.
	colon := ui.Rect{X: r.X + 72, Y: r.Y, W: 12, H: r.H}
	on := count(t, tt.Image(), colon, pixel.Bad)
	tt.Advance(500 * time.Millisecond)
	if off := count(t, tt.Image(), colon, pixel.Bad); on == 0 || off != 0 {
		t.Fatalf("colon dots %d then %d", on, off)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	if count(t, tt.Image(), colon, pixel.Bad) == 0 {
		t.Fatal("reduced, the colon went dark")
	}
}

func TestCountdownTurnsBadAndEndsOnce(t *testing.T) {
	deadline, done := ui.NewSignal(start.Add(15*time.Second)), 0
	tt := view(t, 300, 100, start, false, func() {
		datetime.Countdown("Bomb", deadline.Get, datetime.CountdownOptions{OnDone: func() { done++ }})
	})
	r := find(t, tt, "Bomb")
	if n := count(t, tt.Image(), r, pixel.Bad); n != 0 {
		t.Fatal("15 s left is Bad already")
	}
	tt.Advance(6 * time.Second)
	if count(t, tt.Image(), r, pixel.Bad) == 0 {
		t.Fatal("9 s left is not Bad")
	}
	tt.Advance(10 * time.Second)
	tt.Frame()
	if done != 1 {
		t.Fatalf("Done %d times", done)
	}
	keeps(t, tt.Image())
	uitest.Set(tt, deadline, tt.Now().Add(30*time.Second))
	tt.Frame()
	if count(t, tt.Image(), find(t, tt, "Bomb"), pixel.Bad) != 0 || done != 1 {
		t.Fatalf("a new deadline: done %d", done)
	}
	tt.Advance(31 * time.Second)
	tt.Frame()
	if done != 2 {
		t.Fatalf("the new deadline ended %d times", done-1)
	}
}

func TestStopwatchTimesAndLaps(t *testing.T) {
	var started, stopped, lapped, reset int
	tt := view(t, 300, 300, start, false, func() {
		datetime.Stopwatch("Run", datetime.StopwatchOptions{
			OnStart: func() { started++ }, OnStop: func() { stopped++ },
			OnLap: func() { lapped++ }, OnReset: func() { reset++ },
		})
	})
	click(t, tt, "START")
	// The clicks themselves take some milliseconds.
	tt.Advance(3500 * time.Millisecond)
	click(t, tt, "LAP")
	if !shows(tt, "00:03.5") || !tt.HasText("LAP 1  00:03.5") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "STOP")
	tt.Advance(time.Minute)
	if !shows(tt, "00:03.5") {
		t.Fatalf("a stopped watch moved: %q", tt.Texts())
	}
	click(t, tt, "RESET")
	if !shows(tt, "00:00.0") || tt.HasText("LAP 1  00:03.5") || started != 1 || stopped != 1 || lapped != 1 || reset != 1 {
		t.Fatalf("reset left %q", tt.Texts())
	}
}

func TestTimerRingsOnceAndFlashes(t *testing.T) {
	done, set := 0, ui.NewSignal(time.Minute)
	tt := view(t, 400, 200, start, false, func() {
		datetime.Timer("Egg", set, datetime.TimerOptions{OnDone: func() { done++ }})
	})
	if !shows(tt, "01:00") {
		t.Fatalf("a new timer shows %q", tt.Texts())
	}
	click(t, tt, "START")
	tt.Advance(30 * time.Second)
	click(t, tt, "PAUSE")
	tt.Advance(time.Hour)
	if !shows(tt, "00:30") {
		t.Fatalf("paused at %q", tt.Texts())
	}
	click(t, tt, "START")
	tt.Advance(31 * time.Second)
	tt.Frame()
	r := find(t, tt, "00:00")
	lit := count(t, tt.Image(), r, pixel.Bad)
	tt.Advance(250 * time.Millisecond)
	then := count(t, tt.Image(), r, pixel.Bad)
	if done != 1 || lit+then == 0 || lit > 0 && then > 0 {
		t.Fatalf("done %d; the zero did not flash: %d then %d", done, lit, then)
	}
}

func TestRelativeTimeWordsAndUpdates(t *testing.T) {
	ran := 0
	for d, want := range map[time.Duration]string{
		-20 * time.Second: "JUST NOW", -5 * time.Minute: "5 MIN AGO", 2 * time.Hour: "IN 2 H",
		-30 * time.Hour: "YESTERDAY", 30 * time.Hour: "TOMORROW", 75 * time.Hour: "IN 3 DAYS",
	} {
		at := start.Add(d)
		tt := view(t, 300, 60, start, false, func() { datetime.RelativeTime(at, datetime.RelativeTimeOptions{}) })
		if !shows(tt, want) {
			t.Fatalf("%v: %q, want %q", d, tt.Texts(), want)
		}
		ran++
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
	at := start.Add(-90 * time.Second)
	tt := view(t, 300, 60, start, false, func() { datetime.RelativeTime(at, datetime.RelativeTimeOptions{}) })
	tt.Advance(time.Minute)
	if !shows(tt, "2 MIN AGO") {
		t.Fatalf("a minute on: %q", tt.Texts())
	}
}

func TestRelativeTimeAsksForTheNextMinute(t *testing.T) {
	at := start.Add(-90 * time.Second)
	tt := view(t, 300, 60, start, false, func() { datetime.RelativeTime(at, datetime.RelativeTimeOptions{}) })
	wait, ok := tt.NextTimer()
	// The words change at two minutes: thirty seconds on.
	if !ok || wait < 29*time.Second || wait > 31*time.Second {
		t.Fatalf("next repaint in %v", wait)
	}
}

func TestTimerShowsANewSettingAtOnce(t *testing.T) {
	set, changes := ui.NewSignal(time.Minute), 0
	tt := view(t, 400, 200, start, false, func() {
		heard(datetime.Timer("Egg", set, datetime.TimerOptions{}), &changes)
	})
	r := find(t, tt, "MIN")
	tt.Press(pt(r.X+r.W+12, r.Y+8), 0)
	if set.Peek() != 0 || !shows(tt, "00:00") || changes != 1 {
		t.Fatalf("set %v while the display reads %q, %d changes", set.Peek(), tt.Texts(), changes)
	}
	tt.Release(pt(r.X+r.W+12, r.Y+8))
	uitest.Set(tt, set, 2*time.Minute+5*time.Second)
	if !shows(tt, "02:05") || changes != 1 {
		t.Fatalf("an outside set reads %q, %d changes", tt.Texts(), changes)
	}
}

func TestBadSettingsPanic(t *testing.T) {
	uitest.MustPanic(t, "datetime: Timer set 1h40m0s is not whole seconds under 100 min", func() {
		view(t, 400, 200, start, false, func() {
			datetime.Timer("Egg", ui.NewSignal(100*time.Minute), datetime.TimerOptions{})
		})
	})
	uitest.MustPanic(t, "datetime: SunDial hour 24 outside 0–23", func() {
		view(t, 400, 200, start, false, func() { datetime.SunDial("Hour", ui.NewSignal(24)) })
	})
	uitest.MustPanic(t, "datetime: unknown Season 4", func() {
		view(t, 400, 200, start, false, func() { datetime.SeasonWheel("Season", ui.NewSignal(pixel.Season(4))) })
	})
	uitest.MustPanic(t, "datetime: DaySchedule hours 9 to 9", func() {
		view(t, 400, 200, start, false, func() {
			datetime.DaySchedule([]datetime.Event{}, datetime.DayScheduleOptions{From: 9, To: 9})
		})
	})
}

func TestTimerRingsWhenPausedPastItsEnd(t *testing.T) {
	done, set := 0, ui.NewSignal(time.Second)
	tt := view(t, 400, 200, start, false, func() {
		datetime.Timer("Egg", set, datetime.TimerOptions{OnDone: func() { done++ }})
	})
	click(t, tt, "START")
	// The click's own steps pass the end before a tick.
	tt.Advance(1010 * time.Millisecond)
	if done != 0 {
		t.Fatal("a tick came before the click")
	}
	click(t, tt, "PAUSE")
	tt.Advance(time.Second)
	if done != 1 {
		t.Fatalf("Done %d times", done)
	}
}
