package data_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func drag(tt *uitest.Window, from ui.Point, to ...ui.Point) {
	tt.Press(from, 0)
	for _, p := range to {
		tt.MoveTo(p)
	}
	tt.Release(to[len(to)-1])
}

func bagOf(items ...data.Item) *ui.Signal[[]data.Item] { return ui.NewSignalFunc(items, nil) }

var potion, gem = data.Item{Sprite: icon.Potion, Name: "Potion"}, data.Item{Sprite: icon.Gem, Name: "Gem"}

func TestInventoryChoosesAndSwaps(t *testing.T) {
	items := bagOf(data.Item{Sprite: icon.Potion, Name: "Potion", Count: 3}, data.Item{Sprite: icon.Sword, Name: "Sword", Rarity: display.Epic}, data.Item{}, gem)
	sel, swaps, changes := ui.NewSignal(0), 0, 0
	tt := view(t, 400, 300, false, func() {
		data.Inventory("Bag", items, sel, data.InventoryOptions{Columns: 2, OnSwap: func(int, int) { swaps++ }}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Bag")
	tt.ClickAt(pt(r.X+4, r.Y+4))
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if sel.Peek() != 3 || changes != 2 {
		t.Fatalf("Down, Right chose %d in %d", sel.Peek(), changes)
	}
	// One slot is 22 dots, 44 pixels.
	drag(tt, pt(r.X+10, r.Y+10), pt(r.X+30, r.Y+30), pt(r.X+54, r.Y+10))
	if got := items.Peek(); got[1].Name != "Potion" || got[0].Name != "Sword" || swaps != 1 {
		t.Fatalf("drag swapped to %v, %d swaps", got, swaps)
	}
	tt.ClickAt(pt(r.X+10, r.Y+10))
	if sel.Peek() != 0 || items.Peek()[0].Name != "Sword" || swaps != 1 {
		t.Fatalf("a click swapped or chose %d", sel.Peek())
	}
	n := changes
	uitest.Set(tt, sel, 1)
	if got := slot(t, tt.Image(), int(r.X)+44, int(r.Y)); got != pixel.Accent || changes != n {
		t.Fatalf("a choice set outside painted %v", got)
	}
	keeps(t, tt.Image())
}

func TestInventoryOffNeitherChoosesNorSwaps(t *testing.T) {
	for _, inert := range []bool{false, true} {
		items, sel := bagOf(potion, gem), ui.NewSignal(0)
		tt := view(t, 400, 300, inert, func() {
			data.Inventory("Bag", items, sel, data.InventoryOptions{}).Disabled(!inert)
		})
		r := find(t, tt, "Bag")
		drag(tt, pt(r.X+10, r.Y+10), pt(r.X+54, r.Y+10))
		tt.Key(0, ui.KeyRight)
		if sel.Peek() != 0 || items.Peek()[0].Name != "Potion" {
			t.Fatalf("inert %v: sel %d, items %v", inert, sel.Peek(), items.Peek())
		}
	}
}

func TestItemSlotShowsRarityCountAndCooldown(t *testing.T) {
	tt := view(t, 200, 100, false, func() {
		ui.Row().Children(func() {
			data.ItemSlot(data.Item{Sprite: icon.Potion, Name: "Potion", Count: 12, Rarity: display.Legendary}, data.ItemSlotOptions{})
			data.ItemSlot(data.Item{Sprite: icon.Potion, Name: "Ether"}, data.ItemSlotOptions{Cooldown: 1})
		})
	})
	r, img := find(t, tt, "Potion ×12"), tt.Image()
	if edge := slot(t, img, int(r.X)+2, int(r.Y)+20); edge != display.Legendary.Slot() {
		t.Fatalf("legendary edge is %v", edge)
	}
	cool := find(t, tt, "Ether")
	shade := 0
	for x := int(cool.X) + 4; x < int(cool.X)+40; x += 2 {
		if slot(t, img, x, int(cool.Y)+6) == pixel.Shade {
			shade++
		}
	}
	if shade == 0 {
		t.Fatal("a full cooldown left no veil")
	}
	keeps(t, img)
}

func TestSortableMovesByAltArrowsAndDrag(t *testing.T) {
	items, changes := ui.NewSignalFunc(ids("Aria", "Brom", "Cyra"), nil), 0
	order := func() []string { return labels(items.Peek()) }
	tt := view(t, 300, 200, false, func() {
		data.Sortable("Order", items, data.SortableOptions{}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Order")
	tt.ClickAt(pt(r.X+20, r.Y+4))
	tt.Key(ui.Alt, ui.KeyDown)
	tt.Key(ui.Alt, ui.KeyDown)
	if !slices.Equal(order(), []string{"Brom", "Cyra", "Aria"}) {
		t.Fatalf("Alt+Down twice gave %v", order())
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(ui.Alt, ui.KeyUp)
	if !slices.Equal(order(), []string{"Cyra", "Brom", "Aria"}) {
		t.Fatalf("Up, Alt+Up gave %v", order())
	}
	// Rows are 16 dots, 32 pixels.
	drag(tt, pt(r.X+20, r.Y+72), pt(r.X+20, r.Y+40), pt(r.X+20, r.Y+8))
	if !slices.Equal(order(), []string{"Aria", "Cyra", "Brom"}) || changes != 5 {
		t.Fatalf("drag to the top gave %v, %d changes", order(), changes)
	}
	uitest.Set(tt, items, ids("Zed"))
	if _, _, _, high := tt.Box("Order"); high != 16 || changes != 5 {
		t.Fatalf("items set outside show %d dots high", high)
	}
}

func TestTransferMovesChosenItems(t *testing.T) {
	left, right := ui.NewSignalFunc(ids("Aria", "Brom"), nil), ui.NewSignalFunc(ids("Cyra"), nil)
	changes := 0
	tt := view(t, 400, 300, false, func() {
		data.Transfer("Party", left, right, data.TransferOptions{}).OnChange(func() { changes++ })
	})
	tt.ClickAt(tt.Find("Brom").Center())
	click(t, tt, "RIGHT")
	if !slices.Equal(labels(left.Peek()), []string{"Aria"}) || !slices.Equal(labels(right.Peek()), []string{"Cyra", "Brom"}) {
		t.Fatalf("→ moved to %v %v", left.Peek(), right.Peek())
	}
	tt.ClickAt(tt.Find("Cyra").Center())
	click(t, tt, "LEFT")
	if !slices.Equal(labels(left.Peek()), []string{"Aria", "Cyra"}) || !slices.Equal(labels(right.Peek()), []string{"Brom"}) || changes != 2 {
		t.Fatalf("← moved to %v %v, %d changes", left.Peek(), right.Peek(), changes)
	}
	uitest.Set(tt, right, ids("Zed"))
	if !tt.Shows("Zed") || changes != 2 {
		t.Fatalf("items set outside show as %q", tt.Texts())
	}
}

func matrix(on *ui.Signal[[][]bool], rows, cols *ui.Signal[[]input.Option], changes *int) {
	data.Matrix("Rights", rows, cols, on).OnChange(func() { *changes++ })
}

func TestMatrixTogglesByClickAndKeys(t *testing.T) {
	on := ui.NewSignalFunc([][]bool{{false, false}, {false, true}}, nil)
	rows, cols := ui.NewSignalFunc(ids("Read", "Write"), nil), ui.NewSignalFunc(ids("Ann", "Bob"), nil)
	changes := 0
	tt := view(t, 300, 200, false, func() { matrix(on, rows, cols, &changes) })
	r := find(t, tt, "Rights")
	tt.ClickAt(pt(r.X+4, r.Y+4))
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if v := on.Peek(); !v[0][0] || !v[1][0] || v[1][1] || changes != 3 {
		t.Fatalf("click, Down Space, Right Enter left %v, %d changes", v, changes)
	}
	before := tt.Image()
	uitest.Set(tt, on, [][]bool{{false, false}, {false, false}})
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 3 {
		t.Fatal("values set outside do not show")
	}
	keeps(t, tt.Image())
}

func TestMatrixCursorSurvivesShrinkingData(t *testing.T) {
	on := ui.NewSignalFunc([][]bool{{false, false}, {false, false}}, nil)
	// The headers follow the values, so all shrink at once.
	rows := func() []input.Option { return ids("Read", "Write")[:len(on.Get())] }
	cols := func() []input.Option { return ids("Ann", "Bob")[:len(on.Get()[0])] }
	tt := view(t, 300, 200, false, func() { data.Matrix("Rights", rows, cols, on) })
	r := find(t, tt, "Rights")
	tt.ClickAt(pt(r.X+4, r.Y+4))
	tt.Key(0, ui.KeyEnd)
	on.Set([][]bool{{false}})
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if !on.Peek()[0][0] {
		t.Fatalf("Space after shrinking left %v", on.Peek())
	}
}

func TestInventoryDragEndsWithoutSwapWhenTurnedOff(t *testing.T) {
	for _, inert := range []bool{false, true} {
		items, sel, off, swaps := bagOf(potion, gem), ui.NewSignal(0), ui.NewSignal(false), 0
		var tt *uitest.Window
		tt = view(t, 400, 300, false, func() {
			el := data.Inventory("Bag", items, sel, data.InventoryOptions{OnSwap: func(int, int) { swaps++ }})
			if !inert {
				el.Disabled(off)
			}
		})
		turn := func(v bool) {
			if inert {
				uitest.Set(tt, tt.Inert, v)
				return
			}
			uitest.Set(tt, off, v)
		}
		r := find(t, tt, "Bag")
		tt.Press(pt(r.X+10, r.Y+10), 0)
		tt.MoveTo(pt(r.X+54, r.Y+10))
		turn(true)
		turn(false)
		tt.Release(pt(r.X+54, r.Y+10))
		if items.Peek()[0].Name != "Potion" || swaps != 0 {
			t.Fatalf("inert %v: turning off mid-drag swapped %v", inert, items.Peek())
		}
	}
}

func TestInventoryReleaseWhileTurningOffDoesNotSwap(t *testing.T) {
	for _, inert := range []bool{false, true} {
		items, sel, off := bagOf(potion, gem), ui.NewSignal(0), ui.NewSignal(false)
		tt := view(t, 400, 300, false, func() {
			data.Inventory("Bag", items, sel, data.InventoryOptions{}).Disabled(off)
		})
		r := find(t, tt, "Bag")
		tt.Press(pt(r.X+10, r.Y+10), 0)
		tt.MoveTo(pt(r.X+54, r.Y+10))
		if inert {
			tt.Inert.Set(true)
		} else {
			off.Set(true)
		}
		tt.Release(pt(r.X+54, r.Y+10))
		if items.Peek()[0].Name != "Potion" {
			t.Fatalf("inert %v: a release as it turned off swapped %v", inert, items.Peek())
		}
	}
}

func TestInventoryDragSurvivesShrinkingItems(t *testing.T) {
	items, sel, swaps := bagOf(potion, gem, data.Item{Sprite: icon.Key, Name: "Key"}), ui.NewSignal(0), 0
	tt := view(t, 400, 300, false, func() {
		data.Inventory("Bag", items, sel, data.InventoryOptions{OnSwap: func(int, int) { swaps++ }})
	})
	r := find(t, tt, "Bag")
	tt.Press(pt(r.X+98, r.Y+10), 0)
	tt.MoveTo(pt(r.X+10, r.Y+10))
	uitest.Set(tt, items, []data.Item{potion})
	tt.Release(pt(r.X+10, r.Y+10))
	if items.Peek()[0].Name != "Potion" || swaps != 0 {
		t.Fatalf("a drag from a lost slot swapped %v", items.Peek())
	}
}
