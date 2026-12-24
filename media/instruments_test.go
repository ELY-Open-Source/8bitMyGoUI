package media_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPianoKeysStrikeByPointerAndLetters(t *testing.T) {
	wd := newWorld()
	var struck []string
	disabled := ui.NewSignal(false)
	tt := view(t, 300, 200, wd, func() {
		media.PianoKeys("Piano", func(n string) { struck = append(struck, n) }).Disabled(disabled.Get)
	})
	x, y, _, _ := dots(tt.Find("Piano"))
	px := func(dx, dy int) (float32, float32) { return float32(2*(x+dx) + 1), float32(2*(y+dy) + 1) }
	key := func(dx int) pixel.Slot { return at(tt.Image(), wd.pal, x+dx, y+10) }
	expect := func(what string, want ...string) {
		t.Helper()
		if !slices.Equal(struck, want) {
			t.Fatalf("%s struck %q, want %q", what, struck, want)
		}
		struck = nil
	}
	pressAt(tt)(px(4, 35))
	expect("pressing C", "C4")
	if key(1) != pixel.AccentLit {
		t.Fatal("a held key does not light")
	}
	// Sliding along strikes each new key once.
	moveAt(tt)(px(14, 35))
	moveAt(tt)(px(15, 35))
	expect("sliding to D", "D4")
	releaseAt(tt)(px(15, 35))
	pressAt(tt)(px(9, 10))
	releaseAt(tt)(px(9, 10))
	expect("a black key on top", "C#4")
	for _, k := range []struct {
		key  ui.Key
		note string
	}{{ui.KeyA, "C4"}, {ui.KeyW, "C#4"}, {ui.KeyH, "A4"}, {ui.KeyK, "C5"}} {
		tt.Key(0, k.key)
		expect("typing", k.note)
	}
	// A typed key lights for a quarter second.
	if key(71) != pixel.AccentLit {
		t.Fatal("typed K does not light C5")
	}
	later(tt, time.Second/4+time.Millisecond)
	if key(71) != pixel.Lit {
		t.Fatal("typed C5 stays lit")
	}
	uitest.Set(tt, disabled, true)
	tt.Key(0, ui.KeyA)
	pressAt(tt)(px(4, 35))
	releaseAt(tt)(px(4, 35))
	expect("disabled")
}

func TestStepSequencerTogglesAndPlays(t *testing.T) {
	wd := newWorld()
	start := make([][16]bool, 2)
	start[0][0] = true
	steps := stepSignal(start)
	playing, changed := ui.NewSignal(false), false
	var step int
	tt := view(t, 700, 200, wd, func() {
		media.StepSequencer("Beat", opts("KICK", "HAT"), steps, media.StepSequencerOptions{Playing: playing.Get, OnStep: func(s int) { step = s }}).OnChange(func() { changed = true })
	})
	x, y, _, _ := dots(tt.Find("Beat"))
	cell := func(col, row int) pixel.Slot { return at(tt.Image(), wd.pal, x+col*12+5, y+row*12+5) }
	tt.ClickAt(ui.Point{X: float32(2 * (x + 4*12 + 6)), Y: float32(2 * (y + 12 + 6))})
	if !steps.Peek()[1][4] || !changed || cell(4, 1) != pixel.Warn {
		t.Fatalf("clicking HAT 5: %v, changed %v; the second beat is Warn", steps.Peek()[1], changed)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if !steps.Peek()[1][5] {
		t.Fatal("Right then Enter did not toggle HAT 6")
	}
	led := func(i int) pixel.Slot { return at(tt.Image(), wd.pal, x+i*12+4, y-5) }
	if step != -1 || led(0) != pixel.Shade {
		t.Fatalf("stopped, the playhead is at %d", step)
	}
	// Playing starts at step one; the hit flashes Lit.
	uitest.Set(tt, playing, true)
	if step != 0 || led(0) != pixel.Bad || at(tt.Image(), wd.pal, x+5, y+5) != pixel.Lit {
		t.Fatalf("playing: step %d, LED %v", step, led(0))
	}
	// At 120 BPM, four steps a beat: 125 ms each.
	later(tt, 125*time.Millisecond)
	if step != 1 || led(1) != pixel.Bad || led(0) != pixel.Shade {
		t.Fatalf("after 125 ms: step %d", step)
	}
	later(tt, 2*time.Second)
	if step != 1 {
		t.Fatalf("sixteen steps on: step %d, want 1 again", step)
	}
	uitest.Set(tt, playing, false)
	uitest.Set(tt, playing, true)
	later(tt, time.Millisecond)
	if step != 0 {
		t.Fatalf("play again starts over, at %d", step)
	}
	changed = false
	var lit [][16]bool = make([][16]bool, 2)
	lit[0][3] = true
	uitest.Set(tt, playing, false)
	uitest.Set(tt, steps, lit)
	if cell(3, 0) != pixel.Bad || changed {
		t.Fatalf("set from outside: cell %v, changed %v", cell(3, 0), changed)
	}
	mustPanic(t, "tracks without rows", func() {
		view(t, 700, 200, newWorld(), func() {
			media.StepSequencer("Beat", opts("A", "B"), stepSignal(make([][16]bool, 1)), media.StepSequencerOptions{})
		})
	})
}

func TestStepSequencerRunsUnderReduceMotion(t *testing.T) {
	wd := newWorld()
	wd.reduce = true
	var step int
	tt := view(t, 700, 200, wd, func() {
		media.StepSequencer("Beat", opts("KICK"), stepSignal(make([][16]bool, 1)), media.StepSequencerOptions{Playing: pixel.Fixed(true), Tempo: pixel.Fixed(60), OnStep: func(s int) { step = s }})
	})
	later(tt, 250*time.Millisecond)
	if step != 1 {
		t.Fatalf("at 60 BPM a step is 250 ms; reduced, step %d", step)
	}
}

func TestTrackerWritesNotesAndRests(t *testing.T) {
	wd := newWorld()
	start := make([]media.Row, 8)
	start[0] = media.Row{Note: "E-4", Instrument: 3, Volume: 40}
	rows, cur, changed := rowSignal(start), ui.NewSignal(0), false
	tt := view(t, 300, 200, wd, func() {
		media.Tracker("Pattern", rows, cur).OnChange(func() { changed = true })
	})
	tt.Click("Pattern")
	tt.Key(0, ui.KeyHome)
	// S plays D; notes keep the row's voice, step down.
	tt.Key(0, ui.KeyS)
	if rows.Peek()[0] != (media.Row{Note: "D-4", Instrument: 3, Volume: 40}) || cur.Peek() != 1 || !changed {
		t.Fatalf("S on row 0: %+v, cursor %d, changed %v", rows.Peek()[0], cur.Peek(), changed)
	}
	// A rest borrows the voice above.
	tt.Key(0, ui.KeyW)
	if rows.Peek()[1] != (media.Row{Note: "C#4", Instrument: 3, Volume: 40}) || cur.Peek() != 2 {
		t.Fatalf("W on row 1: %+v, cursor %d", rows.Peek()[1], cur.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDelete)
	if rows.Peek()[1] != (media.Row{}) || cur.Peek() != 1 {
		t.Fatalf("Delete: %+v, cursor %d", rows.Peek()[1], cur.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyK)
	if rows.Peek()[7].Note != "C-5" || cur.Peek() != 7 {
		t.Fatalf("K on the last row: %+v, cursor %d", rows.Peek()[7], cur.Peek())
	}
	x, y, _, _ := dots(tt.Find("Pattern"))
	img := tt.Image()
	// The cursor row is Accent; every fourth row is Face.
	if at(img, wd.pal, x+1, y+7*7+3) != pixel.Accent || at(img, wd.pal, x+1, y+4*7+3) != pixel.Face ||
		at(img, wd.pal, x+1, y+3*7+3) != pixel.Well || at(img, wd.pal, x+1, y+2*7+3) != pixel.Well {
		t.Fatal("cursor and beat rows are not marked")
	}
	changed = false
	uitest.Set(tt, cur, 3)
	img = tt.Image()
	if at(img, wd.pal, x+1, y+3*7+3) != pixel.Accent || changed {
		t.Fatalf("set from outside: changed %v", changed)
	}
	for name, bad := range map[string]media.Row{
		"a note off the scale": {Note: "H-4", Instrument: 1},
		"no instrument":        {Note: "C-4"},
		"too loud":             {Note: "C-4", Instrument: 1, Volume: 65},
	} {
		mustPanic(t, name, func() {
			view(t, 300, 200, newWorld(), func() {
				r := 0
				media.Tracker("P", rowSignal([]media.Row{bad}), ui.NewSignal(r))
			})
		})
	}
	mustPanic(t, "a cursor past the rows", func() {
		view(t, 300, 200, newWorld(), func() {
			r := 1
			media.Tracker("P", rowSignal([]media.Row{{}}), ui.NewSignal(r))
		})
	})
}

func TestTrackerStartsAnEmptyPatternAtFullVolume(t *testing.T) {
	rows, cur := rowSignal(make([]media.Row, 4)), ui.NewSignal(0)
	tt := view(t, 300, 200, newWorld(), func() {
		media.Tracker("Pattern", rows, cur)
	})
	tt.Click("Pattern")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyA)
	if rows.Peek()[0] != (media.Row{Note: "C-4", Instrument: 1, Volume: 64}) {
		t.Fatalf("A on an empty pattern: %+v", rows.Peek()[0])
	}
}

func TestTunerSetsWhatThePointerPoints(t *testing.T) {
	wd := newWorld()
	mhz, changed := ui.NewSignal(98.3), false
	tt := view(t, 500, 200, wd, func() {
		media.Tuner("Radio", mhz).OnChange(func() { changed = true })
	})
	r := tt.Find("Radio")
	x, y, _, _ := dots(r)
	// 98.3 is 10.8 of 20.5 MHz: dot 84 of 160.
	if at(tt.Image(), wd.pal, x+84, y+10) != pixel.Bad {
		t.Fatal("the needle is not at 98.3")
	}
	// The 100 tick is dot 97; pressing it tunes 100.
	press(tt, r.X+2*97+1, r.Y+r.H/2)
	release(tt, r.X+2*97+1, r.Y+r.H/2)
	if mhz.Peek() != 100 || !changed {
		t.Fatalf("pressing the 100 tick tuned %v", mhz.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if mhz.Peek() != 100.1 {
		t.Fatalf("Right tuned %v, want 100.1 exactly", mhz.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	changed = false
	tt.Key(0, ui.KeyRight)
	if mhz.Peek() != 108 || changed {
		t.Fatalf("Right at the top: %v, changed %v", mhz.Peek(), changed)
	}
	changed = false
	uitest.Set(tt, mhz, 98.3)
	if at(tt.Image(), wd.pal, x+84, y+10) != pixel.Bad || changed {
		t.Fatalf("set from outside: changed %v", changed)
	}
	mustPanic(t, "AM on an FM dial", func() {
		view(t, 500, 200, newWorld(), func() {
			media.Tuner("Radio", ui.NewSignal(1.0))
		})
	})
}

func TestRecordButtonBlinksAndTimesTheTake(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		rec, changed := ui.NewSignal(false), false
		tt := view(t, 300, 100, wd, func() {
			media.RecordButton("Record", rec).OnChange(func() { changed = true })
		})
		red := func(label string) int {
			x, y, w, h := dots(tt.Find(label))
			return count(tt.Image(), wd.pal, x, y, w, h, pixel.Bad)
		}
		if red("Record, 0:00") != 37 {
			t.Fatal("idle, the dot is not whole")
		}
		tt.Click("Record, 0:00")
		if !rec.Peek() || !changed {
			t.Fatalf("click: rec %v, changed %v", rec.Peek(), changed)
		}
		// Half a second on, the dot blinks off unless reduced.
		later(tt, time.Second/2+time.Millisecond)
		if n := red("Record, 0:00"); (n == 0) == reduce {
			t.Fatalf("reduce %v: %d red dots half a second in", reduce, n)
		}
		later(tt, time.Second/2)
		tt.Find("Record, 0:01")
		tt.Click("Record, 0:01")
		later(tt, 3*time.Second)
		if rec.Peek() || red("Record, 0:01") != 37 {
			t.Fatal("stopped, the take's time and a whole dot stay")
		}
		// The caller may start it too, in a frame.
		changed = false
		uitest.Set(tt, rec, true)
		later(tt, time.Second)
		tt.Find("Record, 0:01")
		if changed {
			t.Fatal("the app's own set reported a change")
		}
	}
}

func stepSignal(v [][16]bool) *ui.Signal[[][16]bool] {
	return ui.NewSignalFunc(v, slices.Equal[[][16]bool])
}

func rowSignal(v []media.Row) *ui.Signal[[]media.Row] {
	return ui.NewSignalFunc(v, slices.Equal[[]media.Row])
}
