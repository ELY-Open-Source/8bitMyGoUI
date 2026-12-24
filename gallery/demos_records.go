package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

var recordEntries = []Entry{
	{164, "StatCompare", "属性对比", "data", "What a new sword does to you: ▲ in green, ▼ in red.", demoStatCompare},
	{165, "Bestiary", "怪物图录", "data", "Monsters you met, and ??? shadows of those you have not.", demoBestiary},
	{166, "PropertyGrid", "属性表", "data", "Edit text, numbers and switches row by row.", demoPropertyGrid},
	{167, "Pager", "分页器", "data", "Pick a page size; ◀ ▶ step through 312 items.", demoPager},
	{168, "Feed", "动态流", "data", "What happened, newest first, with icons and times.", demoFeed},
	{169, "Matrix", "矩阵", "data", "Who knows which spell. Arrows move; Space flips.", demoMatrix},
	{170, "Sortable", "可排序列表", "data", "Drag a quest by its grip, or move it with Alt and the arrows.", demoSortable},
	{171, "Transfer", "双栏选择", "data", "Pick a hero, then → or ← to swap benches.", demoTransfer},
	{172, "InfiniteList", "无限列表", "data", "Scroll to the end; it loads twenty more.", demoInfiniteList},
	{173, "FilterBar", "筛选栏", "data", "Chips turn filters on; CLEAR turns them all off.", demoFilterBar},
	{174, "SearchResults", "搜索结果", "data", "Type a spell name; matches light up.", demoSearchResults},
	{175, "CardGrid", "卡片网格", "data", "As many columns of cards as the width holds.", demoCardGrid},
}

func demoStatCompare(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		pixel.Text("Iron sword → Flame sword", pixel.TextOptions{Slot: pixel.Faint})
		data.StatCompare([]data.Change{{ID: "atk", Label: "ATK", Old: 12, New: 18}, {ID: "def", Label: "DEF", Old: 9, New: 7}, {ID: "spd", Label: "SPD", Old: 5, New: 5}, {ID: "mag", Label: "MAG", Old: 3, New: 6}}, data.StatCompareOptions{})
	})
}

func demoBestiary(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		ui.Box().Style(s.Width(k.D(130))).Children(func() {
			data.Bestiary(pixel.Fixed(data.Monster{Sprite: slime, Name: "Slime", Seen: true, Stats: [][2]string{{"HP", "8"}, {"ATK", "2"}},
				Notes: "Wobbles happily. Mostly harmless."}), data.BestiaryOptions{})
		})
		ui.Box().Style(s.Width(k.D(130))).Children(func() {
			data.Bestiary(pixel.Fixed(data.Monster{Sprite: icon.Bug, Name: "Cave beetle", Stats: [][2]string{{"HP", "30"}, {"ATK", "9"}},
				Notes: "Clicks in the dark."}), data.BestiaryOptions{Scale: 3})
		})
	})
}

func demoPropertyGrid(log func(string)) {
	name, level, hard := ui.NewSignal("Aria"), ui.NewSignal(7.0), ui.NewSignal(false)
	props := []data.Property{{ID: "name", Name: "Name", Text: name}, {ID: "level", Name: "Level", Number: level, Min: 1, Max: 99},
		{ID: "hard", Name: "Hard mode", Switch: hard}}
	data.PropertyGrid("Hero", props, data.PropertyGridOptions{NameWidth: 56}).OnChange(func() {
		log(fmt.Sprintf("%s, level %g, hard %v", name.Peek(), level.Peek(), hard.Peek()))
	})
}

func demoPager(log func(string)) {
	page, size := ui.NewSignal(0), ui.NewSignal(20)
	data.Pager("Items", pixel.Fixed(312), page, size, data.PagerOptions{}).OnChange(func() {
		log(fmt.Sprintf("page %d, %d per page", page.Peek()+1, size.Peek()))
	})
}

func demoFeed(log func(string)) {
	ui.Box().Style(s.Width(pixel.K().D(200))).Children(func() {
		data.Feed([]data.Activity{{ID: "star", Icon: icon.Star, Text: "Aria found a star shard.", Time: "1 min ago"}, {ID: "coin", Icon: icon.Coin, Text: "Brom sold three slime jellies.", Time: "4 min ago"},
			{ID: "trophy", Icon: icon.Trophy, Text: "You cleared World 1-2.", Time: "9 min ago"}, {ID: "heart", Icon: icon.Heart, Text: "Cyra healed the party.", Time: "12 min ago"}}, data.FeedOptions{})
	})
}

func demoMatrix(log func(string)) {
	heroes := []input.Option{{ID: "aria", Label: "Aria"}, {ID: "brom", Label: "Brom"}, {ID: "cyra", Label: "Cyra"}}
	spells := []input.Option{{ID: "fire", Label: "FIRE"}, {ID: "ice", Label: "ICE"}, {ID: "bolt", Label: "BOLT"}}
	rights := ui.NewSignalFunc([][]bool{{true, false, false}, {false, true, false}, {true, true, true}}, nil)
	data.Matrix("Spells known", heroes, spells, rights).OnChange(func() { log(fmt.Sprintf("%v", rights.Peek())) })
}

func demoSortable(log func(string)) {
	quests := ui.NewSignalFunc([]input.Option{{ID: "key", Label: "Find the key"}, {ID: "cat", Label: "Save the cat"},
		{ID: "boss", Label: "Beat the boss"}, {ID: "potion", Label: "Buy a potion"}}, nil)
	data.Sortable("Quest order", quests, data.SortableOptions{}).OnChange(func() { log(strings.Join(labels(quests.Peek()), " · ")) })
}

// labels are the options' texts in order.
func labels(options []input.Option) []string {
	out := make([]string, len(options))
	for i, o := range options {
		out[i] = o.Label
	}
	return out
}

func demoTransfer(log func(string)) {
	bench := ui.NewSignalFunc([]input.Option{{ID: "dax", Label: "Dax"}, {ID: "eko", Label: "Eko"}, {ID: "fay", Label: "Fay"}}, nil)
	party := ui.NewSignalFunc([]input.Option{{ID: "aria", Label: "Aria"}, {ID: "brom", Label: "Brom"}}, nil)
	data.Transfer("Party", bench, party, data.TransferOptions{Height: 70}).OnChange(func() {
		log("party: " + strings.Join(labels(party.Peek()), ", "))
	})
}

func demoInfiniteList(log func(string)) {
	k, c := pixel.K(), ui.Current()
	logs, loading := ui.NewSignal(20), ui.NewSignal(time.Time{})
	// A pretend server answers after one second.
	now := pixel.At(func(now time.Time) time.Time {
		if t := loading.Get(); !t.IsZero() {
			return t.Add(time.Second)
		}
		return now
	})
	due := func() bool { t := loading.Get(); return !t.IsZero() && now.Get().Sub(t) >= time.Second }
	ui.Watch(due, func(done, _ bool) {
		if done {
			logs.Set(logs.Peek() + 20)
			loading.Set(time.Time{})
			log(fmt.Sprintf("loaded %d rows", logs.Peek()))
		}
	})
	rows := ui.NewMemoFunc(func() []int { return seq(logs.Get()) }, nil)
	more := func() {
		loading.Set(c.Now())
		log("asked for more")
	}
	o := data.InfiniteListOptions{Height: 100, Done: func() bool { return logs.Get() >= 100 }}
	data.InfiniteList("Battle log", rows, itself, more, o, func(i int) {
		pixel.Text(fmt.Sprintf("Turn %d: the slime wobbles.", i+1), pixel.TextOptions{})
	}).Style(s.Width(k.D(180)))
}

func demoFilterBar(log func(string)) {
	elements := []input.Option{{ID: "fire", Label: "FIRE"}, {ID: "ice", Label: "ICE"}, {ID: "bolt", Label: "BOLT"}, {ID: "holy", Label: "HOLY"}}
	on := ui.NewSignalFunc([]string{"ice"}, nil)
	data.FilterBar("Elements", elements, on).OnChange(func() {
		filters := make([]bool, len(elements))
		for i, e := range elements {
			filters[i] = slices.Contains(on.Peek(), e.ID)
		}
		log(fmt.Sprintf("%v", filters))
	})
}

var spellBook = []data.Hit{{ID: "fire", Title: "Fire", Text: "A small burst of fire."}, {ID: "fira", Title: "Fira", Text: "A bigger fire. Warm."},
	{ID: "blizzard", Title: "Blizzard", Text: "Ice falls from nowhere."}, {ID: "thunder", Title: "Thunder", Text: "Bolts strike one foe."},
	{ID: "cure", Title: "Cure", Text: "Heals a little."}, {ID: "firaga", Title: "Firaga", Text: "All the fire at once."}}

func demoSearchResults(log func(string)) {
	k := pixel.K()
	query, hit := ui.NewSignal(""), ui.NewSignal(spellBook[0].ID)
	hits := ui.NewMemoFunc(func() []data.Hit {
		var out []data.Hit
		for _, h := range spellBook {
			if strings.Contains(strings.ToLower(h.Title+" "+h.Text), strings.ToLower(query.Get())) {
				out = append(out, h)
			}
		}
		return out
	}, nil)
	at := func(id string) int { return slices.IndexFunc(hits.Peek(), func(h data.Hit) bool { return h.ID == id }) }
	// A chosen spell filtered away hands on to the first.
	ui.WatchFunc(hits.Get, func(now, _ []data.Hit) {
		if len(now) > 0 && at(hit.Peek()) < 0 {
			hit.Set(now[0].ID)
		}
	}, nil)
	ui.Column().Style(s.Gap(k.D(4)), s.Width(k.D(180))).Children(func() {
		field, _ := input.SearchField("Search spells", query, input.SearchFieldOptions{Placeholder: "fire"})
		field.OnChange(func() { log("query " + query.Peek()) })
		o := data.SearchResultsOptions{Height: 90, OnSubmit: func(h data.Hit) { log("cast " + h.Title) }}
		data.SearchResults("Spells", query, hits, hit, o).OnChange(func() { log("chose " + hits.Peek()[at(hit.Peek())].Title) })
	})
}

func demoCardGrid(log func(string)) {
	cards := []struct {
		art        *pixel.Sprite
		name, line string
	}{{icon.Sword, "Sword", "Pointy end first."}, {icon.Shield, "Shield", "Blocks most things."}, {icon.Potion, "Potion", "Tastes like cherry."},
		{icon.Crown, "Crown", "Heavy is the head."}, {icon.Map, "Map", "X marks the spot."}, {icon.Key, "Key", "Opens one door."}}
	data.CardGrid(seq(len(cards)), itself, data.CardGridOptions{MinWidth: 90}, func(i int) {
		layout.Card(layout.CardOptions{Title: pixel.Fixed(cards[i].name), Icon: cards[i].art}, func() {
			text.Paragraph(cards[i].line, text.ParagraphOptions{})
		})
	})
}
