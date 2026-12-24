package navigation_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// open is a test window that fails on MyGo's reports.
func open(t *testing.T, w, h float32, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, build)
}

// opts gives each name itself as ID.
func opts(names ...string) []input.Option {
	out := make([]input.Option, len(names))
	for i, n := range names {
		out[i] = input.Option{ID: n, Label: n}
	}
	return out
}

// slots are the palette slots of a box's dots.
func slots(t *testing.T, img *image.RGBA, r ui.Rect) []pixel.Slot {
	t.Helper()
	var out []pixel.Slot
	for y := int(r.Y); y < int(r.Y+r.H); y += 2 {
		for x := int(r.X); x < int(r.X+r.W); x += 2 {
			c, found := img.RGBAAt(x, y), false
			for s, pc := range pixel.SpringDay.Colors {
				if pc.R == c.R && pc.G == c.G && pc.B == c.B {
					out, found = append(out, pixel.Slot(s)), true
					break
				}
			}
			if !found {
				t.Fatalf("pixel %d,%d off the palette", x, y)
			}
		}
	}
	return out
}

func count(s []pixel.Slot, want pixel.Slot) int {
	n := 0
	for _, v := range s {
		if v == want {
			n++
		}
	}
	return n
}

func TestTabsChooseAndShowTheirPanel(t *testing.T) {
	for _, side := range []bool{false, true} {
		tab, changes := ui.NewSignal("Items"), 0
		names := opts("Items", "Magic", "Status")
		tt := open(t, 500, 300, func() {
			panel := func() { pixel.Text(func() string { return "panel " + tab.Get() }, pixel.TextOptions{}) }
			if side {
				navigation.VerticalTabs("Menu", names, tab, panel).OnChange(func() { changes++ })
			} else {
				navigation.Tabs("Menu", names, tab, panel).OnChange(func() { changes++ })
			}
		})
		tt.Click("Magic")
		tt.Find("panel Magic")
		// The panel's edge breaks open under the chosen tab only.
		edge := func(l string) pixel.Slot {
			r := tt.Find(l)
			if side {
				return slots(t, tt.Image(), ui.Rect{X: r.X + r.W, Y: r.Y + r.H/2, W: 2, H: 2})[0]
			}
			return slots(t, tt.Image(), ui.Rect{X: r.X + r.W/2, Y: r.Y + r.H, W: 2, H: 2})[0]
		}
		if edge("Magic") == pixel.Edge || edge("Items") != pixel.Edge {
			t.Fatalf("side %v: the chosen tab does not join the panel", side)
		}
		tt.Key(0, ui.KeyRight)
		if tab.Peek() != "Status" || changes != 2 || !tt.Shows("panel Status") {
			t.Fatalf("side %v: click and Right gave tab %s after %d changes", side, tab.Peek(), changes)
		}
	}
}

func TestSidebarChoosesAcrossSections(t *testing.T) {
	sel := ui.NewSignal("town")
	tt := open(t, 400, 300, func() {
		navigation.Sidebar("Places", []navigation.SidebarSection{
			{ID: "world", Title: "WORLD", Items: []navigation.SidebarItem{{ID: "town", Icon: icon.Home, Label: "Town"}, {ID: "field", Icon: icon.Map, Label: "Field"}}},
			{ID: "mail", Title: "MAIL", Items: []navigation.SidebarItem{{ID: "inbox", Icon: icon.Mail, Label: "Inbox", Badge: "3"}}},
		}, sel, navigation.SidebarOptions{})
	})
	tt.Click("Field")
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "inbox" {
		t.Fatalf("click and Down chose %s, want the next section's item", sel.Peek())
	}
	if count(slots(t, tt.Image(), tt.Find("Inbox")), pixel.Bad) == 0 {
		t.Fatal("the badge does not show")
	}
}

func TestBreadcrumbsLinkAllButTheLast(t *testing.T) {
	clicked := ""
	tt := open(t, 400, 100, func() {
		navigation.Breadcrumbs("Path", opts("World", "Cave", "B2"), navigation.BreadcrumbsOptions{OnClick: func(id string) { clicked = id }})
	})
	tt.Click("B2")
	n := 0
	for _, s := range tt.Texts() {
		if s == "B2" {
			n++
		}
	}
	if clicked != "" || n != 1 {
		t.Fatalf("the last part linked, or shows %d times", n)
	}
	tt.Click("Cave")
	if clicked != "Cave" {
		t.Fatalf("Cave reported %q", clicked)
	}
}

func TestPaginationAndDots(t *testing.T) {
	page, dot := ui.NewSignal(5), ui.NewSignal(1)
	tt := open(t, 600, 200, func() {
		navigation.Pagination("Pages", page, 9)
		navigation.PageDots("Slides", dot, 4)
	})
	for _, l := range []string{"1", "4", "5", "6", "9"} {
		tt.Find(l)
	}
	if tt.Shows("3") || tt.Shows("7") {
		t.Fatal("pages far from the current one show")
	}
	tt.Click("6")
	tt.Key(0, ui.KeySpace)
	if page.Peek() != 6 || !tt.Focused("6") {
		t.Fatalf("the focus left the clicked page: page %d", page.Peek())
	}
	tt.Click("NEXT")
	if page.Peek() != 7 {
		t.Fatalf("6 then NEXT gave %d", page.Peek())
	}
	uitest.Set(tt, page, 1)
	tt.Click("PREVIOUS")
	if page.Peek() != 1 {
		t.Fatal("PREVIOUS moved past page 1")
	}
	// The click lands on the third of four dots.
	tt.Click("Slides")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if dot.Peek() != 4 {
		t.Fatalf("a click and Right gave dot %d", dot.Peek())
	}
	r := tt.Find("Slides")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
	if dot.Peek() != 1 {
		t.Fatalf("a click on the first dot gave %d", dot.Peek())
	}
}

func TestStepsWaveUnlessReduced(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := uitest.Open(t, 400, 100, uitest.Options{Reduce: reduce}, func() {
			navigation.Steps([]string{"Gate", "Cave", "Peak"}, pixel.Fixed(1), navigation.StepsOptions{})
		})
		r := tt.Find("Gate, Cave, Peak")
		before := slots(t, tt.Image(), r)
		tt.Advance(300 * time.Millisecond)
		if waved := !slices.Equal(before, slots(t, tt.Image(), r)); waved == reduce {
			t.Errorf("reduce %v: the flag waved %v", reduce, waved)
		}
	}
}

func TestToolbarIsOneTabStop(t *testing.T) {
	tt := open(t, 400, 100, func() {
		input.Button("before", func() {}, input.ButtonOptions{})
		navigation.Toolbar("Tools", navigation.ToolbarOptions{}, func() {
			input.IconButton(pixel.Fixed(icon.Edit), "Pen", func() {}, input.IconButtonOptions{})
			input.IconButton(pixel.Fixed(icon.Trash), "Erase", func() {}, input.IconButtonOptions{})
		})
		input.Button("after", func() {}, input.ButtonOptions{})
	})
	tt.Click("before")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Erase") {
		t.Fatal("Right did not move along the toolbar")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("after") {
		t.Fatal("Tab did not leave the toolbar")
	}
}

func TestBackForwardWalksHistory(t *testing.T) {
	r := ui.NewRouter("/a")
	r.Push("/b")
	moved := 0
	tt := open(t, 300, 100, func() {
		navigation.BackForward(r, navigation.BackForwardOptions{OnMove: func() { moved++ }})
	})
	tt.Click("FORWARD")
	tt.Click("BACK")
	if r.Path() != "/a" || moved != 1 {
		t.Fatalf("BACK went to %q after %d moves", r.Path(), moved)
	}
	tt.Click("BACK")
	tt.Click("FORWARD")
	if r.Path() != "/b" {
		t.Fatalf("FORWARD went to %q", r.Path())
	}
}

func TestTableOfContentsMarksTheCurrent(t *testing.T) {
	cur := ui.NewSignal("controls")
	tt := open(t, 400, 200, func() {
		navigation.TableOfContents("Manual", []navigation.TocItem{{ID: "controls", Title: "Controls"}, {ID: "jumping", Title: "Jumping", Level: 1}, {ID: "bosses", Title: "Bosses"}}, cur, navigation.TableOfContentsOptions{})
	})
	tt.Click("Jumping")
	tt.Key(0, ui.KeyDown)
	if cur.Peek() != "bosses" {
		t.Fatalf("click and Down gave %s", cur.Peek())
	}
	// The marker sits left of the title's indent.
	b := tt.Find("Bosses")
	if count(slots(t, tt.Image(), ui.Rect{X: b.X, Y: b.Y, W: 12, H: b.H}), pixel.Accent) == 0 {
		t.Fatal("no ▶ at the current section")
	}
}
