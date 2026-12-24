package navigation_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var navItems = []navigation.NavItem{{ID: "home", Icon: icon.Home, Label: "Home"}, {ID: "map", Icon: icon.Map, Label: "Map"}, {ID: "options", Icon: icon.Settings, Label: "Options"}}

func TestNavRailNamesTheHoveredItem(t *testing.T) {
	sel := ui.NewSignal("home")
	tt := open(t, 400, 200, func() { navigation.NavRail("Rail", navItems, sel) })
	m := tt.Find("Map")
	label := ui.Rect{X: m.X + m.W + 8, Y: m.Y, W: 60, H: m.H}
	before := slots(t, tt.Image(), label)
	tt.MoveTo(ui.Point{X: m.X + m.W/2, Y: m.Y + m.H/2})
	if slices.Equal(before, slots(t, tt.Image(), label)) {
		t.Fatal("hovering showed no name")
	}
	tt.Click("Map")
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "options" {
		t.Fatalf("click and Down gave %s", sel.Peek())
	}
}

func TestBottomNavChooses(t *testing.T) {
	sel, changes := ui.NewSignal("home"), 0
	tt := open(t, 400, 200, func() {
		navigation.BottomNav("Bottom", navItems, sel).OnChange(func() { changes++ })
	})
	tt.Click("Options")
	tt.Key(0, ui.KeyLeft)
	if sel.Peek() != "map" || changes != 2 {
		t.Fatalf("click and Left gave %s after %d changes", sel.Peek(), changes)
	}
}

func TestLevelSelectMovesAndEnters(t *testing.T) {
	sel, chosen := ui.NewSignal("1-1"), 0
	stages := []navigation.Stage{{ID: "1-1", Name: "1-1", Cleared: true, Stars: 3}, {ID: "1-2", Name: "1-2", Cleared: true, Stars: 1}, {ID: "1-3", Name: "1-3"}, {ID: "1-4", Name: "1-4", Locked: true}}
	tt := open(t, 400, 200, func() {
		navigation.LevelSelect("Stages", stages, sel, navigation.LevelSelectOptions{Columns: 2, OnChoose: func(string) { chosen++ }})
	})
	tt.Click("Stages")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "1-4" || chosen != 0 {
		t.Fatalf("moved to %s; a locked stage was chosen %d times", sel.Peek(), chosen)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "1-3" || chosen != 1 {
		t.Fatalf("Enter on an open stage: %s, chosen %d", sel.Peek(), chosen)
	}
	if count(slots(t, tt.Image(), tt.Find("Stages")), pixel.Warn) == 0 {
		t.Fatal("cleared stages show no stars")
	}
}

func TestWorldMapWalksAndEnters(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		at, entered := ui.NewSignal("home"), 0
		nodes := []navigation.MapNode{{ID: "home", Name: "Home", X: 30, Y: 70}, {ID: "woods", Name: "Woods", X: 110, Y: 70}, {ID: "cave", Name: "Cave", X: 110, Y: 20, Locked: true}}
		tt := uitest.Open(t, 600, 400, uitest.Options{Reduce: reduce}, func() {
			navigation.WorldMap("World", nodes, [][2]string{{"home", "woods"}, {"woods", "cave"}}, at, navigation.WorldMapOptions{OnEnter: func(string) { entered++ }})
		})
		tt.Click("World")
		tt.Key(0, ui.KeyRight)
		mid := slots(t, tt.Image(), tt.Find("World"))
		tt.Advance(time.Second)
		walked := !slices.Equal(mid, slots(t, tt.Image(), tt.Find("World")))
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyEnter)
		if at.Peek() != "woods" || entered != 1 || walked == reduce {
			t.Fatalf("reduce %v: at %s, entered %d, walked %v", reduce, at.Peek(), entered, walked)
		}
	}
}

func TestDocumentTabsClose(t *testing.T) {
	sel, closed := ui.NewSignal("map.txt"), ""
	tt := open(t, 500, 100, func() {
		navigation.DocumentTabs("Files", opts("map.txt", "save.dat"), sel, navigation.DocumentTabsOptions{OnClose: func(id string) { closed = id }})
	})
	tt.Click("CLOSE save.dat")
	if closed != "save.dat" || sel.Peek() != "map.txt" {
		t.Fatalf("× closed %q and chose %s", closed, sel.Peek())
	}
	tt.Click("map.txt")
	tt.Key(0, ui.KeyDelete)
	if closed != "map.txt" {
		t.Fatalf("Delete closed %q", closed)
	}
}
