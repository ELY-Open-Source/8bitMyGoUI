package navigation_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
)

func TestOpenMenusGiveFocusBackAfterAVeil(t *testing.T) {
	items := []navigation.MenuItem{{ID: "One", Label: "One"}, {ID: "Two", Label: "Two"}}
	for name, build := range map[string]func(){
		"dropdown": func() { navigation.DropdownMenu("File", items, navigation.DropdownMenuOptions{}) },
		"menubar": func() {
			navigation.MenuBar("Bar", []navigation.Menu{{ID: "e", Title: "Edit", Items: items}}, navigation.MenuBarOptions{})
		},
	} {
		tt := open(t, 600, 400, build)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
		if !tt.HasText("Two") {
			t.Fatalf("%s did not open: %q", name, tt.Texts())
		}
		tt.Inert.Set(true)
		tt.Frame()
		tt.Inert.Set(false)
		tt.Frame()
		// Only focus on the opener lets Down open it again.
		tt.Key(0, ui.KeyDown)
		if !tt.HasText("Two") {
			t.Errorf("%s did not get its focus back after the veil", name)
		}
	}
}
