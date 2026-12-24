package navigation_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
)

func TestPageDotsKeysDoNotClickWhereThePointerRests(t *testing.T) {
	page := ui.NewSignal(1)
	tt := open(t, 400, 200, func() { navigation.PageDots("Pages", page, 9) })
	r := tt.Find("Pages")
	tt.MoveTo(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if page.Peek() != 1 {
		t.Fatalf("Space and Enter turned to page %d", page.Peek())
	}
}

func TestSpaceTakesTheCursorNotThePointer(t *testing.T) {
	chosen := ""
	tt := open(t, 400, 300, func() {
		navigation.CommandMenu("Battle", []navigation.MenuItem{{ID: "FIGHT", Label: "FIGHT"}, {ID: "MAGIC", Label: "MAGIC"}, {ID: "RUN", Label: "RUN"}}, navigation.CommandMenuOptions{OnChoose: func(id string) { chosen = id }})
	})
	r := tt.Find("Battle")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 6})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if chosen != "FIGHT" {
		t.Fatalf("Space in the menu chose %q", chosen)
	}
	at, entered := ui.NewSignal("town"), 0
	nodes := []navigation.MapNode{{ID: "town", Name: "Town", X: 20, Y: 20}, {ID: "cave", Name: "Cave", X: 120, Y: 20}}
	tt = open(t, 600, 400, func() {
		navigation.WorldMap("Map", nodes, [][2]string{{"town", "cave"}}, at, navigation.WorldMapOptions{OnEnter: func(string) { entered++ }})
	})
	r = tt.Find("Map")
	// The pointer rests on the Cave; the hero is home.
	tt.MoveTo(ui.Point{X: r.X + 2*120, Y: r.Y + 2*20})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if at.Peek() != "town" || entered != 1 {
		t.Fatalf("Space walked to %s, entered %d times", at.Peek(), entered)
	}
}
