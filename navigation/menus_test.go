package navigation_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var commands = []navigation.MenuItem{{ID: "FIGHT", Label: "FIGHT"}, {ID: "MAGIC", Label: "MAGIC", Disabled: true}, {ID: "ITEM", Label: "ITEM"}, {ID: "RUN", Label: "RUN"}}

func TestCommandMenuChoosesAndCancels(t *testing.T) {
	chosen, canceled := "", 0
	tt := open(t, 300, 200, func() {
		navigation.CommandMenu("Command", commands, navigation.CommandMenuOptions{OnChoose: func(id string) { chosen = id }, OnCancel: func() { canceled++ }})
	})
	r := tt.Find("Command")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + 8 + 2*16*2 + 8})
	if chosen != "ITEM" {
		t.Fatalf("a click on ITEM chose %q", chosen)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if chosen != "ITEM" {
		t.Fatal("Enter took the disabled MAGIC")
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if chosen != "FIGHT" || canceled != 1 {
		t.Fatalf("Up, Enter chose %q; Escape canceled %d times", chosen, canceled)
	}
}

func TestCommandMenuAutoFocusTakesKeysAtOnce(t *testing.T) {
	for _, auto := range []bool{false, true} {
		chosen := ""
		tt := open(t, 300, 200, func() {
			navigation.CommandMenu("Command", commands, navigation.CommandMenuOptions{AutoFocus: auto, OnChoose: func(id string) { chosen = id }})
		})
		// Only a focused menu hears Enter.
		tt.Key(0, ui.KeyEnter)
		if (chosen == "FIGHT") != auto {
			t.Fatalf("AutoFocus %v: Enter chose %q", auto, chosen)
		}
	}
}

func TestOffMenusTakeNoAutoFocus(t *testing.T) {
	for _, inert := range []bool{false, true} {
		chosen := ""
		tt := uitest.Open(t, 300, 200, uitest.Options{Inert: inert}, func() {
			m := navigation.CommandMenu("Command", commands, navigation.CommandMenuOptions{AutoFocus: true, OnChoose: func(id string) { chosen = id }})
			if !inert {
				m.Disabled(true)
			}
		})
		tt.Key(0, ui.KeyEnter)
		if chosen != "" {
			t.Fatalf("inert %v: an off menu chose %q", inert, chosen)
		}
	}
}

func TestDropdownMenuKeysAndClicks(t *testing.T) {
	chosen, disabled := "", ui.NewSignal(false)
	items := []navigation.MenuItem{{ID: "Save", Label: "Save", Icon: icon.Save, Keys: "CTRL+S"}, {ID: "rule", Separator: true}, {ID: "Load", Label: "Load", Disabled: true}, {ID: "Quit", Label: "Quit"}}
	tt := open(t, 400, 300, func() {
		navigation.DropdownMenu("File", items, navigation.DropdownMenuOptions{OnChoose: func(id string) { chosen = id }}).Disabled(disabled)
	})
	tt.Click("File")
	tt.Find("Quit")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != "Quit" || tt.Shows("Quit") {
		t.Fatalf("Down skipped to %q, or the menu stayed", chosen)
	}
	tt.Key(0, ui.KeyDown)
	tt.Click("Save")
	if chosen != "Save" {
		t.Fatalf("a click chose %q", chosen)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if tt.Shows("Quit") || !tt.Focused("File") {
		t.Fatal("Escape left the menu open or lost the focus")
	}
	uitest.Set(tt, disabled, true)
	if err := tt.Tester.Click("File"); err != nil {
		t.Fatal(err)
	}
	if tt.Shows("Quit") {
		t.Fatal("a disabled dropdown opened")
	}
}

func TestMenusIgnoreDisabledItems(t *testing.T) {
	chosen := ""
	items := ui.NewSignalFunc([]navigation.MenuItem{{ID: "Save", Label: "Save"}, {ID: "Load", Label: "Load", Disabled: true}, {ID: "Quit", Label: "Quit"}}, nil)
	tt := open(t, 400, 300, func() {
		input.Button("before", func() {}, input.ButtonOptions{})
		navigation.DropdownMenu("File", items, navigation.DropdownMenuOptions{OnChoose: func(id string) { chosen = id }})
	})
	tt.Click("File")
	tt.Click("Load")
	// MyGo's menu stays open on a disabled item.
	if chosen != "" || !tt.Shows("Quit") {
		t.Fatalf("a click on a disabled item chose %q or closed", chosen)
	}
	tt.Key(0, ui.KeyEscape)
	// A click on the panel's edge, below the last row.
	tt.Click("File")
	q := tt.Find("Quit")
	tt.ClickAt(ui.Point{X: q.X + q.W/2, Y: q.Y + q.H + 3})
	if tt.Shows("Quit") || !tt.Focused("File") {
		t.Fatal("a click on the panel's edge left the menu or the focus astray")
	}
	tt.Key(0, ui.KeyDown)
	next := slices.Clone(items.Peek())
	next[0].Disabled = true
	uitest.Set(tt, items, next)
	tt.Key(0, ui.KeyEnter)
	if chosen != "" {
		t.Fatalf("Enter took an item disabled while lit: %q", chosen)
	}
}

func TestMenuBarMovesAcrossAndDown(t *testing.T) {
	m, item := "", ""
	menus := []navigation.Menu{
		{ID: "File", Title: "File", Items: []navigation.MenuItem{{ID: "New", Label: "New"}, {ID: "Open", Label: "Open"}}},
		{ID: "Edit", Title: "Edit", Items: []navigation.MenuItem{{ID: "Undo", Label: "Undo"}, {ID: "Redo", Label: "Redo"}}},
	}
	tt := open(t, 500, 300, func() {
		navigation.MenuBar("Menus", menus, navigation.MenuBarOptions{OnChoose: func(a, b string) { m, item = a, b }})
	})
	tt.Click("File")
	tt.Find("Open")
	tt.Key(0, ui.KeyRight)
	if tt.Shows("Open") || !tt.Shows("Redo") {
		t.Fatal("Right did not move to the Edit menu")
	}
	// The pointer rests on File and must not take over.
	tt.Frame()
	if !tt.Shows("Redo") {
		t.Fatal("a resting pointer took the bar back")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Shows("Open") {
		t.Fatal("Left did not move back to File")
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if m != "Edit" || item != "Redo" {
		t.Fatalf("Down, Enter chose menu %q item %q", m, item)
	}
	tt.Click("File")
	e := tt.Find("Edit")
	tt.MoveTo(ui.Point{X: e.X + e.W/2, Y: e.Y + e.H/2})
	if !tt.Shows("Undo") || tt.Shows("New") {
		t.Fatal("moving onto Edit did not open it")
	}
}

func TestContextMenuGivesUpFocusWhenOff(t *testing.T) {
	off := ui.NewSignal(false)
	items := []navigation.MenuItem{{ID: "Inspect", Label: "Inspect"}}
	tt := open(t, 400, 300, func() {
		input.Button("before", func() {}, input.ButtonOptions{})
		area := navigation.ContextMenu("Area", items, navigation.ContextMenuOptions{}, func() {
			ui.Box().Style(style.Width(100), style.Height(60))
		}).Disabled(off)
		pixel.Park(area, off.Get)
		ui.Box().Style(style.Width(4), style.Height(4)).Label("elsewhere")
	})
	tt.Click("before")
	tt.Key(0, ui.KeyTab)
	uitest.Set(tt, off, true)
	if tt.Focused("Area") && !tt.Focused("elsewhere") {
		t.Fatal("a disabled area kept the focus")
	}
	uitest.Set(tt, off, false)
	tt.Frame()
	if !tt.Focused("Area") || tt.Focused("elsewhere") {
		t.Fatal("the focus did not come back")
	}
}

func TestContextMenuOpensAtThePointer(t *testing.T) {
	chosen := ""
	items := []navigation.MenuItem{{ID: "Inspect", Label: "Inspect"}, {ID: "Throw", Label: "Throw"}}
	tt := open(t, 400, 300, func() {
		navigation.ContextMenu("Area", items, navigation.ContextMenuOptions{OnChoose: func(id string) { chosen = id }}, func() {
			ui.Box().Style(style.Width(200), style.Height(100)).Label("Slime")
		})
	})
	tt.Key(0, ui.KeyTab)
	a := tt.Find("Area")
	tt.MoveTo(ui.Point{X: a.X + 120, Y: a.Y + 80})
	tt.Key(0, ui.KeyContextMenu)
	// MyGo opens a keyboard menu at the area's start.
	if it := tt.Find("Inspect"); it.X > a.X+60 || it.Y > a.Y+60 {
		t.Errorf("the menu key opened at %v, away from the area's start", it)
	}
	tt.Key(0, ui.KeyEscape)
	s := tt.Find("Slime")
	if err := tt.RightClick("Slime"); err != nil {
		t.Fatal(err)
	}
	it := tt.Find("Inspect")
	if it.X < s.X+s.W/2-2 || it.Y < s.Y+s.H/2-2 {
		t.Fatalf("the menu opened at %v, away from the pointer", it)
	}
	tt.Click("Throw")
	if chosen != "Throw" {
		t.Fatalf("Throw gave %q", chosen)
	}
}

func TestCommandPaletteFiltersAndRuns(t *testing.T) {
	op, ran := ui.NewSignal(false), ""
	cmds := []navigation.MenuItem{{ID: "save", Label: "Save game"}, {ID: "load", Label: "Load game"}, {ID: "set", Label: "Settings", Disabled: true}, {ID: "quit", Label: "Quit"}}
	tt := open(t, 500, 400, func() {
		navigation.CommandPalette("Commands", cmds, op, navigation.CommandPaletteOptions{OnRun: func(id string) { ran = id }})
	})
	tt.Key(ui.Cmd, ui.KeyK)
	if !op.Peek() {
		t.Fatal("Cmd+K did not open the palette")
	}
	tt.Type("game")
	if tt.Shows("Quit") || !tt.Shows("Load game") {
		t.Fatal("typing did not filter")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if ran != "load" || op.Peek() {
		t.Fatalf("Down, Enter ran %q, open %v", ran, op.Peek())
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Type("set")
	tt.Key(0, ui.KeyEnter)
	if ran != "load" || !op.Peek() {
		t.Fatal("a disabled command ran")
	}
	tt.Key(0, ui.KeyEscape)
	if op.Peek() {
		t.Fatal("Escape did not close the palette")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	uitest.Set(tt, tt.Inert, true)
	tt.Key(ui.Cmd, ui.KeyK)
	if op.Peek() {
		t.Fatal("the palette stayed or opened under Inert")
	}
}
