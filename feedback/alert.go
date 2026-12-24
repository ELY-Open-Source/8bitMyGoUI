package feedback

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Kind is a message's tone.
type Kind uint8

const (
	Info Kind = iota
	Success
	Warning
	Danger
)

// look is a kind's slot and icon.
func (k Kind) look() (pixel.Slot, *pixel.Sprite) {
	switch k {
	case Info:
		return pixel.Info, icon.Info
	case Success:
		return pixel.Good, icon.Check
	case Warning:
		return pixel.Warn, icon.Warning
	case Danger:
		return pixel.Bad, icon.Error
	}
	panic(fmt.Sprintf("feedback: unknown Kind %d", k))
}

type AlertOptions struct {
	Kind Kind
	// Closable adds a × that calls OnClose.
	Closable bool
	OnClose  func()
}

// closeButton is the × of a message.
func closeButton(k pixel.Kit, onClick func()) {
	input.IconButton(pixel.Fixed(icon.Close), k.Msg("close"), onClick, input.IconButtonOptions{Variant: pixel.Fixed(input.Ghost), Size: input.Small})
}

// Alert is a framed callout: icon, title and text.
func Alert[T, M ui.StringValue](title T, message M, o AlertOptions) ui.Element {
	need("Alert", "title", title)
	head := pixel.Str(title)
	need(who("Alert", head.Peek()), "message", message)
	body := pixel.Str(message)
	slot, sp := o.Kind.look()
	k := pixel.K()
	el := ui.Row().Role(ui.RoleStatus).Label(head).Style(style.Gap(k.D(6)), style.Padding(k.D(6), k.D(8), k.D(6), k.D(10)), style.Align(style.Start))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face)
		g.Rect(3, 3, 3, g.H-6, slot)
	}, nil)
	return el.Children(func() {
		display.Icon(sp, display.IconOptions{Slot: slot})
		ui.Column().Style(style.Grow(1), style.Gap(k.D(2))).Children(func() {
			pixel.Text(head, pixel.TextOptions{Slot: slot})
			text.Paragraph(body, text.ParagraphOptions{})
		})
		if o.Closable {
			closeButton(k, func() {
				slog.Debug("8bit: alert closed", "title", head.Peek())
				if o.OnClose != nil {
					o.OnClose()
				}
			})
		}
	})
}
