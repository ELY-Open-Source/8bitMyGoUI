package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var retroEntries = []Entry{
	{476, "ShutdownScreen", "关机画面", "desk", "The kindest words a computer ever said.", demoShutdownScreen},
	{477, "BootScreen", "开机自检", "desk", "Memory counts up, POST lines roll by, the logo waits.", demoBootScreen},
	{478, "Screensaver", "屏保", "desk", "A logo bounces round the screen. Any key, click or move wakes it. Watch the corners.", demoScreensaver},
	{479, "Snake", "贪吃蛇", "desk", "Arrows steer, food grows you. The wall is not your friend.", demoSnake},
	{480, "Dock", "程序坞", "desk", "A shelf of apps. The one you point at or focus rises.", demoDock},
	{481, "RunDialog", "运行", "desk", "Type a program's name. OK runs it; CANCEL or Escape walks away.", demoRunDialog},
	{482, "DiskDefrag", "磁盘整理", "desk", "Scattered blocks march into order. Oddly soothing.", demoDiskDefrag},
	{483, "WallpaperPicker", "壁纸选择", "desk", "Dither patterns to dress the desktop.", demoWallpaperPicker},
	{484, "ClipboardPanel", "剪贴板", "desk", "Recent clips. Click one and it is yours to paste again.", demoClipboardPanel},
	{485, "LockScreen", "锁屏", "desk", "The time, the date, and PRESS ANY KEY.", demoLockScreen},
}

func demoShutdownScreen(log func(string)) {
	desk.ShutdownScreen(desk.ShutdownScreenOptions{Width: 300, Height: 120})
}

func demoBootScreen(log func(string)) {
	k := pixel.K()
	boots := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		// A new key is a new screen: REBOOT starts over.
		ui.Box().Children(func() {
			pixel.DynamicOn(boots.Get, func(int) {
				desk.BootScreen("8BIT BIOS V4.51", []string{
					"CPU: PIXEL 8086 AT 4.77 MHZ", "FLOPPY A: 1.44 MB", "KEYBOARD... OK", "BOOTING FROM C:",
				}, desk.BootScreenOptions{Width: 300, Height: 140, OnDone: func() { log("booted") }})
			})
		})
		small("REBOOT", func() {
			boots.Set(boots.Peek() + 1)
			log("rebooting")
		}, nil)
	})
}

func demoScreensaver(log func(string)) {
	saver := ui.NewSignal(false)
	input.Button("START SAVER", func() {
		saver.Set(true)
		log("saver on")
	}, input.ButtonOptions{})
	desk.Screensaver("8BIT", saver, desk.ScreensaverOptions{OnClose: func() { log("woke up") }})
}

func demoSnake(log func(string)) {
	desk.Snake("Snake pit", desk.SnakeOptions{
		OnStart: func() { log("go!") },
		OnOver:  func(score int) { log(fmt.Sprintf("game over at %d", score)) },
	})
}

func demoDock(log func(string)) {
	apps := []desk.DockApp{
		{ID: "files", Name: "FILES", Icon: icon.Folder}, {ID: "mail", Name: "MAIL", Icon: icon.Mail}, {ID: "music", Name: "MUSIC", Icon: icon.Music},
		{ID: "camera", Name: "CAMERA", Icon: icon.Camera}, {ID: "terminal", Name: "TERMINAL", Icon: icon.Terminal}, {ID: "trash", Name: "TRASH", Icon: icon.Trash},
	}
	desk.Dock("Dock", apps, func(id string) { log("launched " + strings.ToUpper(id)) })
}

func demoRunDialog(log func(string)) {
	run := ui.NewSignal("notepad")
	letters := func() int { return len([]rune(run.Peek())) }
	desk.RunDialog("Run", run, func(string) { log(fmt.Sprintf("running a %d-letter program", letters())) },
		desk.RunDialogOptions{OnCancel: func() { log("canceled") }}).
		OnChange(func() { log(fmt.Sprintf("%d letters typed", letters())) })
}

func demoDiskDefrag(log func(string)) {
	k := pixel.K()
	defrag, disks := ui.NewSignal(false), ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		ui.Box().Children(func() {
			pixel.DynamicOn(disks.Get, func(int) {
				desk.DiskDefrag("Drive C:", defrag, desk.DiskDefragOptions{Seed: 7, OnDone: func() {
					defrag.Set(false)
					log("drive in order")
				}})
			})
		})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			label := func() string {
				if defrag.Get() {
					return "PAUSE"
				}
				return "START"
			}
			input.Button(label, func() {
				defrag.Set(!defrag.Peek())
				log(fmt.Sprintf("defrag running %v", defrag.Peek()))
			}, input.ButtonOptions{Size: input.Small})
			small("NEW DISK", func() {
				defrag.Set(false)
				disks.Set(disks.Peek() + 1)
				log("a fresh mess")
			}, nil)
		})
	})
}

func demoWallpaperPicker(log func(string)) {
	k := pixel.K()
	var first desk.Wallpaper
	paper := ui.NewSignal(first)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start)).Children(func() {
		desk.WallpaperPicker("Wallpaper", paper).OnChange(func() { log(fmt.Sprintf("wallpaper %d", paper.Peek())) })
		desk.Desktop("Preview", desk.DesktopOptions{Wallpaper: paper.Get, Width: 120, Height: 90}, func() {})
	})
}

func demoClipboardPanel(log func(string)) {
	var clips []desk.Clip
	for i, text := range []string{"git push origin main", "IT'S NOW SAFE TO TURN OFF", "UP UP DOWN DOWN LEFT RIGHT", "8bitmygoui.workers.dev"} {
		clips = append(clips, desk.Clip{ID: strconv.Itoa(i + 1), Text: text})
	}
	desk.ClipboardPanel("Clipboard", clips, desk.ClipboardPanelOptions{Width: 240, OnCopy: func(id string) { log("copied clip " + id) }})
}

func demoLockScreen(log func(string)) {
	locked := ui.NewSignal(false)
	input.Button("LOCK", func() {
		locked.Set(true)
		log("locked")
	}, input.ButtonOptions{})
	desk.LockScreen("Lock screen", locked, desk.LockScreenOptions{OnClose: func() { log("unlocked") }})
}
