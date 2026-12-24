package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var deskEntries = []Entry{
	{466, "Desktop", "桌面", "desk", "A dithered wallpaper with icons down the left, as desktops had.", demoDesktop},
	{467, "DesktopIcon", "桌面图标", "desk", "Click to choose and it inverts; double-click or Enter opens it.", demoDesktopIcon},
	{468, "Taskbar", "任务栏", "desk", "START, a button for each open window, the tray and the clock.", demoTaskbar},
	{469, "StartMenu", "开始菜单", "desk", "Programs in cascading menus. Arrows walk in and out; Enter runs one.", demoStartMenu},
	{470, "AppWindow", "应用框体", "desk", "Drag a window by its title bar, or focus the bar and use the arrows.", demoAppWindow},
	{471, "Calculator", "计算器", "desk", "It really adds up. Divide by zero for a GAME OVER; C continues.", demoCalculator},
	{472, "Notepad", "记事本", "desk", "A text area under FILE and EDIT. TIME/DATE stamps the moment.", demoNotepad},
	{473, "Minesweeper", "扫雷", "desk", "Open with a click or Enter, flag with a right click or F. The face starts over.", demoMinesweeper},
	{474, "ControlPanel", "控制面板", "desk", "Settings as an icon grid. Arrows choose; Enter opens.", demoControlPanel},
	{475, "TrayIcons", "托盘图标", "desk", "Small icons by the clock. Hover or focus one for its tip.", demoTrayIcons},
}

// icons sit on the demo desktops.
var icons = []struct {
	name string
	sp   *pixel.Sprite
}{{"MY COMPUTER", icon.Gamepad}, {"RECYCLE BIN", icon.Trash}, {"NOTES.TXT", icon.FileText}, {"GAMES", icon.Folder}}

// programs fill the demo START menus.
var programs = []desk.Program{
	{ID: "programs", Name: "PROGRAMS", Icon: icon.Folder, Programs: []desk.Program{
		{ID: "accessories", Name: "ACCESSORIES", Icon: icon.Folder, Programs: []desk.Program{{ID: "notepad", Name: "NOTEPAD", Icon: icon.FileText}, {ID: "calculator", Name: "CALCULATOR", Icon: icon.Grid}}},
		{ID: "games", Name: "GAMES", Icon: icon.Gamepad, Programs: []desk.Program{{ID: "minesweeper", Name: "MINESWEEPER", Icon: icon.Flag}, {ID: "snake", Name: "SNAKE", Icon: icon.Bolt}}},
	}},
	{ID: "documents", Name: "DOCUMENTS", Icon: icon.FileText},
	{ID: "settings", Name: "SETTINGS", Icon: icon.Settings, Programs: []desk.Program{{ID: "control-panel", Name: "CONTROL PANEL", Icon: icon.Settings}, {ID: "wallpaper", Name: "WALLPAPER", Icon: icon.Image}}},
	{ID: "run", Name: "RUN...", Icon: icon.Terminal},
	{ID: "shut-down", Name: "SHUT DOWN", Icon: icon.Power},
}

func demoDesktop(log func(string)) {
	chosen := ui.NewSignal(-1)
	desk.Desktop("Desktop", desk.DesktopOptions{Width: 300, Height: 150}, func() {
		for i, it := range icons {
			desk.DesktopIcon(it.name, it.sp, desk.DesktopIconOptions{
				Chosen: func() bool { return chosen.Get() == i },
				OnClick: func() {
					chosen.Set(i)
					log("chose " + it.name)
				},
				OnOpen: func() { log("opened " + it.name) },
			})
		}
	})
}

func demoDesktopIcon(log func(string)) {
	k := pixel.K()
	chosen := ui.NewSignal(-1)
	ui.Row().Style(style.Gap(k.D(4))).Children(func() {
		for i, it := range icons[:3] {
			desk.DesktopIcon(it.name, it.sp, desk.DesktopIconOptions{
				Chosen: func() bool { return chosen.Get() == i },
				OnClick: func() {
					chosen.Set(i)
					log("chose " + it.name)
				},
				OnOpen: func() { log("opened " + it.name) },
			})
		}
	})
}

// tray sits by the demo taskbars' clocks.
var tray = []desk.TrayIcon{{ID: "wifi", Icon: icon.Wifi, Tip: "ONLINE"}, {ID: "volume", Icon: icon.Volume, Tip: "VOLUME 80%"}, {ID: "battery", Icon: icon.Battery, Tip: "BATTERY 99%"}}

// trayTip is the tip of an ID's tray icon.
func trayTip(id string) string {
	return tray[slices.IndexFunc(tray, func(t desk.TrayIcon) bool { return t.ID == id })].Tip
}

func demoTaskbar(log func(string)) {
	windows := []desk.TaskWindow{{ID: "notepad", Title: "NOTEPAD"}, {ID: "calc", Title: "CALC"}, {ID: "mines", Title: "MINES"}}
	active := ui.NewSignal(windows[0].ID)
	desk.Taskbar("Taskbar", windows, active, desk.TaskbarOptions{
		Programs: pixel.Fixed(programs), Tray: pixel.Fixed(tray),
		OnLaunch: func(path string) { log("launched " + path) },
		OnTray:   func(id string) { log("tray: " + trayTip(id)) },
	}).OnChange(func() {
		// A minimized window leaves none active: -1.
		i := slices.IndexFunc(windows, func(w desk.TaskWindow) bool { return w.ID == active.Peek() })
		log(fmt.Sprintf("active window %d", i))
	})
}

func demoStartMenu(log func(string)) {
	desk.StartMenu("Start", programs, func(path string) { log("launched " + path) })
}

func demoAppWindow(log func(string)) {
	k := pixel.K()
	wx, wy, shut := ui.NewSignal(70), ui.NewSignal(12), ui.NewSignal(false)
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		desk.Desktop("Desktop", desk.DesktopOptions{Wallpaper: pixel.Fixed(desk.Dots), Width: 320, Height: 170}, func() {
			pixel.Show(func() bool { return !shut.Get() }, func() {
				desk.AppWindow("HELLO.TXT", wx, wy, desk.AppWindowOptions{Width: 120, Height: 48, Room: [2]int{320, 170}, OnClose: func() {
					shut.Set(true)
					log("window closed")
				}}, func() {
					pixel.Text("Drag me around!", pixel.TextOptions{})
				}).OnChange(func() { log(fmt.Sprintf("window at %d, %d", wx.Peek(), wy.Peek())) })
			})
		})
		pixel.Show(shut, func() {
			small("REOPEN", func() {
				shut.Set(false)
				log("window reopened")
			}, nil)
		})
	})
}

func demoCalculator(log func(string)) {
	desk.Calculator("Pocket calculator").OnChange(func() { log("key pressed") })
}

func demoNotepad(log func(string)) {
	note := ui.NewSignal("Dear diary,\ntoday I defragged.")
	desk.Notepad("Notepad", note, desk.NotepadOptions{OnSave: func() { log("saved") }}).
		OnChange(func() { log(fmt.Sprintf("%d runes", len([]rune(note.Peek())))) })
}

func demoMinesweeper(log func(string)) {
	desk.Minesweeper("Minesweeper", desk.MinesweeperOptions{
		OnFlag:    func() { log("flag") },
		OnRestart: func() { log("new game") },
		OnEnd: func(won bool) {
			if won {
				log("cleared the field")
			} else {
				log("boom")
			}
		},
	})
}

func demoControlPanel(log func(string)) {
	var applets []desk.Applet
	for _, a := range []struct {
		name string
		sp   *pixel.Sprite
	}{{"DISPLAY", icon.Image}, {"SOUND", icon.Volume}, {"CLOCK", icon.Clock}, {"NETWORK", icon.Wifi},
		{"POWER", icon.Power}, {"USERS", icon.Users}, {"FONTS", icon.FileText}, {"GAMEPAD", icon.Gamepad}} {
		applets = append(applets, desk.Applet{ID: strings.ToLower(a.name), Name: a.name, Icon: a.sp})
	}
	desk.ControlPanel("Control panel", applets, func(id string) { log("opened " + strings.ToUpper(id)) })
}

func demoTrayIcons(log func(string)) {
	desk.TrayIcons("Tray", tray, func(id string) { log("clicked " + trayTip(id)) })
}
