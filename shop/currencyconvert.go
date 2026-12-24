package shop

import (
	"fmt"
	"log/slog"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CurrencyConvertOptions struct {
	// Rate is gold per gem; zero means 100.
	Rate int
	// OnConvert hears how many gems were bought.
	OnConvert func(gems int)
}

// CurrencyConvert trades gold for gems at a rate.
func CurrencyConvert(text string, gold, gems *ui.Signal[int], o CurrencyConvertOptions) ui.Element {
	need("CurrencyConvert", text, gold != nil, "gold")
	need("CurrencyConvert", text, gems != nil, "gems")
	k := pixel.K()
	rate := pixel.Or("CurrencyConvert Rate", o.Rate, 100)
	// No more gems than gold buys or an int holds.
	most := ui.NewMemo(func() int {
		g, m := gold.Get(), gems.Get()
		amount("CurrencyConvert gold", g)
		amount("CurrencyConvert gems", m)
		return min(g/rate, math.MaxInt-m)
	})
	n := ui.NewSignal(1)
	ui.Watch(most.Get, func(most, _ int) { n.Set(max(1, min(n.Peek(), most))) })
	short := func() bool { return most.Get() < 1 }
	root := ui.Column().Role(ui.RoleGroup).Label(text)
	root.Style(style.Gap(k.D(4)))
	return root.Children(func() {
		pixel.Text(fmt.Sprintf(k.Msg("rate"), rate), pixel.TextOptions{Slot: pixel.Faint})
		pixel.Show(short, func() {
			pixel.Text(k.Msg("not_enough"), pixel.TextOptions{Slot: pixel.Bad})
		}, func() {
			row := ui.Row()
			row.Style(style.Gap(k.D(6)), style.Align(style.Center))
			row.Children(func() {
				// n may lag a falling limit by one effect.
				Quantity(k.Msg("gems"), n, QuantityOptions{Min: 1, Max: func() int { return max(1, most.Get(), n.Get()) }})
				money(k, Gold, func() int { return n.Get() * rate }, pixel.Ink)
			})
		})
		convert := input.Button(k.Msg("convert"), func() {
			// The signals may have moved since the last frame.
			bought := min(n.Peek(), most.Peek())
			if bought < 1 {
				return
			}
			// Spent and bought together, so n is clamped once.
			gold.Set(gold.Peek() - bought*rate)
			gems.Set(gems.Peek() + bought)
			slog.Debug("8bit: convert", "label", text, "gems", bought)
			root.SetChanged()
			if o.OnConvert != nil {
				o.OnConvert(bought)
			}
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)}).Disabled(short)
		pixel.Park(convert, short)
	})
}
