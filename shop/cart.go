package shop

import (
	"fmt"
	"log/slog"
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// CartLine is a ware in the cart and how many.
type CartLine struct {
	// ID keys the row and lasts with the line.
	ID string
	// Name is unique in the cart.
	Name  string
	Price int
	Qty   int
}

type CartOptions struct {
	Currency Currency
	// Width is in dots; zero means 260.
	Width int
	// OnRemove hears the ID of the line to remove.
	OnRemove func(id string)
}

// Cart lists lines with quantities and their total.
func Cart(text string, lines *ui.Signal[[]CartLine], o CartOptions) ui.Element {
	need("Cart", text, lines != nil, "lines")
	k := pixel.K()
	coin(k, o.Currency)
	width := pixel.Or("Cart Width", o.Width, 260)
	total := ui.NewMemo(func() int { return sum(text, lines.Get()) })
	// Rows follow ID and name; bindings read the rest.
	type head struct{ id, name string }
	heads := func() []head {
		total.Get()
		var out []head
		for _, l := range lines.Get() {
			out = append(out, head{l.ID, l.Name})
		}
		return out
	}
	root := ui.Column().Role(ui.RoleList).Label(text)
	root.Style(style.Width(k.D(width)), style.Gap(k.D(3)))
	at := func(id string) int {
		return slices.IndexFunc(lines.Peek(), func(l CartLine) bool { return l.ID == id })
	}
	return root.Children(func() {
		pixel.For(heads, func(h head) string { return h.id }, func(h head) {
			line := ui.NewMemo(func() (l CartLine) {
				// A bad line panics as Cart, before Quantity sees it.
				total.Get()
				all := lines.Get()
				if i := slices.IndexFunc(all, func(l CartLine) bool { return l.ID == h.id }); i >= 0 {
					l = all[i]
				}
				return l
			})
			qty := ui.NewSignal(line.Peek().Qty)
			ui.Watch(line.Get, func(l, _ CartLine) {
				// A removed line reads as zero until its row goes.
				if l.Qty > 0 {
					qty.Set(l.Qty)
				}
			})
			// A raise may not carry the total past an int.
			most := func() int {
				l, n := line.Get(), 99
				if l.Price > 0 {
					n = min(99, (math.MaxInt-(total.Get()-l.Price*l.Qty))/l.Price)
				}
				// qty may lag a lowered line by one effect.
				return max(n, qty.Get())
			}
			row := ui.Row().Role(ui.RoleListItem)
			row.Style(style.Width(style.Fill), style.Gap(k.D(4)), style.Align(style.Center))
			row.Children(func() {
				pixel.Text(h.name, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(style.Grow(1))
				q := Quantity(h.name, qty, QuantityOptions{Min: 1, Max: most})
				q.OnChange(func() {
					if i := at(h.id); i >= 0 {
						next := slices.Clone(lines.Peek())
						next[i].Qty = qty.Peek()
						lines.Set(next)
						root.SetChanged()
					}
				})
				money(k, o.Currency, func() int { l := line.Get(); return l.Price * l.Qty }, pixel.Ink)
				input.IconButton(pixel.Fixed(icon.Close), k.Msg("remove")+" "+h.name, func() {
					i := at(h.id)
					if i < 0 {
						return
					}
					slog.Debug("8bit: cart remove", "label", text, "line", i)
					if o.OnRemove != nil {
						o.OnRemove(h.id)
					}
				}, input.IconButtonOptions{Size: input.Small})
			})
		})
		pixel.Show(func() bool { return len(lines.Get()) == 0 }, func() {
			pixel.Text(k.Msg("empty"), pixel.TextOptions{Slot: pixel.Faint})
		})
		foot := ui.Row()
		foot.Style(style.Width(style.Fill), style.Gap(k.D(4)))
		foot.Children(func() {
			pixel.Text(k.Msg("total"), pixel.TextOptions{}).Style(style.Grow(1))
			money(k, o.Currency, total.Get, pixel.Accent)
		})
	})
}

// sum checks the lines and adds them up.
func sum(text string, lines []CartLine) int {
	ids, names, total := map[string]bool{}, map[string]bool{}, 0
	for _, l := range lines {
		amount("Cart price", l.Price)
		// Checked against what is left, so totals cannot overflow.
		if l.Name == "" || names[l.Name] || l.Qty < 1 || l.Qty > 99 || l.Qty > 0 && l.Price > (math.MaxInt-total)/l.Qty {
			panic(fmt.Sprintf("shop: Cart line %q, twice %v, %d at %d", l.Name, names[l.Name], l.Qty, l.Price))
		}
		if ids[l.ID] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("shop: Cart %q", text), l.ID))
		}
		ids[l.ID], names[l.Name], total = true, true, total+l.Price*l.Qty
	}
	return total
}
