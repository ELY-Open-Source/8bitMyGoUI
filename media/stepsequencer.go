package media

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type StepSequencerOptions struct {
	// Tempo is 1–225 BPM, four steps a beat; zero: 120.
	Tempo   func() int
	Playing func() bool
	// OnStep hears the playhead, 0–15, or -1 when stopped.
	OnStep func(step int)
}

// groups light steps by beat, like the drum machines.
var groups = [4]pixel.Slot{pixel.Bad, pixel.Warn, pixel.Good, pixel.Info}

// StepSequencer toggles 16 steps per track; a playhead runs along.
func StepSequencer[V ui.ListValue[input.Option]](text string, tracks V, steps *ui.Signal[[][16]bool], o StepSequencerOptions) ui.Element {
	need("StepSequencer", text, "tracks", tracks)
	need("StepSequencer", text, "steps", steps)
	k, c, list := pixel.K(), ui.Current(), reader[input.Option](tracks)
	if len(ui.Untrack(list)) == 0 {
		panic(fmt.Sprintf("media: StepSequencer has %d tracks and %d rows", 0, len(ui.Untrack(steps.Get))))
	}
	tempo, playing := pixel.Flag(o.Tempo), pixel.Flag(o.Playing)
	per := func() time.Duration {
		t := pixel.Or("StepSequencer Tempo", tempo.Get(), 120)
		// S5 caps the playhead at fifteen steps a second.
		if t > 225 {
			panic(fmt.Sprintf("media: StepSequencer Tempo %d over 225", t))
		}
		return time.Minute / time.Duration(4*t)
	}
	check(func() {
		per()
		t, s := list(), steps.Get()
		if len(t) != len(s) {
			panic(fmt.Sprintf("media: StepSequencer has %d tracks and %d rows", len(t), len(s)))
		}
		seen := map[string]bool{}
		for _, tr := range t {
			if seen[tr.ID] {
				panic(fmt.Sprintf("media: StepSequencer %q duplicate key %v (keys must be unique)", text, tr.ID))
			}
			seen[tr.ID] = true
		}
	})
	since := ui.NewSignal(time.Time{})
	ui.Watch(playing.Get, func(on, _ bool) {
		if on {
			since.Set(c.Now())
		} else {
			since.Set(time.Time{})
		}
	})
	// The playhead is the music; Reduce Motion keeps it.
	now := pixel.At(func(now time.Time) time.Time {
		from := since.Get()
		if from.IsZero() {
			return time.Time{}
		}
		p := per()
		return from.Add((max(0, now.Sub(from))/p + 1) * p)
	})
	ui.Watch(now.Get, func(t, _ time.Time) {
		if from := since.Peek(); !from.IsZero() && t.Before(from) {
			since.Set(t)
		}
	})
	step := ui.NewMemo(func() int {
		from := since.Get()
		if from.IsZero() {
			return -1
		}
		return int(max(0, now.Get().Sub(from))/per()) % 16
	})
	if o.OnStep != nil {
		ui.Watch(step.Get, func(s, _ int) { o.OnStep(s) })
	}
	labels := ui.NewMemo(func() int {
		w := 0
		for _, t := range list() {
			w = max(w, pixel.Measure(t.Label)+4)
		}
		return w
	})
	wide := func() float32 { return k.D(labels.Get()) }
	col := ui.Column().Style(style.Gap(k.D(2)))
	return col.Children(func() {
		ui.Row().Children(func() {
			ui.Box().Style(style.Width(wide), style.Height(k.D(4)))
			leds := ui.Box().Style(size(k, 16*12, 4))
			pixel.Paint(k, leds, func(g pixel.Canvas) {
				for i := range 16 {
					led := pixel.Shade
					if i == step.Peek() {
						led = pixel.Bad
					}
					g.Rect(i*12+3, 0, 5, 3, led)
				}
			}, func() { step.Get() })
		})
		ui.Row().Children(func() {
			side := ui.Box().Style(style.Width(wide), style.Height(func() float32 { return k.D(12 * len(list())) }))
			pixel.Paint(k, side, func(g pixel.Canvas) {
				for i, t := range ui.Untrack(list) {
					g.Text(0, i*12, t.Label, pixel.Ink, 1)
				}
			}, func() { list() })
			grid(col, k, text, list, steps, step)
		})
	})
}

// grid is the Pad of steps; picking one toggles it.
func grid(root ui.Element, k pixel.Kit, text string, list func() []input.Option, steps *ui.Signal[[][16]bool], step *ui.Memo[int]) {
	cur := ui.NewSignal(0)
	// The cursor stays inside shrunk tracks.
	ui.Watch(func() int {
		// The clamp depends on the cursor too.
		cur.Get()
		return 16 * len(list())
	}, func(n, _ int) {
		if cur.Peek() > n-1 {
			cur.Set(max(0, n-1))
		}
	})
	cells := func() pixel.Cells { return pixel.Cells{Cols: 16, N: 16 * len(list()), W: 12, H: 12} }
	el := pixel.Pad(text, cells, cur, func(i int) {
		t, s := ui.Untrack(list), slices.Clone(steps.Peek())
		if i/16 >= len(t) || i/16 >= len(s) {
			return
		}
		s[i/16][i%16] = !s[i/16][i%16]
		slog.Debug("8bit: step sequencer", "label", text, "track", t[i/16].Label, "step", i%16+1, "on", s[i/16][i%16])
		steps.Set(s)
		root.SetChanged()
	})
	el.Description(func() string {
		t, s, at := list(), steps.Get(), cur.Get()
		if at/16 >= len(t) || at/16 >= len(s) {
			return ""
		}
		state := k.Msg("off")
		if s[at/16][at%16] {
			state = k.Msg("on")
		}
		return fmt.Sprintf("%s, %d, %s", t[at/16].Label, at%16+1, state)
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		at, s, st := cur.Peek(), steps.Peek(), g.State(el)
		for i := range 16 * min(len(s), len(ui.Untrack(list))) {
			x, y, col := i%16*12, i/16*12, i%16
			if i == at && st.Focus {
				g.Cursor(x, y, 12, 12)
			}
			if !s[i/16][col] {
				g.Frame(x+1, y+1, 10, 10, pixel.Sunken, pixel.Well)
				continue
			}
			g.Frame(x+1, y+1, 10, 10, pixel.Raised, groups[col/4])
			if col == step.Peek() {
				g.Rect(x+3, y+3, 6, 6, pixel.Lit)
			}
		}
		g.Finish(st)
	}, func() {
		cur.Get()
		steps.Get()
		step.Get()
		list()
	})
}
