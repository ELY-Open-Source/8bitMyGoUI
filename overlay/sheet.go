package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SheetOptions struct {
	// Height is in dots; zero means 120.
	Height int
	// Disabled follows; it stops the pull and the content.
	Disabled func() bool
	// OnClose runs after a pull, Escape or outside press.
	OnClose func()
}

// Sheet rises from the bottom; drag its bar down.
func Sheet(text string, open *ui.Signal[bool], o SheetOptions, content func()) {
	who := named("Sheet", text)
	need(who, "open", open)
	need(who, "content", content)
	k, h, disabled := pixel.K(), pixel.Or("Sheet Height", o.Height, 120), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: sheet closed", "label", text)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	mounted := open.Peek()
	ui.Watch(open.Get, func(on, _ bool) { mounted = mounted && on })
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		left := arriving(&mounted)
		off := ui.NewMemo(func() bool { return disabled.Get() || k.Inert().Get() })
		pulled := ui.NewSignal(float32(0))
		ui.Watch(off.Get, func(on, _ bool) {
			if on {
				pulled.Set(0)
			}
		})
		drop := func() float32 { return float32(int(pulled.Get()/k.Dot())) * k.Dot() }
		panel.Label(text).Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(k.D(h)),
			s.Bottom(func() s.Length { return s.Offset(-k.D(left.Get()*h/4) - drop()) }))
		frame(panel)
		bar := ui.Box().Style(s.Height(k.D(10)), s.AlignSelf(s.Stretch)).Role(ui.RoleNone)
		held, last := false, float32(0)
		bar.OnPointer(func(ev ui.PointerEvent) {
			switch {
			case off.Peek():
				held = false
				pulled.Set(0)
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				held, last = true, ev.Window.Y
			case ev.Kind == ui.PointerMove && held:
				pulled.Set(max(0, pulled.Peek()+ev.Window.Y-last))
				last = ev.Window.Y
			case ev.Kind == ui.PointerRelease && held:
				held = false
				if pulled.Peek() > k.D(h/3) {
					shown.Set(false)
				}
				pulled.Set(0)
			case ev.Kind == ui.PointerCancel:
				held = false
				pulled.Set(0)
			}
		})
		pixel.Paint(k, bar, func(g pixel.Canvas) { g.Rect((g.W-24)/2, 4, 24, 2, pixel.Shade) }, nil)
		veiled(disabled.Get, content, s.Grow(1), s.Padding(0, k.D(8), k.D(8), k.D(8)))
	})
}
