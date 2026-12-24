package data_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestCollapsibleShowsContentWhileOpen(t *testing.T) {
	open, changes := ui.NewSignal(false), 0
	tt := view(t, 300, 200, false, func() {
		data.Collapsible("Secrets", open, func() { pixel.Text("Konami", pixel.TextOptions{}) }).OnChange(func() { changes++ })
	})
	if shows(tt, "Konami") {
		t.Fatal("closed content shows")
	}
	click(t, tt, "Secrets")
	if !open.Peek() || !shows(tt, "Konami") {
		t.Fatal("a click did not open it")
	}
	tt.Key(0, ui.KeyEnter)
	if open.Peek() || shows(tt, "Konami") || changes != 2 {
		t.Fatalf("Enter left open %v, %d changes", open.Peek(), changes)
	}
	uitest.Set(tt, open, true)
	if !shows(tt, "Konami") || changes != 2 {
		t.Fatal("opening from outside does not show")
	}
	keeps(t, tt.Image())
}

func TestAccordionKeepsOneOpenUnlessMany(t *testing.T) {
	for _, many := range []bool{false, true} {
		open, changes := ui.NewSignalFunc([]string{"Move"}, nil), 0
		tt := view(t, 300, 300, false, func() {
			data.Accordion("Help", ids("Move", "Jump", "Save"), open, data.AccordionOptions{Many: many}, func(id string) {
				pixel.Text(map[string]string{"Move": "Arrows", "Jump": "Space", "Save": "Start"}[id], pixel.TextOptions{})
			}).OnChange(func() { changes++ })
		})
		click(t, tt, "Save")
		want := []string{"Save"}
		if many {
			want = []string{"Move", "Save"}
		}
		if !slices.Equal(open.Peek(), want) || shows(tt, "Arrows") != many || !shows(tt, "Start") || changes != 1 {
			t.Fatalf("many %v: open %v, %d changes", many, open.Peek(), changes)
		}
		uitest.Set(tt, open, []string{"Jump"})
		if !shows(tt, "Space") || shows(tt, "Start") || changes != 1 {
			t.Fatalf("many %v: set outside shows %q", many, tt.Texts())
		}
	}
}

func TestCollapsibleOffStaysPut(t *testing.T) {
	for _, inert := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := view(t, 300, 200, inert, func() { data.Collapsible("Secrets", open, func() {}).Disabled(!inert) })
		click(t, tt, "Secrets")
		if open.Peek() {
			t.Fatalf("inert %v: a click opened it", inert)
		}
	}
}

func deck(page *ui.Signal[string], every int, changes *int) ui.Element {
	return data.Carousel("Tips", []string{"A", "B", "C"}, self, page, data.CarouselOptions{Every: every}, func(v string) {
		pixel.Text("Tip "+v, pixel.TextOptions{})
	}).OnChange(func() { *changes++ })
}

func TestCarouselTurnsAndWraps(t *testing.T) {
	page, changes := ui.NewSignal("A"), 0
	tt := view(t, 300, 200, false, func() { deck(page, 0, &changes) })
	click(t, tt, "PREVIOUS")
	if page.Peek() != "C" || !shows(tt, "Tip C") {
		t.Fatalf("◀ from the first page went to %q", page.Peek())
	}
	click(t, tt, "NEXT")
	click(t, tt, "NEXT")
	if page.Peek() != "B" || !shows(tt, "Tip B") || changes != 3 {
		t.Fatalf("▶ ▶ went to %q, %d changes", page.Peek(), changes)
	}
	uitest.Set(tt, page, "A")
	if !shows(tt, "Tip A") || changes != 3 {
		t.Fatal("a page set outside does not show")
	}
	keeps(t, tt.Image())
}

func TestCarouselTurnsByItselfUnlessReduced(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		page, changes := ui.NewSignal("A"), 0
		tt := uitest.Open(t, 300, 200, uitest.Options{Reduce: reduce}, func() { deck(page, 3, &changes) })
		tt.Advance(2 * time.Second)
		if page.Peek() != "A" {
			t.Fatalf("reduce %v: turned after 2 s", reduce)
		}
		tt.Advance(time.Second)
		if want := map[bool]string{false: "B", true: "A"}[reduce]; page.Peek() != want || !shows(tt, "Tip "+want) {
			t.Fatalf("reduce %v: page %q after 3 s", reduce, page.Peek())
		}
	}
}

func TestCarouselWaitsUnderThePointer(t *testing.T) {
	page, changes := ui.NewSignal("A"), 0
	tt := view(t, 300, 200, false, func() { deck(page, 1, &changes) })
	r := find(t, tt, "Tip A")
	tt.MoveTo(pt(r.X+2, r.Y+2))
	tt.Advance(5 * time.Second)
	if page.Peek() != "A" {
		t.Fatalf("turned to %q under the pointer", page.Peek())
	}
}

func TestCarouselWaitsWhileDisabled(t *testing.T) {
	page, off, changes := ui.NewSignal("A"), ui.NewSignal(false), 0
	tt := view(t, 300, 200, false, func() { deck(page, 1, &changes).Disabled(off) })
	uitest.Set(tt, off, true)
	tt.Advance(3 * time.Second)
	if page.Peek() != "A" {
		t.Fatalf("turned to %q while disabled", page.Peek())
	}
	uitest.Set(tt, off, false)
	tt.Advance(1500 * time.Millisecond)
	if page.Peek() != "B" || changes != 1 {
		t.Fatalf("enabled again: page %q, %d changes", page.Peek(), changes)
	}
}

func TestTreeReportsWhatOpensAndCloses(t *testing.T) {
	var got []string
	tt := view(t, 400, 300, false, func() {
		data.Tree("Items", bag, ui.NewSignal("bag"), data.TreeOptions{OnToggle: func(id string, open bool) { got = append(got, fmt.Sprint(id, open)) }})
	})
	tt.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyLeft, ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
	}
	r := find(t, tt, "Items")
	tt.ClickAt(pt(r.X+4, r.Y+8))
	if want := []string{"bagtrue", "bagfalse", "bagtrue", "bagfalse", "bagtrue"}; !slices.Equal(got, want) {
		t.Fatalf("toggles %v, want %v", got, want)
	}
}

func TestPagerStepsAndResizes(t *testing.T) {
	page, size, total, changes := ui.NewSignal(0), ui.NewSignal(20), ui.NewSignal(312), 0
	tt := view(t, 600, 100, false, func() {
		data.Pager("Pages", total.Get, page, size, data.PagerOptions{}).OnChange(func() { changes++ })
	})
	if !tt.HasText("1–20 OF 312") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "NEXT")
	if page.Peek() != 1 || !tt.HasText("21–40 OF 312") {
		t.Fatalf("▶ went to page %d", page.Peek())
	}
	click(t, tt, "50")
	if size.Peek() != 50 || page.Peek() != 0 || !tt.HasText("1–50 OF 312") || changes != 2 {
		t.Fatalf("size 50 left page %d size %d", page.Peek(), size.Peek())
	}
	uitest.Set(tt, page, 6)
	if !tt.HasText("301–312 OF 312") {
		t.Fatalf("last page texts %q", tt.Texts())
	}
	uitest.Set(tt, total, 40)
	tt.Frame()
	if page.Peek() != 0 || changes != 3 {
		t.Fatalf("a shorter total left page %d, %d changes", page.Peek(), changes)
	}
}

func TestFilterBarTogglesAndClears(t *testing.T) {
	on, changes := ui.NewSignalFunc[[]string](nil, nil), 0
	tt := view(t, 400, 100, false, func() {
		data.FilterBar("Filters", ids("Fire", "Ice", "Bolt"), on).OnChange(func() { changes++ })
	})
	click(t, tt, "CLEAR")
	if changes != 0 {
		t.Fatal("CLEAR worked with nothing on")
	}
	click(t, tt, "Fire")
	click(t, tt, "Bolt")
	if !slices.Equal(on.Peek(), []string{"Fire", "Bolt"}) {
		t.Fatalf("chips left %v", on.Peek())
	}
	click(t, tt, "CLEAR")
	if len(on.Peek()) != 0 || changes != 3 {
		t.Fatalf("CLEAR left %v, %d changes", on.Peek(), changes)
	}
	before := tt.Image()
	uitest.Set(tt, on, []string{"Ice"})
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 3 {
		t.Fatal("a filter set outside does not show")
	}
}

func TestPropertyGridEditsEachKind(t *testing.T) {
	name, speed, fly := ui.NewSignal("Aria"), ui.NewSignal(3.0), ui.NewSignal(false)
	changes := 0
	props := []data.Property{{ID: "n", Name: "Name", Text: name}, {ID: "s", Name: "Speed", Number: speed}, {ID: "f", Name: "Fly", Switch: fly}}
	tt := view(t, 400, 200, false, func() {
		data.PropertyGrid("Hero", props, data.PropertyGridOptions{}).OnChange(func() { changes++ })
	})
	// The switch sits past the 80-dot name column.
	r := find(t, tt, "Fly")
	tt.ClickAt(pt(r.X+180, r.Y+r.H/2))
	if !fly.Peek() {
		t.Fatalf("the switch row did not switch: %v", r)
	}
	n := find(t, tt, "Name")
	tt.ClickAt(pt(n.X+380, n.Y+n.H/2))
	tt.Type("!")
	if name.Peek() != "Aria!" || changes != 2 {
		t.Fatalf("typing gave %q, %d changes", name.Peek(), changes)
	}
	for _, set := range []func(){func() { name.Set("Brom") }, func() { speed.Set(9) }, func() { fly.Set(false) }} {
		before := tt.Image()
		set()
		tt.Frame()
		if slices.Equal(before.Pix, tt.Image().Pix) || changes != 2 {
			t.Fatalf("a value set outside does not show, %d changes", changes)
		}
	}
	uitest.MustPanic(t, `data: Property "Both" needs exactly one value`, func() {
		view(t, 400, 200, false, func() {
			data.PropertyGrid("Bad", []data.Property{{ID: "b", Name: "Both", Text: name, Switch: fly}}, data.PropertyGridOptions{})
		})
	})
}

func TestPagerRefusesBadSizes(t *testing.T) {
	for _, sizes := range [][]int{{20, 0}, {20, -5}} {
		uitest.MustPanic(t, fmt.Sprintf("data: Pager page 0, size 20 of %v, total 50", sizes), func() {
			view(t, 400, 100, false, func() {
				data.Pager("Pages", func() int { return 50 }, ui.NewSignal(0), ui.NewSignal(20), data.PagerOptions{Sizes: sizes})
			})
		})
	}
}

func TestCollapsibleKeyInAVeilsFirstFrameOpensNothing(t *testing.T) {
	for _, veil := range []bool{false, true} {
		open := ui.NewSignal(false)
		tt := view(t, 300, 200, false, func() {
			data.Collapsible("Quests", open, func() { pixel.Text("Slay", pixel.TextOptions{}) })
		})
		tt.Key(0, ui.KeyTab)
		tt.Inert.Set(veil)
		tt.Key(0, ui.KeySpace)
		if open.Peek() == veil {
			t.Errorf("veiled %v, Space left it open %v", veil, open.Peek())
		}
	}
}

func TestVeilsStopKeysInTheirFirstFrame(t *testing.T) {
	items := ui.NewSignalFunc(ids("A", "B", "C"), nil)
	tree, at := ui.NewSignal("keys"), ui.NewSignal(0)
	for name, tc := range map[string]struct {
		build   func()
		mods    ui.Modifiers
		key     ui.Key
		touched func() bool
	}{
		"Sortable":  {func() { data.Sortable("List", items, data.SortableOptions{}) }, ui.Alt, ui.KeyDown, func() bool { return items.Peek()[0].ID != "A" }},
		"Tree":      {func() { data.Tree("Files", bag, tree, data.TreeOptions{}) }, 0, ui.KeyUp, func() bool { return tree.Peek() != "keys" }},
		"Inventory": {func() { data.Inventory("Bag", bagOf(potion, gem), at, data.InventoryOptions{}) }, 0, ui.KeyRight, func() bool { return at.Peek() != 0 }},
	} {
		tt := view(t, 400, 300, false, tc.build)
		tt.Key(0, ui.KeyTab)
		tt.Inert.Set(true)
		tt.Key(tc.mods, tc.key)
		if tc.touched() {
			t.Errorf("%s: a key in the veil's first frame changed it", name)
		}
	}
}

func TestDragsStopUnderAVeil(t *testing.T) {
	items := ui.NewSignalFunc(ids("A", "B", "C"), nil)
	tt := view(t, 400, 300, false, func() { data.Sortable("List", items, data.SortableOptions{}) })
	r := find(t, tt, "List")
	row := r.H / 3
	tt.Press(pt(r.X+10, r.Y+row/2), 0)
	tt.MoveTo(pt(r.X+10, r.Y+row*3/2))
	moved := fmt.Sprint(labels(items.Peek()))
	uitest.Set(tt, tt.Inert, true)
	tt.MoveTo(pt(r.X+10, r.Y+row*5/2))
	tt.Release(pt(r.X+10, r.Y+row*5/2))
	if moved != "[B A C]" || fmt.Sprint(labels(items.Peek())) != moved {
		t.Errorf("Sortable: %s before the veil, %v under it", moved, labels(items.Peek()))
	}
	held := bagOf(data.Item{Sprite: icon.Sword, Name: "Sword"}, gem)
	tt = view(t, 400, 300, false, func() { data.Inventory("Bag", held, ui.NewSignal(0), data.InventoryOptions{}) })
	r = find(t, tt, "Bag")
	tt.Press(pt(r.X+20, r.Y+20), 0)
	tt.MoveTo(pt(r.X+64, r.Y+20))
	tt.Inert.Set(true)
	tt.Release(pt(r.X+64, r.Y+20))
	if held.Peek()[0].Name != "Sword" {
		t.Error("Inventory swapped under the veil")
	}
}

func TestStateChangesAreLogged(t *testing.T) {
	row, at, file := ui.NewSignal("Aria"), ui.NewSignal(0), ui.NewSignal("?")
	items := bagOf(potion, gem)
	kids := map[string][]string{"/": {"/a"}}
	tt := view(t, 700, 300, false, func() {
		ui.Row().Children(func() {
			data.Table("Roster", []data.Column{{ID: "name", Title: "Name"}}, names, self, ui.NewSignal(data.Sort{}), row, data.TableOptions[string]{}, func(n, _ string) string { return n })
			data.Inventory("Bag", items, at, data.InventoryOptions{})
			data.Outline("Files", []string{"/"}, func(k string) []string { return kids[k] }, self, file, data.OutlineOptions[string]{})
		})
	})
	out := logs(func() {
		tt.ClickAt(tt.Find("Brom").Center())
		r := find(t, tt, "Bag")
		tt.ClickAt(pt(r.X+4, r.Y+4))
		tt.Key(0, ui.KeyRight)
		tt.ClickAt(tt.Find("/").Center())
		tt.Key(0, ui.KeyRight)
	})
	for _, want := range []string{"8bit: table chose", "8bit: inventory chose", "8bit: outline toggled"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in the logs:\n%s", want, out)
		}
	}
}

// logs captures debug logs while fn runs.
func logs(fn func()) string {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	fn()
	return buf.String()
}
