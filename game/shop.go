package game

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Ware is an item for sale; Owned counts those held.
type Ware struct {
	ID           string
	Item         data.Item
	Price, Owned int
}

func wareID(w Ware) string { return w.ID }

type ShopOptions struct {
	// OnBuy and OnSell hear each trade.
	OnBuy, OnSell func(id string)
}

// Shop buys at price, sells at half; dear wares fade.
func Shop(text string, wares *ui.Signal[[]Ware], gold *ui.Signal[int], o ShopOptions) ui.Element {
	k := pixel.K()
	need("Shop", text, "non-nil wares signal", wares)
	need("Shop", text, "non-nil gold signal", gold)
	purse := ui.NewMemo(func() int {
		g := gold.Get()
		if g < 0 {
			panic(fmt.Sprintf("game: Shop gold %d", g))
		}
		return g
	})
	purse.Peek()
	all := followed(wares.Get, func(list []Ware) {
		unique("Shop", text, list, wareID)
		for _, w := range list {
			if w.Price < 0 || w.Owned < 0 || w.Item.Sprite == nil {
				panic(fmt.Sprintf("game: ware %q costs %d, owned %d", w.Item.Name, w.Price, w.Owned))
			}
		}
	})
	all.Peek()
	col := ui.Column().Style(style.Gap(k.D(3))).Role(ui.RoleGroup).Label(text)
	// trade buys one for d 1, sells one for -1.
	trade := func(id string, d int, told func(string)) {
		list := slices.Clone(wares.Peek())
		i := place(list, id, wareID)
		if i < 0 || d > 0 && list[i].Price > gold.Peek() || d < 0 && list[i].Owned == 0 {
			return
		}
		cost := list[i].Price
		if d < 0 {
			cost = -(cost / 2)
		}
		list[i].Owned += d
		wares.Set(list)
		gold.Set(gold.Peek() - cost)
		bought, sold := i, -1
		if d < 0 {
			bought, sold = -1, i
		}
		slog.Debug("8bit: shop", "label", text, "bought", bought, "sold", sold, "gold", gold.Peek())
		col.SetChanged()
		if told != nil {
			told(id)
		}
	}
	name := func() float32 {
		w := 0
		for _, it := range all.Get() {
			w = max(w, pixel.Measure(it.Item.Name))
		}
		return k.D(w + 4)
	}
	return col.Children(func() {
		CoinCounter(k.Msg("gold"), purse.Get, CoinCounterOptions{})
		each(all, wareID, func(id string, w *ui.Memo[Ware]) {
			dear := func() bool { return w.Get().Price > purse.Get() }
			faded := pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
				if dear() {
					return pixel.Faint
				}
				return pixel.Ink
			}}
			ui.Row().Style(style.Gap(k.D(5)), style.Align(style.Center)).Children(func() {
				pixel.DynamicOn(func() data.Item { return w.Get().Item }, func(it data.Item) { data.ItemSlot(it, data.ItemSlotOptions{}) })
				ui.Box().Style(style.Width(name)).Children(func() {
					pixel.Text(func() string { return w.Get().Item.Name }, faded)
				})
				ui.Row().Style(style.Width(k.D(40)), style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
					coin := ui.Box()
					sized(k, coin, func() int { return 12 }, func() int { return 12 })
					pixel.Paint(k, coin, func(g pixel.Canvas) { g.Sprite(0, 0, icon.Coin, 0, pixel.Ink, 1) }, func() {})
					pixel.Text(func() string { return strconv.Itoa(w.Get().Price) }, faded)
				})
				ui.Box().Style(style.Width(k.D(24))).Children(func() {
					pixel.Text(func() string { return "×" + strconv.Itoa(w.Get().Owned) }, pixel.TextOptions{Slot: pixel.Faint})
				})
				// Button names are fixed, so a rename remakes both.
				pixel.DynamicOn(func() string { return w.Get().Item.Name }, func(item string) {
					act := func(key string, d int, told func(string), off func() bool) {
						b := input.Button(k.Msg(key), func() { trade(id, d, told) },
							input.ButtonOptions{Size: input.Small, Label: k.Msg(key) + " " + item})
						b.Disabled(off)
						pixel.Park(b, off)
					}
					act("buy", 1, o.OnBuy, dear)
					act("sell", -1, o.OnSell, func() bool { return w.Get().Owned == 0 })
				})
			})
		})
	})
}
