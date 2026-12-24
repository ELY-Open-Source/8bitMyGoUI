package data_test

import (
	"fmt"
	"image"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view opens a window; inert veils every control.
func view(t *testing.T, w, h float32, inert bool, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Inert: inert}, build)
}

func find(t *testing.T, tt *uitest.Window, label string) ui.Rect {
	t.Helper()
	return tt.Find(label)
}

func shows(tt *uitest.Window, label string) bool { return tt.Shows(label) }

// slot is the palette slot of pixel x, y.
func slot(t *testing.T, img *image.RGBA, x, y int) pixel.Slot {
	t.Helper()
	c := img.RGBAAt(x, y)
	for s, pc := range pixel.SpringDay.Colors {
		if pc.R == c.R && pc.G == c.G && pc.B == c.B {
			return pixel.Slot(s)
		}
	}
	t.Fatalf("pixel %d,%d is %v, off the palette", x, y, c)
	return 0
}

// keeps fails on off-palette colors or split dots.
func keeps(t *testing.T, img *image.RGBA) {
	t.Helper()
	b := img.Bounds()
	for y := 0; y+1 < b.Dy(); y += 2 {
		for x := 0; x+1 < b.Dx(); x += 2 {
			slot(t, img, x, y)
			c := img.RGBAAt(x, y)
			if img.RGBAAt(x+1, y) != c || img.RGBAAt(x, y+1) != c || img.RGBAAt(x+1, y+1) != c {
				t.Fatalf("dot at %d,%d is split", x/2, y/2)
			}
		}
	}
}

func click(t *testing.T, tt *uitest.Window, label string) {
	t.Helper()
	tt.Click(label)
}

var names = []string{"Aria", "Brom", "Cyra", "Dax", "Eko"}

func self(s string) string { return s }

func ids(list ...string) []input.Option {
	out := make([]input.Option, len(list))
	for i, l := range list {
		out[i] = input.Option{ID: l, Label: l}
	}
	return out
}

func labels(list []input.Option) (out []string) {
	for _, o := range list {
		out = append(out, o.ID)
	}
	return out
}

func roster(sort *ui.Signal[data.Sort], sel *ui.Signal[string], sorted, changes *int) {
	cols := []data.Column{{ID: "name", Title: "Name"}, {ID: "lv", Title: "LV", Width: 30}}
	data.Table("Roster", cols, names, self, sort, sel, data.TableOptions[string]{OnSort: func(data.Sort) { *sorted++ }}, func(n, col string) string {
		if col == "name" {
			return n
		}
		return fmt.Sprint(slices.Index(names, n) + 1)
	}).OnChange(func() { *changes++ })
}

func TestTableSortsAndChooses(t *testing.T) {
	sort, sel := ui.NewSignal(data.Sort{}), ui.NewSignal("")
	sorted, changes := 0, 0
	tt := view(t, 500, 300, false, func() { roster(sort, sel, &sorted, &changes) })
	click(t, tt, "LV")
	click(t, tt, "LV")
	if sort.Peek() != (data.Sort{Column: "lv", Desc: true}) || sorted != 2 {
		t.Fatalf("two clicks on LV gave %+v", sort.Peek())
	}
	click(t, tt, "Name")
	if sort.Peek() != (data.Sort{Column: "name"}) || changes != 0 {
		t.Fatalf("a click on Name gave %+v", sort.Peek())
	}
	tt.ClickAt(tt.Find("Cyra, 3").Center())
	tt.Key(0, ui.KeyDown)
	r := find(t, tt, "Dax, 4")
	if bar := slot(t, tt.Image(), int(r.X)+r2i(r.W)-4, int(r.Y)+4); sel.Peek() != "Dax" || changes != 2 || bar != pixel.Accent {
		t.Fatalf("click on Cyra, Down chose %q, painted %v", sel.Peek(), bar)
	}
	uitest.Set(tt, sel, "Aria")
	r = find(t, tt, "Aria, 1")
	if bar := slot(t, tt.Image(), int(r.X)+r2i(r.W)-4, int(r.Y)+4); bar != pixel.Accent || changes != 2 {
		t.Fatalf("a choice set outside painted %v", bar)
	}
	keeps(t, tt.Image())
}

func TestTableZebraDithersOddRows(t *testing.T) {
	sort, sel := ui.NewSignal(data.Sort{}), ui.NewSignal("")
	sorted, changes := 0, 0
	tt := view(t, 500, 300, false, func() { roster(sort, sel, &sorted, &changes) })
	shaded := func(label string) int {
		r, img, n := find(t, tt, label), tt.Image(), 0
		for x := int(r.X) + 120; x < int(r.X)+160; x += 2 {
			if slot(t, img, x, int(r.Y)+4) == pixel.Shade {
				n++
			}
		}
		return n
	}
	if even, odd := shaded("Aria, 1"), shaded("Brom, 2"); even != 0 || odd == 0 {
		t.Fatalf("Shade dots: even row %d, odd row %d", even, odd)
	}
}

var bag = []data.TreeNode{{ID: "bag", Label: "Bag", Children: []data.TreeNode{{ID: "potion", Label: "Potion"}, {ID: "ether", Label: "Ether"}}}, {ID: "keys", Label: "Keys"}}

func TestTreeOpensAndSteers(t *testing.T) {
	sel, changes := ui.NewSignal("keys"), 0
	tt := view(t, 400, 300, false, func() {
		data.Tree("Items", bag, sel, data.TreeOptions{}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Items")
	tt.ClickAt(ui.Point{X: r.X + 60, Y: r.Y + 8})
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "ether" || changes != 3 {
		t.Fatalf("click, Right, Right, Down chose %q in %d", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "keys" {
		t.Fatalf("Left, Left, Down chose %q", sel.Peek())
	}
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 8})
	if sel.Peek() != "bag" {
		t.Fatalf("a click on the arrow chose %q", sel.Peek())
	}
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "potion" {
		t.Fatalf("the arrow did not open Bag: Down chose %q", sel.Peek())
	}
}

func TestTreeRevealsAChoiceInAClosedBranch(t *testing.T) {
	sel := ui.NewSignal("ether")
	tt := view(t, 400, 300, false, func() { data.Tree("Items", bag, sel, data.TreeOptions{}) })
	if r := find(t, tt, "Items"); sel.Peek() != "ether" || r.H != 4*2*pixel.LineHeight {
		t.Fatalf("the choice became %q in %v, want Bag opened on Ether", sel.Peek(), r)
	}
}

func TestTreeDrawsValuesInTheirSlot(t *testing.T) {
	sel := ui.NewSignal("name")
	roots := []data.TreeNode{{ID: "name", Label: "name", Value: `"Aria"`, Slot: pixel.Good}, {ID: "hp", Label: "hp", Value: "42", Slot: pixel.Warn}}
	tt := view(t, 300, 200, false, func() { data.Tree("Doc", roots, sel, data.TreeOptions{}) })
	count := func(row int, s pixel.Slot) int {
		r, img := find(t, tt, "Doc"), tt.Image()
		n, want := 0, pixel.SpringDay.Colors[s]
		for y := int(r.Y) + row*2*pixel.LineHeight; y < int(r.Y)+(row+1)*2*pixel.LineHeight; y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if c := img.RGBAAt(x, y); c.R == want.R && c.G == want.G && c.B == want.B {
					n++
				}
			}
		}
		return n
	}
	if count(0, pixel.Good) != 0 || count(1, pixel.Warn) == 0 {
		t.Fatalf("values: Good on the chosen row %d, Warn below %d", count(0, pixel.Good), count(1, pixel.Warn))
	}
	// A click on the middle chooses the second row.
	tt.ClickAt(tt.Find("Doc").Center())
	if sel.Peek() != "hp" || count(0, pixel.Good) == 0 || count(1, pixel.Warn) != 0 {
		t.Fatalf("choosing hp (%q) did not swap which value is inked", sel.Peek())
	}
	uitest.Set(tt, sel, "name")
	if count(0, pixel.Good) != 0 || count(1, pixel.Warn) == 0 {
		t.Fatal("a choice set outside does not show")
	}
	uitest.Set(tt, sel, "hp")
	if count(0, pixel.Good) == 0 || count(1, pixel.Warn) != 0 {
		t.Fatal("choosing hp did not swap which value is inked")
	}
}

func TestTreeLeavesAnUnknownChoiceAlone(t *testing.T) {
	chosen, changed := ui.NewSignal("9/9"), 0
	tt := view(t, 400, 300, false, func() { data.Tree("Files", bag, chosen, data.TreeOptions{}).OnChange(func() { changed++ }) })
	if chosen.Peek() != "9/9" || changed != 0 {
		t.Fatalf("an unknown choice became %q, %d changes", chosen.Peek(), changed)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if chosen.Peek() != "bag" || changed != 1 {
		t.Fatalf("Down chose %q, %d changes", chosen.Peek(), changed)
	}
}

func TestOutlineOpensAndChooses(t *testing.T) {
	sel, changes := ui.NewSignal("?"), 0
	kids := map[string][]string{"/": {"/a", "/b"}, "/a": {"/a/x"}}
	tt := view(t, 400, 300, false, func() {
		data.Outline("Files", []string{"/"}, func(k string) []string { return kids[k] }, self, sel, data.OutlineOptions[string]{}).OnChange(func() { changes++ })
	})
	tt.ClickAt(tt.Find("/").Center())
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if sel.Peek() != "/a/x" || !shows(tt, "/b") || changes != 3 {
		t.Fatalf("Right, Down, Right, Right chose %q in %d", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if sel.Peek() != "/a" || shows(tt, "/a/x") {
		t.Fatalf("Left, Left chose %q", sel.Peek())
	}
	tt.ClickAt(tt.Find("/b").Center())
	r := find(t, tt, "/b")
	if bar := slot(t, tt.Image(), int(r.X)+4, int(r.Y)+4); sel.Peek() != "/b" || bar != pixel.Accent {
		t.Fatalf("a click chose %q, painted %v", sel.Peek(), bar)
	}
	uitest.Set(tt, sel, "/a")
	r = find(t, tt, "/a")
	if bar := slot(t, tt.Image(), int(r.X)+4, int(r.Y)+4); bar != pixel.Accent {
		t.Fatalf("a choice set outside painted %v", bar)
	}
	keeps(t, tt.Image())
}

func TestGridViewMovesInTwoDimensions(t *testing.T) {
	sel, changes, sent := ui.NewSignal(0), 0, 0
	items := make([]int, 30)
	for i := range items {
		items[i] = i
	}
	tt := view(t, 400, 300, false, func() {
		data.GridView("Tiles", items, func(i int) int { return i }, sel, data.GridViewOptions[int]{CellWidth: 40, CellHeight: 40, OnSubmit: func(int) { sent++ }}, func(i int) {
			ui.Box().Style(s.Grow(1)).Label(fmt.Sprintf("tile %d", i))
		}).OnChange(func() { changes++ })
	})
	// The columns settle on the second frame.
	tt.Frame()
	tt.ClickAt(tt.Find("tile 1").Center())
	tt.Key(0, ui.KeyDown)
	a, b := find(t, tt, "tile 1"), find(t, tt, fmt.Sprintf("tile %d", sel.Peek()))
	if a.X != b.X || b.Y <= a.Y || changes != 2 {
		t.Fatalf("Down from tile 1 chose %d at %v, from %v; %d changes", sel.Peek(), b, a, changes)
	}
	tt.Key(0, ui.KeyEnter)
	if sent != 1 {
		t.Fatal("Enter did not submit")
	}
	uitest.Set(tt, sel, 0)
	r := find(t, tt, "tile 0")
	if got := slot(t, tt.Image(), int(r.X), int(r.Y)); got != pixel.Accent || changes != 2 {
		t.Fatalf("a choice set outside painted %v", got)
	}
	keeps(t, tt.Image())
}

func TestInfiniteListAsksOncePerLength(t *testing.T) {
	n := ui.NewSignal(3)
	asks, done := 0, ui.NewSignal(false)
	lines := func() []int {
		out := make([]int, n.Get())
		for i := range out {
			out[i] = i
		}
		return out
	}
	tt := view(t, 300, 300, false, func() {
		data.InfiniteList("Log", lines, func(i int) int { return i }, func() { asks++ }, data.InfiniteListOptions{Done: done.Get}, func(i int) {
			pixel.Text(fmt.Sprintf("line %d", i), pixel.TextOptions{})
		})
	})
	tt.Frame()
	if asks != 1 || !tt.HasText("NOW LOADING") {
		t.Fatalf("%d asks with LOADING %v", asks, tt.HasText("NOW LOADING"))
	}
	uitest.Set(tt, n, 5)
	tt.Frame()
	if asks != 2 {
		t.Fatalf("%d asks after more rows came", asks)
	}
	uitest.Set(tt, done, true)
	if tt.HasText("NOW LOADING") || asks != 2 {
		t.Fatal("Done kept the LOADING row")
	}
}

func TestSearchResultsCountAndMark(t *testing.T) {
	sel, opened, changes := ui.NewSignal("sword"), 0, 0
	hits := []data.Hit{{ID: "sword", Title: "Fire Sword", Text: "A blade of fire"}, {ID: "bow", Title: "Ice Bow", Text: "Shoots ice"}}
	tt := view(t, 400, 300, false, func() {
		data.SearchResults("Results", "fire", hits, sel, data.SearchResultsOptions{OnSubmit: func(data.Hit) { opened++ }}).OnChange(func() { changes++ })
	})
	if !tt.HasText("FOUND: 2") {
		t.Fatalf("texts %q", tt.Texts())
	}
	r, img := find(t, tt, "Fire Sword"), tt.Image()
	if marks := slot(t, img, int(r.X)+4, int(r.Y)+6); marks != pixel.Warn {
		t.Fatalf("the match is marked %v", marks)
	}
	tt.ClickAt(tt.Find("Ice Bow").Center())
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "bow" || opened != 1 || changes != 1 {
		t.Fatalf("sel %q, %d opened, %d changes", sel.Peek(), opened, changes)
	}
	before := tt.Image()
	uitest.Set(tt, sel, "sword")
	if slices.Equal(before.Pix, tt.Image().Pix) || changes != 1 {
		t.Fatal("a hit chosen outside does not show")
	}
	if !slices.Contains(tt.Texts(), "Shoots ice") {
		t.Fatal("snippets are not read")
	}
}

// lists shows one of each scrolling view.
func lists(off *ui.Signal[bool]) {
	many := make([]string, 90)
	for i := range many {
		many[i] = fmt.Sprintf("row %d", i)
	}
	ui.Row().Children(func() {
		data.List("Rows", many, self, ui.NewSignal("row 1"), data.ListOptions[string]{Height: 60}, self, func(v string) {
			pixel.Text(v, pixel.TextOptions{})
		}).Style(s.Width(100)).Disabled(off)
		data.Table("Grid", []data.Column{{ID: "row", Title: "Row"}}, many, self, ui.NewSignal(data.Sort{}), ui.NewSignal("row 1"), data.TableOptions[string]{Height: 60}, func(v, _ string) string { return v }).Disabled(off)
		data.Outline("Tree", many, func(string) []string { return nil }, self, ui.NewSignal("row 1"), data.OutlineOptions[string]{Height: 60}).Disabled(off)
		ui.Box().Style(s.Width(120)).Children(func() {
			data.GridView("Cells", many, self, ui.NewSignal("row 0"), data.GridViewOptions[string]{CellWidth: 20, CellHeight: 20, Height: 40}, func(v string) {
				ui.Box().Style(s.Grow(1)).Label("cell " + v)
			}).Disabled(off)
		})
	})
}

func TestListsKeepWholeDotsWhenScrolledByHalfADot(t *testing.T) {
	tt := view(t, 800, 300, false, func() { lists(ui.NewSignal(false)) })
	for _, l := range []string{"Tree", "Grid", "Rows", "Cells"} {
		r := find(t, tt, l)
		at := ui.Point{X: r.X + 20, Y: r.Y + 20}
		tt.MoveTo(at)
		tt.Scroll(at, 0, 1)
	}
	keeps(t, tt.Image())
}

func TestOffListsIgnoreTheWheelAndKeepThePalette(t *testing.T) {
	for _, inert := range []bool{false, true} {
		tt := view(t, 800, 300, inert, func() { lists(ui.NewSignal(!inert)) })
		for _, l := range []string{"Rows", "Grid", "Tree", "Cells"} {
			r := find(t, tt, l)
			before := tt.Texts()
			at := ui.Point{X: r.X + 20, Y: r.Y + 30}
			tt.MoveTo(at)
			tt.Scroll(at, 0, 80)
			if !slices.Equal(before, tt.Texts()) {
				t.Fatalf("inert %v: the wheel moved %s", inert, l)
			}
		}
		keeps(t, tt.Image())
	}
}

func TestInertInfiniteListIgnoresTheWheel(t *testing.T) {
	items := make([]int, 40)
	for i := range items {
		items[i] = i
	}
	asks := 0
	tt := view(t, 300, 300, true, func() {
		data.InfiniteList("Log", items, func(i int) int { return i }, func() { asks++ }, data.InfiniteListOptions{Height: 60}, func(i int) {
			pixel.Text(fmt.Sprintf("line %d", i), pixel.TextOptions{})
		})
	})
	r := find(t, tt, "Log")
	at := ui.Point{X: r.X + 20, Y: r.Y + 30}
	tt.MoveTo(at)
	for range 20 {
		tt.Scroll(at, 0, 200)
	}
	if !shows(tt, "line 0") || asks != 0 {
		t.Fatalf("the wheel moved an inert list to %q; %d asks", tt.Texts(), asks)
	}
}
