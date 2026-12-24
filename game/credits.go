package game

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Credit is a heading and the names under it.
type Credit struct {
	Heading string
	Names   []string
}

type CreditsOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	// Cue rolls them again each time it changes.
	Cue func() int
	// OnDone hears each roll end.
	OnDone func()
}

type creditLine struct {
	s    string
	slot pixel.Slot
}

// frame is one dot of the roll's time.
const frame = time.Second / 15

// Credits roll up until the last name rests mid-window.
func Credits[V ui.ListValue[Credit]](text string, credits V, o CreditsOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	w, h := pixel.Or("Credits Width", o.Width, 160), pixel.Or("Credits Height", o.Height, 96)
	all := followed(reader[Credit]("Credits", text, credits), func([]Credit) {})
	lines := ui.NewMemoFunc(func() []creditLine {
		var out []creditLine
		for i, cr := range all.Get() {
			if i > 0 {
				out = append(out, creditLine{})
			}
			out = append(out, creditLine{cr.Heading, pixel.Warn})
			for _, n := range cr.Names {
				out = append(out, creditLine{n, pixel.Ink})
			}
		}
		return out
	}, slices.Equal[[]creditLine])
	full := func() int { return len(lines.Get()) * pixel.LineHeight }
	// A dot a frame, until the last line centers.
	end := func() int { return h/2 + full() - pixel.LineHeight/2 }
	el := ui.Box().Role(ui.RoleGroup).Label(text).Description(func() string {
		var said []string
		for _, cr := range all.Get() {
			said = append(append(said, cr.Heading+":"), cr.Names...)
		}
		return strings.Join(said, " ")
	})
	at, run := ui.NewSignal(c.Now()), ui.NewSignal(0)
	cue, first := pixel.Flag(o.Cue), true
	ui.Watch(cue.Get, func(int, int) {
		if !first {
			at.Set(c.Now())
			run.Set(run.Peek() + 1)
			el.Repaint()
		}
		first = false
	})
	rolled := after(at, func() time.Duration { return time.Duration(end()) * frame })
	// Done comes once a roll.
	done := -1
	ui.Watch(func() [2]int {
		if k.Reduce().Get() || rolled.Get() {
			return [2]int{run.Get(), 1}
		}
		return [2]int{run.Get(), 0}
	}, func(now, _ [2]int) {
		if now[1] == 1 && done != now[0] {
			done = now[0]
			if o.OnDone != nil {
				o.OnDone()
			}
		}
	})
	sized(k, el, func() int { return w }, func() int {
		if k.Reduce().Get() {
			return full()
		}
		return h
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		shown, top, high := lines.Peek(), 0, g.H
		if !g.Reduce() {
			n := len(shown) * pixel.LineHeight
			top, high = h-since(g, at.Peek(), 15, h/2+n-pixel.LineHeight/2), h
		}
		g.Clip(0, 0, w, high, func() {
			for i, l := range shown {
				g.Text((w-pixel.Measure(l.s))/2, top+i*pixel.LineHeight, l.s, l.slot, 1)
			}
		})
	}, func() { lines.Get() })
	return el
}
