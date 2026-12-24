package code

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SpriteSheetOptions struct {
	// Scale is dots per sprite dot, 1–4; zero means 2.
	Scale int
	// Columns of frames; zero means 4.
	Columns int
	// FPS is the playback speed, 4–15; zero means 6.
	FPS int
}

// sheet is the frame play began on, and when.
type sheet struct {
	from  int
	since time.Time
}

// SpriteSheet lays frames in a grid; playing steps through them.
func SpriteSheet(text string, sp *pixel.Sprite, frame *ui.Signal[int], playing *ui.Signal[bool], o SpriteSheetOptions) ui.Element {
	need("SpriteSheet", text, "sprite", sp)
	need("SpriteSheet", text, "frame signal", frame)
	need("SpriteSheet", text, "playing signal", playing)
	k, c := pixel.K(), ui.Current()
	n, s := sp.Frames(), pixel.Or("SpriteSheet Scale", o.Scale, 2)
	fps, cols := pixel.Or("SpriteSheet FPS", o.FPS, 6), min(n, pixel.Or("SpriteSheet Columns", o.Columns, 4))
	shown := ui.NewMemo(func() int {
		f := frame.Get()
		if s > 4 || f < 0 || f >= n {
			panic(fmt.Sprintf("code: SpriteSheet frame %d of %d at scale %d", f, n, s))
		}
		return f
	})
	shown.Peek()
	if fps < 4 || fps > 15 {
		panic(fmt.Sprintf("code: SpriteSheet FPS %d outside 4–15", fps))
	}
	// Playback is the content asked for, so it keeps time.
	start := ui.NewSignal(sheet{})
	ui.Watch(playing.Get, func(on, _ bool) {
		if on {
			start.Set(sheet{frame.Peek(), c.Now()})
		} else {
			start.Set(sheet{})
		}
	})
	per := time.Second / time.Duration(fps)
	steps := func(sh sheet, now time.Time) int { return int(max(0, now.Sub(sh.since)) / per) }
	now := pixel.At(func(now time.Time) time.Time {
		sh := start.Get()
		if sh.since.IsZero() {
			return time.Time{}
		}
		return sh.since.Add(time.Duration(steps(sh, now)+1) * per)
	})
	type tick struct {
		from, steps int
		on          bool
	}
	ui.Watch(func() tick {
		sh, t := start.Get(), now.Get()
		if sh.since.IsZero() {
			return tick{}
		}
		return tick{sh.from, steps(sh, t), true}
	}, func(t, _ tick) {
		if t.on {
			frame.Set((t.from + t.steps) % n)
		}
	})
	cw, ch := sp.W*s+4, sp.H*s+4
	root := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start))
	changed := func() {
		slog.Debug("8bit: sprite sheet", "label", text, "frame", frame.Peek(), "playing", playing.Peek())
		root.SetChanged()
	}
	return root.Children(func() {
		el := pixel.Pad(text, pixel.Fixed(pixel.Cells{Cols: cols, N: n, W: cw, H: ch}), frame, nil)
		el.OnChange(func() {
			if playing.Peek() {
				start.Set(sheet{frame.Peek(), c.Now()})
			}
			changed()
		})
		el.Description(func() string { return fmt.Sprintf("%d / %d", shown.Get()+1, n) })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			at := shown.Peek()
			for i := range n {
				x, y := i%cols*cw, i/cols*ch
				g.Frame(x, y, cw, ch, pixel.Flat, pixel.Well)
				if i == at {
					g.Cursor(x, y, cw, ch)
				}
				g.Sprite(x+2, y+2, sp, i, pixel.Ink, s)
			}
			g.Finish(g.State(el))
		}, func() { shown.Get() })
		ui.Column().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
			// The preview doubles the grid's scale, up to 4.
			big := min(4, 2*s)
			view := ui.Box().Style(style.Size(k.D(sp.W*big+8), style.Length(k.D(sp.H*big+8)))).Role(ui.RoleImage).
				Label(func() string { return fmt.Sprintf("%s %d", text, shown.Get()+1) })
			pixel.Paint(k, view, func(g pixel.Canvas) {
				g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
				g.Sprite(4, 4, sp, shown.Peek(), pixel.Ink, big)
			}, func() { shown.Get() })
			sym := func() *pixel.Sprite {
				if playing.Get() {
					return icon.Pause
				}
				return icon.Play
			}
			input.Toggle("", playing, input.ToggleOptions{Icon: sym, Label: k.Msg("play")}).OnChange(changed)
		})
	})
}
