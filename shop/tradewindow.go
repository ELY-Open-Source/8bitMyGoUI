package shop

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Trade is who has confirmed it.
type Trade struct {
	Mine, Theirs bool
}

type TradeWindowOptions struct {
	// OnTrade hears both confirms landing.
	OnTrade func()
}

const tradeSlots = 8

// offer is one side's items, comparable to see changes.
type offer struct {
	items [tradeSlots]data.Item
	n     int
}

// TradeWindow shows two offers; both sides must confirm.
func TradeWindow[M, T ui.ListValue[data.Item]](text, partner string, mine M, theirs T, t *ui.Signal[Trade], o TradeWindowOptions) ui.Element {
	need("TradeWindow", text, !pixel.IsNil(mine), "mine")
	need("TradeWindow", text, !pixel.IsNil(theirs), "theirs")
	need("TradeWindow", text, t != nil, "t")
	k := pixel.K()
	readMine, readTheirs := getter[data.Item](mine), getter[data.Item](theirs)
	offers := ui.NewMemo(func() (both [2]offer) {
		a, b := readMine(), readTheirs()
		if partner == "" || len(a) > tradeSlots || len(b) > tradeSlots {
			panic(fmt.Sprintf("shop: TradeWindow with %q, %d and %d items", partner, len(a), len(b)))
		}
		both[0].n, both[1].n = copy(both[0].items[:], a), copy(both[1].items[:], b)
		return both
	})
	root := ui.Column().Role(ui.RoleGroup).Label(text)
	root.Style(style.Gap(k.D(6)), style.Align(style.Center))
	// Any change to an offer withdraws both confirms.
	seen := false
	ui.Watch(offers.Get, func(_, _ [2]offer) {
		if v := t.Peek(); seen && (v.Mine || v.Theirs) {
			t.Set(Trade{})
			slog.Debug("8bit: trade offer changed", "label", text)
		}
		seen = true
	})
	agreed := ui.NewMemo(func() bool { v := t.Get(); return v.Mine && v.Theirs })
	// Watched after the offers, so a changed one never trades.
	ui.Watch(agreed.Get, func(done, _ bool) {
		if !done {
			return
		}
		slog.Debug("8bit: trade done", "label", text)
		if o.OnTrade != nil {
			o.OnTrade()
		}
	})
	mineOK := func() bool { return t.Get().Mine }
	return root.Children(func() {
		row := ui.Row()
		row.Style(style.Gap(k.D(8)))
		row.Children(func() {
			side(k, k.Msg("you"), func() offer { return offers.Get()[0] }, mineOK)
			side(k, partner, func() offer { return offers.Get()[1] }, func() bool { return t.Get().Theirs })
		})
		label := func() string {
			if mineOK() {
				return k.Msg("cancel")
			}
			return k.Msg("confirm")
		}
		variant := func() input.Variant {
			if mineOK() {
				return input.Normal
			}
			return input.Primary
		}
		input.Button(label, func() {
			v := t.Peek()
			v.Mine = !v.Mine
			t.Set(v)
			slog.Debug("8bit: trade confirm", "label", text, "mine", v.Mine)
			root.SetChanged()
		}, input.ButtonOptions{Variant: variant})
		pixel.Show(agreed, func() {
			pixel.Text(k.Msg("traded"), pixel.TextOptions{Slot: pixel.Good, Scale: 2})
		})
	})
}

// side is one offer: who, eight slots and a stamp.
func side(k pixel.Kit, who string, read func() offer, ok func() bool) {
	items := ui.NewMemo(read)
	layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well}, func() {
		col := ui.Column()
		col.Style(style.Gap(k.D(3)))
		col.Children(func() {
			pixel.Text(who, pixel.TextOptions{})
			w := 4*data.SlotSize + 3*2
			slots := ui.Box().Role(ui.RoleList).Label(who).Description(func() string {
				o := items.Get()
				said := make([]string, o.n)
				for i, it := range o.items[:o.n] {
					said[i] = it.String()
				}
				return strings.Join(said, ", ")
			})
			slots.Style(style.Width(k.D(w)), style.Height(k.D(2*data.SlotSize+2)))
			pixel.Paint(k, slots, func(g pixel.Canvas) {
				o := items.Peek()
				for i := range tradeSlots {
					data.DrawSlot(g, i%4*(data.SlotSize+2), i/4*(data.SlotSize+2), o.items[i], data.ItemSlotOptions{})
				}
			}, func() { items.Get() })
			stamp := func() string {
				if ok() {
					return k.Msg("confirmed")
				}
				return k.Msg("waiting")
			}
			pixel.Text(stamp, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
				if ok() {
					return pixel.Good
				}
				return pixel.Faint
			}})
		})
	})
}
