package navigation_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
)

func TestKeysInAVeilsFirstFrameTurnNothing(t *testing.T) {
	nav := []navigation.NavItem{{ID: "a", Icon: icon.Home, Label: "Home"}, {ID: "b", Icon: icon.Star, Label: "Stars"}}
	cases := map[string]struct {
		build func(v *ui.Signal[string])
		key   ui.Key
	}{
		"NavRail":   {func(v *ui.Signal[string]) { navigation.NavRail("Rail", nav, v) }, ui.KeyDown},
		"BottomNav": {func(v *ui.Signal[string]) { navigation.BottomNav("Nav", nav, v) }, ui.KeyRight},
		"TableOfContents": {func(v *ui.Signal[string]) {
			navigation.TableOfContents("Contents", []navigation.TocItem{{ID: "a", Title: "Intro"}, {ID: "b", Title: "Rules"}}, v, navigation.TableOfContentsOptions{})
		}, ui.KeyDown},
		"Sidebar": {func(v *ui.Signal[string]) {
			navigation.Sidebar("Side", []navigation.SidebarSection{{ID: "g", Title: "Game", Items: []navigation.SidebarItem{{ID: "a", Label: "Play"}, {ID: "b", Label: "Load"}}}}, v, navigation.SidebarOptions{})
		}, ui.KeyDown},
		"Tabs": {func(v *ui.Signal[string]) {
			navigation.Tabs("Tabs", []input.Option{{ID: "a", Label: "Items"}, {ID: "b", Label: "Magic"}}, v, func() {})
		}, ui.KeyRight},
		"DocumentTabs": {func(v *ui.Signal[string]) {
			navigation.DocumentTabs("Docs", []input.Option{{ID: "a", Label: "a.txt"}, {ID: "b", Label: "b.txt"}}, v, navigation.DocumentTabsOptions{})
		}, ui.KeyRight},
	}
	for name, tc := range cases {
		for _, veil := range []bool{false, true} {
			v := ui.NewSignal("a")
			tt := open(t, 600, 400, func() { tc.build(v) })
			tt.Key(0, ui.KeyTab)
			tt.Inert.Set(veil)
			tt.Key(0, tc.key)
			if turned := v.Peek() != "a"; turned == veil {
				t.Errorf("%s: veiled %v, the key made %s", name, veil, v.Peek())
			}
		}
	}
}

func TestDeleteInAVeilsFirstFrameClosesNoTab(t *testing.T) {
	for _, veil := range []bool{false, true} {
		v, closed := ui.NewSignal("a.txt"), ""
		tt := open(t, 600, 400, func() {
			navigation.DocumentTabs("Docs", opts("a.txt", "b.txt"), v, navigation.DocumentTabsOptions{OnClose: func(id string) { closed = id }})
		})
		tt.Key(0, ui.KeyTab)
		tt.Inert.Set(veil)
		tt.Key(0, ui.KeyDelete)
		if (closed == "a.txt") == veil {
			t.Errorf("veiled %v, Delete closed %q", veil, closed)
		}
	}
}

func TestDocumentTabFocusFollowsItsTab(t *testing.T) {
	titles := ui.NewSignalFunc(opts("a.txt", "b.txt", "c.txt"), nil)
	sel, closed := ui.NewSignal("b.txt"), ""
	tt := open(t, 600, 300, func() {
		navigation.DocumentTabs("Docs", titles, sel, navigation.DocumentTabsOptions{OnClose: func(id string) { closed = id }})
	})
	tt.Key(0, ui.KeyTab)
	// a.txt closes elsewhere; b.txt keeps its focus.
	titles.Set(titles.Peek()[1:])
	tt.Frame()
	tt.Key(0, ui.KeyDelete)
	if closed != "b.txt" {
		t.Fatalf("Delete after a.txt left closed %q", closed)
	}
}

func TestTwinDocumentTabsPanic(t *testing.T) {
	defer func() {
		if r := fmt.Sprint(recover()); !strings.HasPrefix(r, "navigation: DocumentTabs") {
			t.Fatalf("two a.txt tabs gave %q", r)
		}
	}()
	sel := ui.NewSignal("a")
	open(t, 400, 200, func() {
		navigation.DocumentTabs("Docs", []input.Option{{ID: "a", Label: "a.txt"}, {ID: "b", Label: "a.txt"}}, sel, navigation.DocumentTabsOptions{})
	})
}
