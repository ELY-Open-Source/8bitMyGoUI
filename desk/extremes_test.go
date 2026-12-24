package desk_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestBadInputPanics(t *testing.T) {
	big := pixel.MustSprite(strings.Repeat("#", 13))
	bad := desk.Wallpaper(9)
	n := 0
	for name, build := range map[string]func(){
		"paper":      func() { desk.Desktop("D", desk.DesktopOptions{Wallpaper: pixel.Fixed(bad)}, func() {}) },
		"picker":     func() { desk.WallpaperPicker("W", ui.NewSignal(bad)) },
		"no label":   func() { desk.DesktopIcon("", icon.File, desk.DesktopIconOptions{}) },
		"no icon":    func() { desk.DesktopIcon("A", nil, desk.DesktopIconOptions{}) },
		"big icon":   func() { desk.DesktopIcon("A", big, desk.DesktopIconOptions{}) },
		"no applets": func() { desk.ControlPanel("P", []desk.Applet(nil), func(string) {}) },
		"blank applet": func() {
			desk.ControlPanel("P", []desk.Applet{{Icon: icon.File}}, func(string) {})
		},
		"no programs": func() { desk.StartMenu("S", []desk.Program(nil), func(string) {}) },
		"slashed": func() {
			desk.StartMenu("S", []desk.Program{{Name: "A/B", Icon: icon.File}}, func(string) {})
		},
		"twins": func() {
			desk.StartMenu("S", []desk.Program{{Name: "A", Icon: icon.File}, {Name: "A", Icon: icon.File}}, func(string) {})
		},
		"empty submenu": func() {
			desk.StartMenu("S", []desk.Program{{Name: "A", Icon: icon.File, Programs: []desk.Program{}}}, func(string) {})
		},
		"no tip": func() {
			desk.TrayIcons("T", []desk.TrayIcon{{Icon: icon.Wifi}}, func(string) {})
		},
		"active": func() {
			desk.Taskbar("B", []desk.TaskWindow{{ID: "a"}, {ID: "a"}}, ui.NewSignal(""), desk.TaskbarOptions{})
		},
		"no apps":    func() { desk.Dock("D", []desk.DockApp(nil), func(string) {}) },
		"nameless":   func() { desk.Dock("D", []desk.DockApp{{Icon: icon.Mail}}, func(string) {}) },
		"mine field": func() { desk.Minesweeper("M", desk.MinesweeperOptions{Cols: 2, Rows: 2, Mines: 4}) },
		"tiny pit":   func() { desk.Snake("S", desk.SnakeOptions{Cols: 3, Rows: 3}) },
		"small shut": func() { desk.ShutdownScreen(desk.ShutdownScreenOptions{Width: 60, Height: 20}) },
		"no title":   func() { desk.BootScreen("", nil, desk.BootScreenOptions{}) },
		"long post":  func() { desk.BootScreen("B", make([]string, 20), desk.BootScreenOptions{}) },
		"blank clip": func() { desk.ClipboardPanel("C", []desk.Clip{{ID: "a"}}, desk.ClipboardPanelOptions{}) },
		"twin clips": func() {
			desk.ClipboardPanel("C", []desk.Clip{{ID: "a", Text: "a"}, {ID: "b", Text: "a"}}, desk.ClipboardPanelOptions{})
		},
		"no logo": func() {
			desk.Screensaver("", ui.NewSignal(false), desk.ScreensaverOptions{})
		},
	} {
		n++
		mustPanic(t, name, func() { view(t, 600, 300, newWorld(), build) })
	}
	if n != 23 {
		t.Fatalf("%d cases", n)
	}
}

func TestExtremesStayInside(t *testing.T) {
	long := strings.Repeat("W", 60)
	many := make([]desk.TaskWindow, 30)
	for i := range many {
		many[i] = desk.TaskWindow{ID: string(rune('A' + i)), Title: long + string(rune('A'+i))}
	}
	for _, tc := range []struct {
		label string
		build func()
	}{
		{long, func() { desk.DesktopIcon(long, icon.File, desk.DesktopIconOptions{Chosen: pixel.Fixed(true)}) }},
		{"P", func() {
			desk.ControlPanel("P", []desk.Applet{{Name: long, Icon: icon.File}}, func(string) {})
		}},
		{"B", func() {
			desk.Taskbar("B", many, ui.NewSignal("D"), desk.TaskbarOptions{})
		}},
		{"C", func() {
			desk.ClipboardPanel("C", []desk.Clip{{ID: "l", Text: long + long}}, desk.ClipboardPanelOptions{})
		}},
		{long, func() { desk.BootScreen(long, []string{long + long}, desk.BootScreenOptions{}) }},
	} {
		tt := view(t, 1400, 700, newWorld(), tc.build)
		tt.Frame()
		x, y, w, h := dots(find(t, tt, tc.label))
		if n := spill(tt.Image(), x, y, w, h); n > 0 {
			t.Errorf("%.12s spills %d dots", tc.label, n)
		}
	}
}
