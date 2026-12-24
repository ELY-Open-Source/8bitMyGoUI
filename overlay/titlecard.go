package overlay

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TitleCardOptions struct {
	// Cue shows the card each time it changes.
	Cue func() int
	// Hold keeps the title up; zero means two seconds.
	Hold time.Duration
}

// TitleCard dithers in, holds title, dithers out; fills its parent.
func TitleCard[T ui.StringValue](title T, o TitleCardOptions) ui.Element {
	need("TitleCard", "title", title)
	words := pixel.Str(title)
	if o.Hold < 0 {
		panic("overlay: TitleCard Hold is negative")
	}
	k, c := pixel.K(), ui.Current()
	hold := o.Hold
	if hold == 0 {
		hold = 2 * time.Second
	}
	// Eight steps a second: four in, the hold, four out.
	const beat = time.Second / 8
	held := int(hold * 8 / time.Second)
	cue, start := pixel.Flag(o.Cue), ui.NewSignal(time.Time{})
	first := true
	ui.Watch(cue.Get, func(int, int) {
		if !first {
			start.Set(c.Now())
		}
		first = false
	})
	now := pixel.At(func(t time.Time) time.Time {
		from := start.Get()
		if n := t.Sub(from) / beat; !from.IsZero() && int(n) < held+8 {
			return from.Add((n + 1) * beat)
		}
		return time.Time{}
	})
	// step is -1 while the card is away.
	step := ui.NewMemo(func() int {
		t, from := now.Get(), start.Get()
		if from.IsZero() {
			return -1
		}
		if n := int(max(0, t.Sub(from)) / beat); n < held+8 {
			return n
		}
		return -1
	})
	e := ui.Box().Style(s.Grow(1), s.AlignSelf(s.Stretch))
	e.Children(func() {
		pixel.Show(func() bool { return step.Get() >= 0 }, func() {
			card := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).Role(ui.RoleStatus).Label(words)
			pixel.Paint(k, card, func(g pixel.Canvas) {
				n, level := step.Peek(), 16
				switch {
				case n < 0:
					return
				case g.Reduce():
				case n < 4:
					level = 4 * (n + 1)
				case n >= held+4:
					level = 4 * (held + 7 - n)
				}
				deep, light := dark(k.Palette().Peek())
				g.Veil(0, 0, g.W, g.H, deep, level)
				if level == 16 {
					g.Text((g.W-pixel.Measure(words.Peek())*2)/2, (g.H-pixel.LineHeight*2)/2, words.Peek(), light, 2)
				}
			}, func() {
				step.Get()
				words.Get()
			})
		})
	})
	return e
}
