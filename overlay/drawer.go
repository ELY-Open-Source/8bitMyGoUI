package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DrawerOptions struct {
	// Side is the edge it slides from.
	Side display.Side
	// Size is its depth in dots; zero means 160.
	Size int
	// Disabled follows; it makes the content inert.
	Disabled func() bool
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// Drawer slides a panel in from an edge in steps.
func Drawer(text string, open *ui.Signal[bool], o DrawerOptions, content func()) {
	who := named("Drawer", text)
	need(who, "open", open)
	need(who, "content", content)
	if o.Side > display.Right {
		panic("overlay: unknown Drawer Side")
	}
	k, size, disabled := pixel.K(), pixel.Or("Drawer Size", o.Size, 160), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: drawer closed", "label", text)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	mounted := open.Peek()
	ui.Watch(open.Get, func(on, _ bool) { mounted = mounted && on })
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		left := arriving(&mounted)
		off := func() s.Length { return s.Offset(-k.D(left.Get() * size / 4)) }
		panel.Label(text).Style(s.Position(s.Absolute), s.Padding(k.D(8)))
		switch o.Side {
		case display.Left:
			panel.Style(s.Top(0), s.Bottom(0), s.Left(off), s.Width(k.D(size)))
		case display.Right:
			panel.Style(s.Top(0), s.Bottom(0), s.Right(off), s.Width(k.D(size)))
		case display.Top:
			panel.Style(s.Left(0), s.Right(0), s.Top(off), s.Height(k.D(size)))
		case display.Bottom:
			panel.Style(s.Left(0), s.Right(0), s.Bottom(off), s.Height(k.D(size)))
		}
		frame(panel)
		veiled(disabled.Get, content, s.Grow(1))
	})
}
