package feedback

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type BannerOptions struct {
	Kind Kind
	// Actions make buttons; OnAction hears the one clicked.
	Actions  []input.Option
	OnAction func(id string)
	// Dismissable adds a × that calls OnDismiss.
	Dismissable bool
	OnDismiss   func()
}

// Banner is a full-width strip with a message and actions.
func Banner(message string, o BannerOptions) ui.Element {
	slot, sp := o.Kind.look()
	seen := map[string]bool{}
	for _, a := range o.Actions {
		if seen[a.ID] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", "feedback: "+who("Banner", message), a.ID))
		}
		seen[a.ID] = true
	}
	k := pixel.K()
	el := ui.Row().Role(ui.RoleStatus).Label(message).Style(style.Gap(k.D(6)), style.Padding(k.D(4), k.D(8)), style.Align(style.Center))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Dither(0, 0, g.W, g.H, slot, pixel.Face, 12)
		g.HLine(0, g.H-1, g.W, slot)
	}, nil)
	return el.Children(func() {
		display.Icon(sp, display.IconOptions{Slot: slot})
		ui.Column().Style(style.Grow(1)).Children(func() { text.Paragraph(message, text.ParagraphOptions{}) })
		for _, a := range o.Actions {
			input.Button(a.Label, func() {
				slog.Debug("8bit: banner", "action", a.ID, "dismissed", false)
				if o.OnAction != nil {
					o.OnAction(a.ID)
				}
			}, input.ButtonOptions{Size: input.Small})
		}
		if o.Dismissable {
			closeButton(k, func() {
				slog.Debug("8bit: banner", "action", "", "dismissed", true)
				if o.OnDismiss != nil {
					o.OnDismiss()
				}
			})
		}
	})
}
