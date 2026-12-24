package desk_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
)

func TestStartMenuSurvivesShrinkingPrograms(t *testing.T) {
	progs := ui.NewSignalFunc([]desk.Program{{ID: "A", Name: "A", Icon: icon.File}, {ID: "B", Name: "B", Icon: icon.Folder, Programs: []desk.Program{{ID: "C", Name: "C", Icon: icon.File}}}}, nil)
	launched := ""
	tt := view(t, 600, 400, newWorld(), func() {
		desk.StartMenu("Start", progs, func(path string) { launched = path })
	})
	click(t, tt, "Start")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	set(tt, progs, progs.Peek()[:1])
	tt.Key(0, ui.KeyEnter)
	if launched != "A" {
		t.Fatalf("after B left, Enter launched %q", launched)
	}
}

func TestDisabledAppWindowTurnsItsBodyOff(t *testing.T) {
	x, y, pressed := ui.NewSignal(0), ui.NewSignal(0), 0
	tt := view(t, 600, 400, newWorld(), func() {
		desk.AppWindow("WIN", x, y, desk.AppWindowOptions{}, func() {
			input.Button("PRESS", func() { pressed++ }, input.ButtonOptions{})
		}).Disabled(true)
	})
	click(t, tt, "PRESS")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if pressed != 0 || tt.Focused("PRESS") {
		t.Fatalf("a disabled window's body took %d presses", pressed)
	}
}

func TestAppWindowKeepsItsWholeBodyInTheRoom(t *testing.T) {
	x, y := ui.NewSignal(0), ui.NewSignal(190)
	tt := view(t, 700, 500, newWorld(), func() {
		desk.AppWindow("WIN", x, y, desk.AppWindowOptions{Height: 40, Room: [2]int{320, 200}}, func() {})
	})
	_, top, _, _ := dots(find(t, tt, "WIN"))
	if _, wy, _, wh := dots(find(t, tt, "WIN")); wy+wh > 200 || top != y.Peek() {
		t.Fatalf("the window spans %d to %d, past 200", wy, wy+wh)
	}
}

func TestDesktopIsOneTabStop(t *testing.T) {
	tt := view(t, 600, 400, newWorld(), func() {
		desk.Desktop("Desk", desk.DesktopOptions{}, func() {
			desk.DesktopIcon("A", icon.File, desk.DesktopIconOptions{})
			desk.DesktopIcon("B", icon.File, desk.DesktopIconOptions{})
		})
		input.Button("AFTER", func() {}, input.ButtonOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("B") {
		t.Fatal("Down did not move to B")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("AFTER") {
		t.Fatal("Tab stopped on another icon")
	}
}

func TestRowsKeepFocusAsSiblingsGo(t *testing.T) {
	apps := ui.NewSignalFunc([]desk.DockApp{{ID: "A", Name: "A", Icon: icon.File}, {ID: "B", Name: "B", Icon: icon.Mail}, {ID: "C", Name: "C", Icon: icon.Music}}, slices.Equal[[]desk.DockApp])
	tt := view(t, 600, 300, newWorld(), func() { desk.Dock("Dock", apps, func(string) {}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	set(tt, apps, apps.Peek()[1:])
	if !tt.Focused("B") {
		t.Fatal("the dock lost B's focus as A left")
	}
	progs := ui.NewSignalFunc([]desk.Program{{ID: "r", Name: "RUN", Icon: icon.Terminal}}, nil)
	tray := []desk.TrayIcon{{ID: "w", Icon: icon.Wifi, Tip: "ONLINE"}}
	active := ui.NewSignal("")
	tt = view(t, 700, 300, newWorld(), func() {
		desk.Taskbar("Bar", []desk.TaskWindow(nil), active, desk.TaskbarOptions{Programs: progs.Get, Tray: func() []desk.TrayIcon { return tray }})
	})
	click(t, tt, "ONLINE")
	set(tt, progs, nil)
	if !tt.Focused("ONLINE") {
		t.Fatal("the tray lost its focus as START went")
	}
}

func TestScreensaverWakesOnEveryButtonAndTheWheel(t *testing.T) {
	for _, how := range []string{"right", "wheel"} {
		on := ui.NewSignal(true)
		tt := view(t, 600, 400, newWorld(), func() { desk.Screensaver("LOGO", on, desk.ScreensaverOptions{}) })
		if how == "right" {
			tt.RightClickAt(ui.Point{X: 100, Y: 100})
		} else {
			tt.Scroll(ui.Point{X: 100, Y: 100}, 0, 30)
		}
		tt.Frame()
		if on.Peek() {
			t.Errorf("a %s did not wake it", how)
		}
	}
}

func TestStateChangesAreLogged(t *testing.T) {
	run := ui.NewSignal("")
	log := logged(func() {
		tt := view(t, 700, 1600, newWorld(), func() {
			desk.DesktopIcon("ICON", icon.File, desk.DesktopIconOptions{})
			desk.Minesweeper("Mines", desk.MinesweeperOptions{Seed: 1})
			desk.Snake("Snake", desk.SnakeOptions{Seed: 1})
			desk.RunDialog("Run", run, func(string) {}, desk.RunDialogOptions{})
		})
		click(t, tt, "ICON")
		// Past the face, F flags the field's first shut cell.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyF)
		click(t, tt, "Snake")
		click(t, tt, "OPEN:")
		tt.Type("pwd")
	})
	for _, want := range []string{"desktop icon chosen", "minesweeper flag", "snake start", "run dialog typed"} {
		if !strings.Contains(log, want) {
			t.Errorf("no %q in the log:\n%s", want, log)
		}
	}
	if strings.Contains(log, "pwd") {
		t.Error("the log carries what was typed")
	}
}
