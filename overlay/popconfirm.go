package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PopconfirmOptions struct {
	// OnCancel runs after NO, Escape or a press outside.
	OnCancel func()
}

// Popconfirm asks question in a bubble before its button acts.
func Popconfirm[T, Q ui.StringValue](text T, question Q, onConfirm func(), o PopconfirmOptions) ui.Element {
	need("Popconfirm", "text", text)
	name := pixel.Str(text)
	who := named("Popconfirm", name.Peek())
	need(who, "question", question)
	need(who, "onConfirm", onConfirm)
	k, c, ask := pixel.K(), ui.Current(), pixel.Str(question)
	open := ui.NewSignal(false)
	cancel := func() {
		slog.Debug("8bit: popconfirm", "label", name.Peek(), "yes", false)
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}
	shown := pixel.Dismissed(open, cancel)
	ui.Watch(k.Inert().Get, func(off, _ bool) {
		if off {
			open.Set(false)
		}
	})
	wrap := ui.Box()
	// A button the caller turned off closes its bubble.
	wrap.Draw(func(p *ui.Painter, r ui.Rect) {
		if k.Canvas(p, r).State(wrap).Disabled && open.Peek() {
			c.Post(func() { open.Set(false) })
		}
	})
	var button ui.Element
	wrap.Children(func() {
		button = input.Button(name, func() { open.Set(!k.Inert().Peek()) }, input.ButtonOptions{})
	})
	popover(ask, button, shown, 0, func() {
		ui.Column().Style(s.Gap(k.D(4))).Children(func() {
			pixel.Text(ask, pixel.TextOptions{})
			ui.Row().Style(s.Gap(k.D(4)), s.Justify(s.End)).Children(func() {
				input.Button(k.Msg("no"), func() { open.Set(false); cancel() }, input.ButtonOptions{Size: input.Small})
				input.Button(k.Msg("yes"), func() {
					open.Set(false)
					slog.Debug("8bit: popconfirm", "label", name.Peek(), "yes", true)
					onConfirm()
				}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
			})
		})
	})
	return wrap
}
