package media_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestScrubberKeepsAFractionalEnd(t *testing.T) {
	pos, total := ui.NewSignal(time.Duration(0)), 1500*time.Millisecond
	tt := view(t, 400, 100, newWorld(), func() {
		media.Scrubber("Seek", pos, pixel.Fixed(total), media.ScrubberOptions{})
	})
	tt.Click("Seek")
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if pos.Peek() != total {
		t.Fatalf("End on a 1.5 s clip: at %v", pos.Peek())
	}
}

func TestControlsHoldStillUnderInert(t *testing.T) {
	level, muted := ui.NewSignal(1), ui.NewSignal(false)
	var struck []string
	tt := view(t, 500, 300, newWorld(), func() {
		ui.Column().Children(func() {
			media.Volume("Volume", level, muted, media.VolumeOptions{})
			media.PianoKeys("Piano", func(n string) { struck = append(struck, n) })
		})
	})
	// A press that began before Inert does not drag on.
	r := tt.Find("Volume")
	press(tt, r.X+2, r.Y+r.H/2)
	uitest.Set(tt, tt.Inert, true)
	move(tt, r.X+r.W-1, r.Y+r.H/2)
	release(tt, r.X+r.W-1, r.Y+r.H/2)
	if level.Peek() != 0 {
		t.Fatalf("an inert Volume dragged to %d", level.Peek())
	}
	p := tt.Find("Piano")
	press(tt, p.X+8, p.Y+p.H-6)
	release(tt, p.X+8, p.Y+p.H-6)
	if len(struck) != 0 {
		t.Fatalf("an inert piano struck %q", struck)
	}
}

func TestStepSequencerIgnoresKeysOnceDisabled(t *testing.T) {
	steps := stepSignal(make([][16]bool, 1))
	disabled := ui.NewSignal(false)
	tt := view(t, 700, 200, newWorld(), func() {
		media.StepSequencer("Beat", opts("KICK"), steps, media.StepSequencerOptions{}).Disabled(disabled.Get)
	})
	tt.Click("Beat")
	uitest.Set(tt, steps, make([][16]bool, 1))
	// Disabled lands before the frame that reads Enter.
	disabled.Set(true)
	tt.Key(0, ui.KeyEnter)
	if steps.Peek()[0] != ([16]bool{}) {
		t.Fatalf("a disabled sequencer toggled %v", steps.Peek()[0])
	}
}

func TestStepSequencerKeepsItsCursorAsTracksGo(t *testing.T) {
	steps := stepSignal(make([][16]bool, 2))
	// One signal drives both, so they change together.
	tracks := func() []input.Option { return opts("KICK", "HAT")[:len(steps.Get())] }
	tt := view(t, 700, 200, newWorld(), func() {
		media.StepSequencer("Beat", tracks, steps, media.StepSequencerOptions{})
	})
	tt.Click("Beat")
	tt.Key(0, ui.KeyEnd)
	steps.Set(make([][16]bool, 1))
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !steps.Peek()[0][15] {
		t.Fatalf("the cursor did not settle on the last step left: %v", steps.Peek()[0])
	}
}

func TestImageCompareRejectsASplitOutside(t *testing.T) {
	for _, s := range []float64{-0.1, 2} {
		mustPanic(t, "split outside 0–1", func() {
			view(t, 300, 200, newWorld(), func() {
				media.ImageCompare("C", solid(2, 2, pixel.Ink), solid(2, 2, pixel.Ink), ui.NewSignal(s), media.ImageCompareOptions{})
			})
		})
	}
}

func TestComposedControlsLogTheirOwnEvents(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	pos, sel, rec := ui.NewSignal(time.Duration(0)), ui.NewSignal("one"), ui.NewSignal(false)
	tt := view(t, 600, 400, newWorld(), func() {
		ui.Column().Children(func() {
			media.Scrubber("Seek", pos, pixel.Fixed(time.Minute), media.ScrubberOptions{})
			media.Playlist("List", songs, pixel.Fixed("one"), sel, media.PlaylistOptions{Height: 60})
			media.RecordButton("Record", rec)
		})
	})
	tt.Click("Seek")
	tt.Click("Two, Bob")
	tt.Key(0, ui.KeyEnter)
	tt.Click("Record, 0:00")
	for _, want := range []string{"8bit: scrubber", "8bit: playlist", "submitted=true", "8bit: record button"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("no %q in the log:\n%s", want, buf.String())
		}
	}
}

func TestTrackerHoldsStillUnderInert(t *testing.T) {
	start := make([]media.Row, 4)
	start[1] = media.Row{Note: "E-4", Instrument: 1, Volume: 64}
	rows, cur := rowSignal(start), ui.NewSignal(0)
	tt := view(t, 300, 200, newWorld(), func() {
		media.Tracker("Pattern", rows, cur)
	})
	tt.Click("Pattern")
	tt.Key(0, ui.KeyHome)
	// Inert lands before the frame that reads the keys.
	tt.Inert.Set(true)
	tt.Key(0, ui.KeyA)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDelete)
	if r := rows.Peek(); r[0].Note != "" || r[1].Note != "E-4" || cur.Peek() != 0 {
		t.Fatalf("an inert tracker took keys: %+v, cursor %d", r, cur.Peek())
	}
}

func TestScrubberStepsAShortClip(t *testing.T) {
	pos, n := ui.NewSignal(time.Duration(0)), 0
	tt := view(t, 400, 100, newWorld(), func() {
		media.Scrubber("Seek", pos, pixel.Fixed(5*time.Second), media.ScrubberOptions{}).OnChange(func() { n++ })
	})
	tt.Click("Seek")
	tt.Key(0, ui.KeyHome)
	n = 0
	tt.Key(0, ui.KeyRight)
	if pos.Peek() != 250*time.Millisecond || n != 1 {
		t.Fatalf("Right on 5 s: at %v after %d changes", pos.Peek(), n)
	}
	for range 19 {
		tt.Key(0, ui.KeyRight)
	}
	if pos.Peek() != 5*time.Second || n != 20 {
		t.Fatalf("twenty Rights: at %v after %d changes", pos.Peek(), n)
	}
}

func TestPlaylistAndVideoFrameRejectBadSizes(t *testing.T) {
	mustPanic(t, "a track of negative length", func() {
		view(t, 500, 300, newWorld(), func() {
			media.Playlist("List", []media.Track{{ID: "b", Title: "Back", Artist: "Time", Length: -time.Second}}, pixel.Fixed(""), ui.NewSignal(""), media.PlaylistOptions{})
		})
	})
	mustPanic(t, "a screen too narrow for its scrubber", func() {
		view(t, 500, 300, newWorld(), func() {
			media.VideoFrame("Clip", ui.NewSignal(false), ui.NewSignal(time.Duration(0)), pixel.Fixed(time.Second), media.VideoFrameOptions{Width: 100}, func() {})
		})
	})
}
