package desk_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
)

func TestStartMenuGetsFocusBackAfterAVeil(t *testing.T) {
	wd := newWorld()
	programs := []desk.Program{{ID: "Paint", Name: "Paint", Icon: icon.File}, {ID: "Notes", Name: "Notes", Icon: icon.File}}
	tt := view(t, 400, 300, wd, func() { desk.StartMenu("Start", programs, func(string) {}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if !tt.HasText("Notes") {
		t.Fatalf("the menu did not open: %q", tt.Texts())
	}
	set(tt, wd.inert, true)
	set(tt, wd.inert, false)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if !tt.HasText("Notes") {
		t.Fatal("START did not get its focus back after the veil")
	}
}
