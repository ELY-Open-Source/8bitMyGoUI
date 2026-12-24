package desk

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BootScreenOptions struct {
	// Memory counts up in kilobytes; zero means 640.
	Memory int
	// Width and Height are dots; zeros mean 320 by 200.
	Width, Height int
	// OnDone hears the last line show.
	OnDone func()
}

// BootScreen counts memory, then prints POST lines by the logo.
func BootScreen(title string, lines []string, o BootScreenOptions) ui.Element {
	k := pixel.K()
	mem := pixel.Or("BootScreen Memory", o.Memory, 640)
	w, h := pixel.Or("BootScreen Width", o.Width, 320), pixel.Or("BootScreen Height", o.Height, 200)
	if title == "" || mem < 1 || w < 120 || 6+(len(lines)+3)*pixel.LineHeight > h {
		panic(fmt.Sprintf("desk: BootScreen %q, %dK, %d lines in %d dots", title, mem, len(lines), h))
	}
	c := ui.Current()
	at := c.Now()
	// Counting takes 15 steps, a line 4; reduced, at once.
	total := 15 + 4*max(0, len(lines)-1)
	const step = time.Second / 15
	since := func(now time.Time) int { return int(min(max(0, now.Sub(at))/step, time.Duration(total))) }
	now := pixel.At(func(now time.Time) time.Time {
		if n := since(now); n < total {
			return at.Add(time.Duration(n+1) * step)
		}
		return now
	})
	reduce := k.Reduce()
	n := ui.NewMemo(func() int {
		if reduce.Get() {
			return total
		}
		return since(now.Get())
	})
	count := ui.NewMemo(func() string {
		kb := mem / 15 * min(n.Get(), 15)
		if n.Get() >= 15 {
			kb = mem
		}
		s := fmt.Sprintf(k.Msg("memory_test"), kb)
		if n.Get() >= 15 {
			s += " " + k.Msg("ok")
		}
		return s
	})
	e := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(h))).Role(ui.RoleStatus).Label(title).Description(count)
	done := false
	ui.Watch(func() bool { return n.Get() == total }, func(on, _ bool) {
		if !on || done {
			done = on
			return
		}
		done = true
		slog.Debug("8bit: boot screen done", "label", title)
		if o.OnDone != nil {
			o.OnDone()
		}
	})
	pixel.Paint(k, e, func(g pixel.Canvas) {
		g.Rect(0, 0, w, h, pixel.Well)
		g.Sprite(w-44, 6, icon.Star, 0, pixel.Warn, 3)
		g.Text(6, 6, pixel.Wrap(title, w-56, 1)[0], pixel.Ink, 1)
		g.Text(6, 6+2*pixel.LineHeight, pixel.Wrap(count.Peek(), w-56, 1)[0], pixel.Ink, 1)
		var shown []string
		if at := n.Peek(); at >= 15 {
			shown = lines[:max(0, min(len(lines), (at-15)/4+1))]
		}
		for i, l := range shown {
			g.Text(6, 6+(3+i)*pixel.LineHeight, pixel.Wrap(l, w-12, 1)[0], pixel.Faint, 1)
		}
	}, func() {
		n.Get()
		count.Get()
	})
	return e
}
