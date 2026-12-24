package datetime

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// TimeInput edits HH:MM; Up and Down step, digits type.
func TimeInput(text string, tm *ui.Signal[time.Time]) ui.Element {
	needs("TimeInput", text, "tm signal", tm)
	k := pixel.K()
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleTextField).Label(text))
	// seg is the segment edited, first a digit typed.
	seg, first := ui.NewSignal(0), -1
	set := func(hour, minute int) {
		old := tm.Peek()
		to := time.Date(old.Year(), old.Month(), old.Day(), hour, minute, 0, 0, old.Location())
		if to.Equal(old) {
			return
		}
		tm.Set(to)
		slog.Debug("8bit: time input", "label", text, "time", to.Format("15:04"))
		el.SetChanged()
	}
	step := func(d int) {
		h, m := tm.Peek().Hour(), tm.Peek().Minute()
		if seg.Peek() == 0 {
			set((h+d+24)%24, m)
		} else {
			set(h, (m+d+60)%60)
		}
		first = -1
	}
	digit := func(d int) {
		top := 23
		if seg.Peek() == 1 {
			top = 59
		}
		v := d
		if first >= 0 && first*10+d <= top {
			v = first*10 + d
		}
		if seg.Peek() == 0 {
			set(v, tm.Peek().Minute())
		} else {
			set(tm.Peek().Hour(), v)
		}
		// A second digit ends a segment; hours pass to minutes.
		if first >= 0 {
			first = -1
			seg.Set(1)
		} else {
			first = d
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch {
		case ev.Key == ui.KeyUp:
			step(1)
		case ev.Key == ui.KeyDown:
			step(-1)
		case ev.Key == ui.KeyLeft:
			seg.Set(0)
			first = -1
		case ev.Key == ui.KeyRight:
			seg.Set(1)
			first = -1
		case ev.Key >= ui.Key0 && ev.Key <= ui.Key0+9:
			digit(int(ev.Key - ui.Key0))
		case ev.Key != ui.KeyEnter && ev.Key != ui.KeySpace:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		box := el.LayoutBounds()
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= box.W || ev.Y >= box.H {
			return
		}
		first = -1
		if int(ev.X/k.Dot()) >= 4+pixel.Measure("00:") {
			seg.Set(1)
		} else {
			seg.Set(0)
		}
	})
	shown := ui.NewMemo(func() string { return tm.Get().Format("15:04") })
	el.Description(shown)
	el.Style(style.Width(k.D(pixel.Measure("00:00")+10)), style.Height(k.D(pixel.LineHeight+6)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, s := g.State(el), shown.Peek()
		g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
		at := 5
		for i, part := range []string{s[:2], ":", s[3:]} {
			ink, w := pixel.Ink, pixel.Measure(part)
			if st.Focus && (i == 0 && seg.Peek() == 0 || i == 2 && seg.Peek() == 1) {
				g.Rect(at-1, 2, w+2, g.H-4, pixel.Accent)
				ink = pixel.AccentInk
			}
			g.Text(at, 3, part, ink, 1)
			at += w
		}
		g.Finish(st)
	}, func() {
		shown.Get()
		seg.Get()
	})
	return el
}
