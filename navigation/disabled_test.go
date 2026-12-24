package navigation_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
)

// Each control, disabled after taking focus, ignores every input.
func TestDisabledNavigationTakesNoInput(t *testing.T) {
	type state struct {
		n      *ui.Signal[int]
		s      *ui.Signal[string]
		events int
	}
	items := []navigation.MenuItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}
	cases := []struct {
		name, label string
		build       func(v *state) ui.Element
	}{
		{"Tabs", "Two", func(v *state) ui.Element {
			return navigation.Tabs("T", opts("One", "Two", "Six"), v.s, func() {})
		}},
		{"Sidebar", "Two", func(v *state) ui.Element {
			return navigation.Sidebar("S", []navigation.SidebarSection{{ID: "s", Items: []navigation.SidebarItem{{ID: "One", Label: "One"}, {ID: "Two", Label: "Two"}, {ID: "Six", Label: "Six"}}}}, v.s, navigation.SidebarOptions{})
		}},
		{"PageDots", "Dots", func(v *state) ui.Element { return navigation.PageDots("Dots", v.n, 5) }},
		{"CommandMenu", "Cmd", func(v *state) ui.Element {
			return navigation.CommandMenu("Cmd", items, navigation.CommandMenuOptions{OnChoose: func(string) { v.events++ }, OnCancel: func() { v.events++ }})
		}},
		{"DropdownMenu", "Drop", func(v *state) ui.Element {
			return navigation.DropdownMenu("Drop", items, navigation.DropdownMenuOptions{OnChoose: func(string) { v.events++ }})
		}},
		{"LevelSelect", "Stages", func(v *state) ui.Element {
			return navigation.LevelSelect("Stages", []navigation.Stage{{ID: "One", Name: "1"}, {ID: "Two", Name: "2"}, {ID: "Six", Name: "3"}}, v.s, navigation.LevelSelectOptions{OnChoose: func(string) { v.events++ }})
		}},
		{"WorldMap", "World", func(v *state) ui.Element {
			nodes := []navigation.MapNode{{ID: "One", Name: "A", X: 20, Y: 20}, {ID: "Two", Name: "B", X: 80, Y: 20}}
			return navigation.WorldMap("World", nodes, [][2]string{{"One", "Two"}}, v.s, navigation.WorldMapOptions{OnEnter: func(string) { v.events++ }})
		}},
		{"DocumentTabs", "Two", func(v *state) ui.Element {
			return navigation.DocumentTabs("D", opts("One", "Two"), v.s, navigation.DocumentTabsOptions{OnClose: func(string) { v.events++ }})
		}},
		{"NavRail", "Map", func(v *state) ui.Element {
			return navigation.NavRail("R", []navigation.NavItem{{ID: "One", Icon: icon.Home, Label: "Home"}, {ID: "Two", Icon: icon.Map, Label: "Map"}, {ID: "Six", Icon: icon.Gem, Label: "Gem"}}, v.s)
		}},
	}
	ran := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := state{n: ui.NewSignal(1), s: ui.NewSignal("One")}
			off := ui.NewSignal(false)
			tt := open(t, 500, 400, func() {
				tc.build(&v).Disabled(off)
				ui.Box().Style(style.Width(4), style.Height(4)).Label("elsewhere")
			})
			tt.Click(tc.label)
			off.Set(true)
			tt.Frame()
			if tt.Focused(tc.label) && !tt.Focused("elsewhere") {
				t.Fatal("a disabled control kept the focus")
			}
			snap := func() string { return fmt.Sprint(v.n.Peek(), v.s.Peek(), v.events) }
			before := snap()
			for _, k := range []ui.Key{ui.KeyDown, ui.KeyRight, ui.KeyUp, ui.KeyLeft, ui.KeyEnd, ui.KeyEnter, ui.KeySpace, ui.KeyEscape, ui.KeyDelete} {
				tt.Key(0, k)
			}
			if err := tt.Tester.Click(tc.label); err != nil {
				t.Fatal(err)
			}
			if now := snap(); now != before {
				t.Fatalf("disabled control changed: %s to %s", before, now)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no cases ran")
	}
}
