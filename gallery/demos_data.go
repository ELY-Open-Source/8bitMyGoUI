package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

var dataEntries = []Entry{
	{151, "List", "列表", "data", "Thousands of rows, built as they scroll in. ▶ marks the chosen one.", demoList},
	{152, "Table", "表格", "data", "Click a header to sort ▲, again for ▼. Odd rows are dithered.", demoTable},
	{153, "Tree", "树", "data", "▸ opens, ▾ closes. Right opens, Left climbs back out.", demoTree},
	{154, "Outline", "大纲", "data", "A tree of 2,000 floors that only builds what shows.", demoOutline},
	{155, "GridView", "网格视图", "data", "Whole-dot cells in as many columns as fit; arrows go both ways.", demoGridView},
	{156, "DescriptionList", "描述列表", "data", "Terms on the left, what they mean on the right.", demoDescriptionList},
	{157, "Leaderboard", "排行榜", "data", "Medals for the top three; your row lights up.", demoLeaderboard},
	{158, "Inventory", "物品栏", "data", "Arrows pick a slot. Drag one item onto another to swap them.", demoInventory},
	{159, "ItemSlot", "物品格", "data", "An item with its stack, rarity edge and cooldown veil.", demoItemSlot},
	{160, "Accordion", "手风琴", "data", "Open one answer and the others fold away.", demoAccordion},
	{161, "Collapsible", "折叠区", "data", "One header that shows and hides what is under it.", demoCollapsible},
	{162, "Carousel", "轮播", "data", "◀ ▶ turn the pages; it turns by itself unless you point at it.", demoCarousel},
	{163, "Timeline", "时间线", "data", "Dated events down a line of markers.", demoTimeline},
}

var horde = strings.Fields("Slime Bat Goblin Ghost Golem Imp Kobold Lich Mimic Ogre Orc Pixie Rat Skeleton Snake Spider Troll Wisp Wolf Wyrm Zombie Harpy Hydra Kraken Basilisk Djinn Gargoyle Manticore Wyvern Yeti")

func demoList(log func(string)) {
	ids := seq(len(horde))
	chosen := ui.NewSignal(0)
	name := func(i int) string { return horde[i] }
	data.List("Monsters", ids, itself, chosen, data.ListOptions[int]{OnSubmit: func(i int) { log("opened " + horde[i]) }}, name, func(i int) {
		pixel.Text(horde[i], pixel.TextOptions{})
	}).Style(s.Width(pixel.K().D(140))).OnChange(func() { log("chose " + horde[chosen.Peek()]) })
}

// seq is 0 to n-1, a fixed list's IDs.
func seq(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// itself keys an item that is its own ID.
func itself(i int) int {
	return i
}

var roster = []struct {
	name, class string
	lv          int
}{{"Aria", "Knight", 7}, {"Brom", "Monk", 5}, {"Cyra", "Mage", 9}, {"Dax", "Thief", 4}, {"Eko", "Bard", 6},
	{"Fay", "Cleric", 8}, {"Gus", "Ranger", 3}, {"Hal", "Knight", 10}, {"Ivy", "Mage", 2}, {"Jun", "Monk", 11}}

func demoTable(log func(string)) {
	cols := []data.Column{{ID: "name", Title: "Name", Width: 50}, {ID: "class", Title: "Class", Width: 56}, {ID: "lv", Title: "LV", Width: 30}}
	by, row := ui.NewSignal(data.Sort{Column: "name"}), ui.NewSignal(0)
	order := ui.NewMemoFunc(func() []int {
		out, on := seq(len(roster)), by.Get()
		slices.SortStableFunc(out, func(a, b int) int {
			x, y := roster[a], roster[b]
			d := map[string]int{"name": cmp.Compare(x.name, y.name), "class": cmp.Compare(x.class, y.class), "lv": cmp.Compare(x.lv, y.lv)}[on.Column]
			if on.Desc {
				return -d
			}
			return d
		})
		return out
	}, nil)
	o := data.TableOptions[int]{
		OnSubmit: func(i int) { log("opened " + roster[i].name) },
		OnSort: func(on data.Sort) {
			i := slices.IndexFunc(cols, func(c data.Column) bool { return c.ID == on.Column })
			log(fmt.Sprintf("sorted by %s, desc %v", cols[i].Title, on.Desc))
		},
	}
	data.Table("Roster", cols, order, itself, by, row, o, func(i int, col string) string {
		h := roster[i]
		return map[string]string{"name": h.name, "class": h.class, "lv": fmt.Sprint(h.lv)}[col]
	}).OnChange(func() { log("chose row " + fmt.Sprint(slices.Index(order.Peek(), row.Peek()))) })
}

func demoTree(log func(string)) {
	roots := []data.TreeNode{
		{ID: "0", Label: "Bag", Children: []data.TreeNode{{ID: "0/0", Label: "Potions", Children: []data.TreeNode{{ID: "0/0/0", Label: "Potion ×5"}, {ID: "0/0/1", Label: "Ether ×2"}}}, {ID: "0/1", Label: "Tent"}}},
		{ID: "1", Label: "Key items", Children: []data.TreeNode{{ID: "1/0", Label: "Old key"}, {ID: "1/1", Label: "Map scroll"}}},
		{ID: "2", Label: "Gold: 120"},
	}
	chosen := ui.NewSignal("0")
	o := data.TreeOptions{OnToggle: func(string, bool) { log("opened or closed " + chosen.Peek()) }}
	data.Tree("Items", roots, chosen, o).OnChange(func() { log("chose " + chosen.Peek()) })
}

func demoOutline(log func(string)) {
	floor := ui.NewSignal("R1")
	roots := make([]string, 8)
	for i := range roots {
		roots[i] = fmt.Sprintf("R%d", i+1)
	}
	children := func(k string) []string {
		n := map[int]int{0: 12, 1: 20}[strings.Count(k, "/")]
		var out []string
		for i := range n {
			out = append(out, fmt.Sprintf("%s/%d", k, i+1))
		}
		return out
	}
	label := func(k string) string {
		parts := strings.Split(k, "/")
		name := []string{"Region " + parts[0][1:], "Dungeon ", "Floor B"}[len(parts)-1]
		if len(parts) > 1 {
			name += parts[len(parts)-1]
		}
		return name
	}
	o := data.OutlineOptions[string]{OnSubmit: func(k string) { log("entered " + label(k)) }}
	data.Outline("World", roots, children, label, floor, o).
		Style(s.Width(pixel.K().D(160))).OnChange(func() { log("chose " + label(floor.Peek())) })
}

var tiles = []*pixel.Sprite{icon.Coin, icon.Gem, icon.Potion, icon.Sword, icon.Shield, icon.Chest, icon.Crown, icon.Scroll, icon.Flame, icon.Leaf}

func demoGridView(log func(string)) {
	k := pixel.K()
	tile := ui.NewSignal(0)
	o := data.GridViewOptions[int]{CellWidth: 24, CellHeight: 24, Height: 100, OnSubmit: func(i int) { log(fmt.Sprintf("took loot %d", i)) }}
	data.GridView("Loot", seq(200), itself, tile, o, func(i int) {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			display.Icon(tiles[i%len(tiles)], display.IconOptions{Label: fmt.Sprintf("loot %d", i)})
		})
	}).Style(s.Width(k.D(200))).OnChange(func() { log(fmt.Sprintf("chose loot %d", tile.Peek())) })
}

func demoDescriptionList(log func(string)) {
	ui.Box().Style(s.Width(pixel.K().D(220))).Children(func() {
		data.DescriptionList([][2]string{{"Class", "Knight"}, {"Weapon", "Rusty sword"},
			{"Home", "Castle Town, two screens west of the cave"}, {"Motto", "It is dangerous to go alone."}},
			func(p [2]string) string { return p[0] }, data.DescriptionListOptions{TermWidth: 50})
	})
}

func demoLeaderboard(log func(string)) {
	scores := []data.Score{{ID: "zak", Name: "ZAK", Score: 98400}, {ID: "mom", Name: "MOM", Score: 87150}, {ID: "aaa", Name: "AAA", Score: 80000},
		{ID: "bob", Name: "BOB", Score: 64200}, {ID: "you", Name: "YOU", Score: 51300}, {ID: "ken", Name: "KEN", Score: 32000}}
	ui.Box().Style(s.Width(pixel.K().D(160))).Children(func() {
		data.Leaderboard(scores, data.LeaderboardOptions{Player: 4})
	})
}

func demoInventory(log func(string)) {
	bag := ui.NewSignalFunc([]data.Item{{Sprite: icon.Potion, Name: "Potion", Count: 5}, {Sprite: icon.Drop, Name: "Ether", Count: 2, Rarity: display.Uncommon},
		{Sprite: icon.Sword, Name: "Sword", Rarity: display.Rare}, {Sprite: icon.Shield, Name: "Shield", Rarity: display.Epic},
		{Sprite: icon.Crown, Name: "Crown", Rarity: display.Legendary}, {Sprite: icon.Gem, Name: "Gem", Count: 12, Rarity: display.Rare},
		{}, {Sprite: icon.Key, Name: "Key"}, {}, {}, {Sprite: icon.Scroll, Name: "Map scroll"}, {}}, nil)
	slot, seen := ui.NewSignal(0), 0
	o := data.InventoryOptions{OnSwap: func(int, int) { log("swapped slots") }}
	data.Inventory("Bag", bag, slot, o).OnChange(func() {
		// A swap alone leaves the chosen slot.
		if i := slot.Peek(); i != seen {
			seen = i
			log(fmt.Sprintf("slot %d: %s", i, bag.Peek()[i].Name))
		}
	})
}

func demoItemSlot(log func(string)) {
	ui.Row().Style(s.Gap(pixel.K().D(6))).Children(func() {
		data.ItemSlot(data.Item{Sprite: icon.Potion, Name: "Potion", Count: 3}, data.ItemSlotOptions{})
		data.ItemSlot(data.Item{Sprite: icon.Crown, Name: "Crown", Rarity: display.Legendary}, data.ItemSlotOptions{Selected: true})
		data.ItemSlot(data.Item{Sprite: icon.Bolt, Name: "Bolt scroll", Rarity: display.Rare}, data.ItemSlotOptions{Cooldown: 0.5})
		data.ItemSlot(data.Item{Name: "Empty"}, data.ItemSlotOptions{})
	})
}

func demoAccordion(log func(string)) {
	qs := []input.Option{{ID: "save", Label: "How do I save?"}, {ID: "key", Label: "Where is the key?"}, {ID: "dog", Label: "Can I pet the dog?"}}
	as := map[string]string{"save": "Visit any inn, or press START.", "key": "Under the third torch.", "dog": "Yes. Always yes."}
	open := ui.NewSignalFunc([]string{"save"}, nil)
	ui.Box().Style(s.Width(pixel.K().D(180))).Children(func() {
		data.Accordion("Help", qs, open, data.AccordionOptions{}, func(id string) {
			text.Paragraph(as[id], text.ParagraphOptions{})
		}).OnChange(func() {
			faq := make([]bool, len(qs))
			for i, q := range qs {
				faq[i] = slices.Contains(open.Peek(), q.ID)
			}
			log(fmt.Sprintf("open %v", faq))
		})
	})
}

func demoCollapsible(log func(string)) {
	secret := ui.NewSignal(false)
	data.Collapsible("Secret moves", secret, func() {
		pixel.Text("↑ ↑ ↓ ↓ ← → ← → B A", pixel.TextOptions{})
	}).OnChange(func() { log(fmt.Sprintf("open %v", secret.Peek())) })
}

func demoCarousel(log func(string)) {
	k := pixel.K()
	tips := []struct {
		art  *pixel.Sprite
		line string
	}{{icon.Heart, "Hearts heal you."}, {icon.Key, "Keys open doors."}, {icon.Coin, "Coins buy things."}}
	page := ui.NewSignal(0)
	data.Carousel("Tips", seq(len(tips)), itself, page, data.CarouselOptions{Every: 4}, func(i int) {
		ui.Column().Style(s.Width(k.D(120)), s.Align(s.Center), s.Gap(k.D(4))).Children(func() {
			display.Icon(tips[i].art, display.IconOptions{Scale: 2})
			pixel.Text(tips[i].line, pixel.TextOptions{})
		})
	}).OnChange(func() { log(fmt.Sprintf("page %d", page.Peek()+1)) })
}

func demoTimeline(log func(string)) {
	ui.Box().Style(s.Width(pixel.K().D(200))).Children(func() {
		data.Timeline([]data.Event{{ID: "pipe", Date: "1985", Text: "A plumber jumps into a pipe."}, {ID: "sword", Date: "1986", Text: "A boy in green finds a sword."},
			{ID: "fantasy", Date: "1987", Text: "A last fantasy begins."}, {ID: "hedgehog", Date: "1991", Text: "A blue hedgehog runs very fast."}}, data.TimelineOptions{})
	})
}
