package text

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var more = pixel.MustSprite(`
	#####
	.###.
	..#..
`)

type TypewriterOptions struct {
	// CPS is characters per second; zero means 20.
	CPS  int
	Slot pixel.Slot
	// OnDone runs once per text, as all of it shows.
	OnDone func()
}

// typing is a text, its first step and its end.
type typing struct {
	text  string
	start int
	done  bool
}

// typed is how many of total glyphs steps have shown.
func typed(steps, cps, fps, total int) int {
	// A clock stepping back holds at zero.
	return min(total, max(0, steps)*cps/fps)
}

// Typewriter reveals s; a click or Enter shows the rest.
func Typewriter[S ui.StringValue](s S, o TypewriterOptions) ui.Element {
	k, c, read := pixel.K(), ui.Current(), words("Typewriter", s, o.Slot)
	cps := pixel.Or("Typewriter CPS", o.CPS, 20)
	if cps > 1000 {
		panic(fmt.Sprintf("text: Typewriter CPS %d over 1000", cps))
	}
	// S5 steps at 4–15 fps; fast typing shows more.
	fps := max(4, min(cps, 15))
	// Until its text lands there is nothing to end.
	run := ui.NewSignal(typing{done: true})
	ui.Watch(read.Get, func(s, _ string) { run.Set(typing{text: s, start: frame(c.Now(), fps)}) })
	now := pixel.At(func(now time.Time) time.Time {
		if run.Get().done || k.Reduce().Get() {
			return now
		}
		return time.Unix(0, int64(frame(now, fps)+1)*int64(period(fps)))
	})

	el := pixel.Shell(ui.Box().Role(ui.RoleText).Label(read).Focusable())
	// Lines leave room for the mark; glyphs count, not runes.
	lines := func(width int) []string { return pixel.Wrap(read.Peek(), max(0, width-8), 0) }
	total := ui.NewMemo(func() (n int) {
		read.Get()
		for _, l := range lines(dots(k, el.Size().Get().Width)) {
			n += len([]rune(l))
		}
		return n
	})
	shown := ui.NewMemo(func() int {
		r := run.Get()
		switch {
		case r.text != read.Get():
			return 0
		case r.done || k.Reduce().Get():
			return total.Get()
		}
		return typed(frame(now.Get(), fps)-r.start, cps, fps, total.Get())
	})
	finish := func() {
		r := run.Peek()
		if r.done {
			return
		}
		r.done = true
		run.Set(r)
		slog.Debug("8bit: typewriter done", "glyphs", total.Peek())
		if o.OnDone != nil {
			o.OnDone()
		}
	}
	type end struct {
		typing
		out bool
	}
	ui.Watch(func() end {
		r := run.Get()
		return end{r, r.text == read.Get() && shown.Get() == total.Get()}
	}, func(e, _ end) {
		if e.out {
			finish()
		}
	})
	el.OnClick(finish)
	flow(k, el, read, func(width int) int { return len(lines(width)) * pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		lines, left, end := lines(g.W), shown.Peek(), 0
		out := left == total.Peek()
		if out {
			// A new width wraps before total has counted it.
			left = len([]rune(read.Peek()))
		}
		for i, l := range lines {
			lr := []rune(l)
			n := min(len(lr), max(0, left))
			g.Text(0, i*pixel.LineHeight, string(lr[:n]), o.Slot, 1)
			left -= len(lr)
			end = pixel.Measure(string(lr[:n]))
		}
		if out && g.Step(4)%4 < 2 {
			g.Sprite(end+3, len(lines)*pixel.LineHeight-6, more, 0, pixel.Accent, 1)
		}
		if g.State(el).Focus {
			g.FocusMark(0, 0, g.W, g.H)
		}
	}, func() { shown.Get(); total.Get() })
	return el
}
