package datetime

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Dial size in dots: the arc's middle, radius and box.
const dialW, dialH, dialR = 96, 56, 40

// SunDial arcs the sun or moon; a drag sets hour.
func SunDial(text string, hour *ui.Signal[int]) ui.Element {
	needs("SunDial", text, "hour signal", hour)
	k := pixel.K()
	valid := ui.NewMemo(func() int {
		h := hour.Get()
		if h < 0 || h > 23 {
			panic(fmt.Sprintf("datetime: SunDial hour %d outside 0–23", h))
		}
		return h
	})
	valid.Peek()
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleSlider).Label(text))
	set := func(h int) {
		if h == hour.Peek() {
			return
		}
		hour.Set(h)
		slog.Debug("8bit: sundial", "label", text, "hour", h)
		el.SetChanged()
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyLeft:
			set((hour.Peek() + 23) % 24)
		case ev.Key == ui.KeyRight:
			set((hour.Peek() + 1) % 24)
		default:
			return false
		}
		return true
	})
	// The width spans the whole day, midnight to midnight.
	el.OnPointer(func(ev ui.PointerEvent) {
		if (ev.Kind == ui.PointerPress || ev.Kind == ui.PointerMove) && ev.Button == 0 && !k.Inert().Peek() {
			set(max(0, min(23, int(ev.X/k.D(dialW)*24))))
		}
	})
	label := ui.NewMemo(func() string { return fmt.Sprintf("%02d:00", valid.Get()) })
	el.Description(label)
	el.Style(style.Width(k.D(dialW)), style.Height(k.D(dialH)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, h := g.State(el), valid.Peek()
		sky, body := pixel.Lit, icon.Sun
		if h < 6 || h >= 18 {
			sky, body = pixel.Shade, icon.Moon
		}
		g.Frame(0, 0, g.W, g.H, pixel.Sunken, sky)
		cx, cy := dialW/2, dialH-6
		g.HLine(2, cy, dialW-4, pixel.Edge)
		for i := 0; i <= 48; i += 2 {
			a := math.Pi * float64(i) / 48
			g.Dot(cx+int(math.Round(dialR*math.Cos(a))), cy-int(math.Round(dialR*math.Sin(a))), pixel.Faint)
		}
		a := math.Pi * (1 - float64((h+18)%12)/12)
		x, y := cx+int(math.Round(dialR*math.Cos(a))), cy-int(math.Round(dialR*math.Sin(a)))
		g.Sprite(x-body.W/2, y-body.H/2, body, 0, pixel.Ink, 1)
		g.Micro(3, 3, label.Peek(), pixel.Ink, 1)
		g.Finish(st)
	}, func() { label.Get() })
	return el
}
