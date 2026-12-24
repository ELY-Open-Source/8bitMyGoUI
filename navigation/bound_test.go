package navigation_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
)

// Bound values report user edits and follow the app.
func TestBoundValuesReportEditsAndFollow(t *testing.T) {
	stages := []navigation.Stage{{ID: "a", Name: "one"}, {ID: "b", Name: "two"}}
	nodes := []navigation.MapNode{{ID: "a", Name: "A", X: 20, Y: 20}, {ID: "b", Name: "B", X: 80, Y: 20}}
	toc := []navigation.TocItem{{ID: "a", Title: "one"}, {ID: "b", Title: "two"}}
	side := []navigation.SidebarSection{{ID: "s", Items: []navigation.SidebarItem{{ID: "a", Label: "one"}, {ID: "b", Label: "two"}}}}
	text := func(build func(v *ui.Signal[string]) ui.Element) func() (ui.Element, func() string, func(*uitest.Window)) {
		return func() (ui.Element, func() string, func(*uitest.Window)) {
			v := ui.NewSignal("a")
			return build(v), v.Peek, func(w *uitest.Window) { uitest.Set(w, v, "b") }
		}
	}
	number := func(build func(v *ui.Signal[int]) ui.Element) func() (ui.Element, func() string, func(*uitest.Window)) {
		return func() (ui.Element, func() string, func(*uitest.Window)) {
			v := ui.NewSignal(1)
			return build(v), func() string { return string(rune('0' + v.Peek())) }, func(w *uitest.Window) { uitest.Set(w, v, 2) }
		}
	}
	cases := map[string]struct {
		make  func() (ui.Element, func() string, func(*uitest.Window))
		click string
		key   ui.Key
	}{
		"Tabs": {text(func(v *ui.Signal[string]) ui.Element { return navigation.Tabs("x", opts("a", "b"), v, func() {}) }), "b", 0},
		"VerticalTabs": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.VerticalTabs("x", opts("a", "b"), v, func() {})
		}), "b", 0},
		"DocumentTabs": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.DocumentTabs("x", opts("a", "b"), v, navigation.DocumentTabsOptions{})
		}), "b", 0},
		"Sidebar": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.Sidebar("x", side, v, navigation.SidebarOptions{})
		}), "two", 0},
		"TableOfContents": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.TableOfContents("x", toc, v, navigation.TableOfContentsOptions{})
		}), "two", 0},
		"NavRail":   {text(func(v *ui.Signal[string]) ui.Element { return navigation.NavRail("x", navItems[:2], v) }), "Map", 0},
		"BottomNav": {text(func(v *ui.Signal[string]) ui.Element { return navigation.BottomNav("x", navItems[:2], v) }), "Map", 0},
		"LevelSelect": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.LevelSelect("x", stages, v, navigation.LevelSelectOptions{})
		}), "x", ui.KeyEnd},
		"WorldMap": {text(func(v *ui.Signal[string]) ui.Element {
			return navigation.WorldMap("x", nodes, [][2]string{{"a", "b"}}, v, navigation.WorldMapOptions{})
		}), "x", ui.KeyRight},
		"PageDots":   {number(func(v *ui.Signal[int]) ui.Element { return navigation.PageDots("x", v, 3) }), "x", 0},
		"Pagination": {number(func(v *ui.Signal[int]) ui.Element { return navigation.Pagination("x", v, 3) }), "NEXT", 0},
	}
	// The navigation items are a, b under other names.
	navItems[0].ID, navItems[1].ID = "a", "b"
	defer func() { navItems[0].ID, navItems[1].ID = "home", "map" }()
	ran := 0
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ran++
			for _, user := range []bool{true, false} {
				changes := 0
				var read func() string
				var set func(*uitest.Window)
				tt := open(t, 600, 400, func() {
					var el ui.Element
					el, read, set = tc.make()
					el.OnChange(func() { changes++ })
				})
				before, was := slices.Clone(tt.Image().Pix), read()
				if !user {
					set(tt)
					if changes != 0 || slices.Equal(before, tt.Image().Pix) {
						t.Fatalf("an outside Set: %d changes, repainted %v", changes, !slices.Equal(before, tt.Image().Pix))
					}
					continue
				}
				tt.Click(tc.click)
				if tc.key != 0 {
					tt.Key(0, tc.key)
				}
				if read() == was || changes != 1 {
					t.Fatalf("a user edit gave %q after %d changes", read(), changes)
				}
			}
		})
	}
	if ran == 0 {
		t.Fatal("no cases ran")
	}
}
