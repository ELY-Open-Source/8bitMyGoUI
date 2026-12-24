package shop

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CheckoutOptions struct {
	// OnDone hears the order being placed.
	OnDone func()
}

// Checkout walks CART, PAY and CONFIRM, then says THANK YOU!
func Checkout(text string, step *ui.Signal[int], o CheckoutOptions, content func()) ui.Element {
	need("Checkout", text, step != nil, "step")
	need("Checkout", text, content != nil, "content")
	k := pixel.K()
	labels := strings.Fields(k.Msg("checkout_steps"))
	last := len(labels) - 1
	at := ui.NewMemo(func() int {
		s := step.Get()
		if s < 0 || s > last {
			panic(fmt.Sprintf("shop: Checkout step %d of %d", s, len(labels)))
		}
		return s
	})
	root := ui.Column().Role(ui.RoleGroup).Label(text)
	root.Style(style.Gap(k.D(6)))
	move := func(by int) {
		step.Set(at.Peek() + by)
		slog.Debug("8bit: checkout", "label", text, "step", step.Peek())
		placed := step.Peek() == last
		root.SetChanged()
		if placed && o.OnDone != nil {
			o.OnDone()
		}
	}
	return root.Children(func() {
		navigation.Steps(labels, at.Get, navigation.StepsOptions{})
		pixel.Show(func() bool { return at.Get() == last }, func() {
			pixel.Text(k.Msg("thank_you"), pixel.TextOptions{Slot: pixel.Good, Scale: 2})
		}, func() {
			// A wrapper per step keeps NEXT in place; off, veiled.
			pixel.DynamicOn(at.Get, func(s int) {
				if s == last {
					return
				}
				in := ui.Column()
				in.Children(content)
				k.Follow(in, nil)
				in.DrawOver(func(p *ui.Painter, r ui.Rect) {
					// Disabled leaves out a window's veil, as wanted.
					if g := k.Canvas(p, r); g.State(in).Disabled {
						g.Checker(0, 0, g.W, g.H, pixel.Face)
					}
				})
			})
			row := ui.Row()
			row.Style(style.Gap(k.D(6)))
			row.Children(func() {
				first := func() bool { return at.Get() == 0 }
				back := input.Button(k.Msg("back"), func() {
					if at.Peek() > 0 {
						move(-1)
					}
				}, input.ButtonOptions{}).Disabled(first)
				pixel.Park(back, first)
				// The last step before THANK YOU! places the order.
				next := func() string {
					if at.Get() == last-1 {
						return k.Msg("place_order")
					}
					return k.Msg("next_step")
				}
				input.Button(next, func() {
					if at.Peek() < last {
						move(1)
					}
				}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
			})
		})
	})
}
