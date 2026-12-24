package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Recipe makes Result from item names in a 3×3 grid.
type Recipe struct {
	Grid   [9]string
	Result data.Item
}

type CraftingOptions struct {
	// OnPick hears Enter, Space or a click on a cell.
	OnPick func(cell int)
	// OnCraft hears CRAFT with the recipe's result.
	OnCraft func(made data.Item)
}

// Crafting is a 3×3 grid showing a known recipe's result.
func Crafting[V ui.ListValue[data.Item], R ui.ListValue[Recipe]](text string, grid V, recipes R, selected *ui.Signal[int], o CraftingOptions) ui.Element {
	k := pixel.K()
	need("Crafting", text, "non-nil selected signal", selected)
	check := func(n, cell int) {
		if n != 9 || cell < 0 || cell > 8 {
			panic(fmt.Sprintf("game: Crafting has %d cells, cell %d; it takes 9", n, cell))
		}
	}
	all := followed(reader[data.Item]("Crafting", text, grid), func(list []data.Item) { check(len(list), 0) })
	at := ui.NewMemo(func() int {
		check(len(all.Get()), selected.Get())
		return selected.Get()
	})
	at.Peek()
	known := reader[Recipe]("Crafting", text, recipes)
	made := ui.NewMemo(func() data.Item {
		for _, r := range known() {
			if r.makes(all.Get()) {
				return r.Result
			}
		}
		return data.Item{}
	})
	none := func() bool { return made.Get().Sprite == nil }
	row := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center))
	return row.Children(func() {
		el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 3, N: 9, W: data.SlotSize, H: data.SlotSize} }, selected, func(i int) {
			if o.OnPick != nil {
				o.OnPick(i)
			}
		})
		el.OnChange(func() {
			slog.Debug("8bit: crafting", "label", text, "cell", selected.Peek(), "crafted", false, "item", made.Peek().Name)
			row.SetChanged()
		})
		el.Description(func() string { return all.Get()[at.Get()].String() })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			for i, it := range all.Peek() {
				data.DrawSlot(g, i%3*data.SlotSize, i/3*data.SlotSize, it, data.ItemSlotOptions{Selected: i == selected.Peek()})
			}
			g.Finish(g.State(el))
		}, func() {
			all.Get()
			at.Get()
		})
		pixel.Text("→", pixel.TextOptions{Slot: pixel.Faint})
		pixel.DynamicOn(made.Get, func(it data.Item) { data.ItemSlot(it, data.ItemSlotOptions{}) })
		b := input.Button(k.Msg("craft"), func() {
			slog.Debug("8bit: crafting", "label", text, "cell", selected.Peek(), "crafted", true, "item", made.Peek().Name)
			if o.OnCraft != nil {
				o.OnCraft(made.Peek())
			}
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
		b.Disabled(none)
		pixel.Park(b, none)
	})
}

// makes is whether the grid lays out the recipe's names.
func (r Recipe) makes(grid []data.Item) bool {
	for i, name := range r.Grid {
		if grid[i].Name != name {
			return false
		}
	}
	return true
}
