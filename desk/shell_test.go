package desk_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestDesktopFillsColumnsFirst(t *testing.T) {
	tt := view(t, 700, 400, newWorld(), func() {
		desk.Desktop("Desk", desk.DesktopOptions{Height: 140}, func() {
			for _, name := range []string{"A", "B", "C"} {
				desk.DesktopIcon(name, icon.File, desk.DesktopIconOptions{})
			}
		})
	})
	a, b, cc := find(t, tt, "A"), find(t, tt, "B"), find(t, tt, "C")
	// Two icons fill a 140-dot column; the third starts another.
	if b.X != a.X || b.Y <= a.Y || cc.X <= a.X || cc.Y != a.Y {
		t.Fatalf("icons at %v, %v, %v", a, b, cc)
	}
}

func TestDesktopIconChoosesOpensAndInverts(t *testing.T) {
	chosen, clicks, opens, off := ui.NewSignal(false), 0, 0, ui.NewSignal(false)
	tt := view(t, 300, 200, newWorld(), func() {
		desk.DesktopIcon("NOTES", icon.FileText, desk.DesktopIconOptions{Chosen: chosen.Get,
			OnClick: func() { clicks++; chosen.Set(true) }, OnOpen: func() { opens++ }}).Disabled(off)
	})
	x, y, w, h := dots(find(t, tt, "NOTES"))
	if count(tt.Image(), x, y, w, h, pixel.Accent) > 0 {
		t.Fatal("an unchosen icon shows Accent")
	}
	click(t, tt, "NOTES")
	if clicks != 1 || opens != 0 || count(tt.Image(), x, y, w, h, pixel.Accent) == 0 {
		t.Fatalf("one click: %d clicks, %d opens, or it did not invert", clicks, opens)
	}
	// The second quick click is a double click: it opens.
	mid := find(t, tt, "NOTES").Center()
	tt.PressButton(mid, 0, 2)
	tt.ReleaseButton(mid, 0)
	tt.Key(0, ui.KeyEnter)
	if opens != 2 {
		t.Fatalf("double click and Enter opened %d times", opens)
	}
	// A key sent as it turns off still does nothing.
	set(tt, off, true)
	tt.Key(0, ui.KeyEnter)
	if opens != 2 {
		t.Fatal("a disabled icon opened")
	}
}

func TestTaskbarSwitchesMinimizesAndTellsTheTime(t *testing.T) {
	active, launched, trayed, changed := ui.NewSignal("one"), "", "", 0
	progs := []desk.Program{{ID: "g", Name: "GAMES", Icon: icon.Folder, Programs: []desk.Program{{ID: "s", Name: "SNAKE", Icon: icon.Bolt}}}, {ID: "r", Name: "RUN", Icon: icon.Terminal}}
	tt := view(t, 700, 300, newWorld(), func() {
		desk.Taskbar("Bar", []desk.TaskWindow{{ID: "one", Title: "ONE"}, {ID: "two", Title: "TWO"}}, active, desk.TaskbarOptions{
			Programs: func() []desk.Program { return progs },
			Tray:     func() []desk.TrayIcon { return []desk.TrayIcon{{ID: "w", Icon: icon.Wifi, Tip: "ONLINE"}} },
			OnLaunch: func(path string) { launched = path },
			OnTray:   func(id string) { trayed = id },
		}).OnChange(func() { changed++ })
	})
	tt.Frame()
	find(t, tt, "10:30")
	x, y, w, h := dots(find(t, tt, "OPEN WINDOWS"))
	// The second button chooses TWO; pressing it again minimizes.
	tt.ClickAt(ui.Point{X: float32(2 * (x + w*3/4)), Y: float32(2 * (y + h/2))})
	if active.Peek() != "two" || changed != 1 {
		t.Fatalf("active %q after pressing TWO, %d changes", active.Peek(), changed)
	}
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "" || changed != 2 {
		t.Fatalf("pressing the active window left %q", active.Peek())
	}
	shot := append([]byte(nil), tt.Image().Pix...)
	set(tt, active, "one")
	if string(shot) == string(tt.Image().Pix) || changed != 2 {
		t.Fatalf("set from outside: %d changes, or no new look", changed)
	}
	click(t, tt, "ONLINE")
	if trayed != "w" {
		t.Fatalf("tray click gave %q", trayed)
	}
	click(t, tt, "START")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	if launched != "GAMES/SNAKE" {
		t.Fatalf("START, Enter, Enter launched %q", launched)
	}
}

func TestStartMenuCascades(t *testing.T) {
	launched, off := "", ui.NewSignal(false)
	progs := []desk.Program{
		{ID: "PROGRAMS", Name: "PROGRAMS", Icon: icon.Folder, Programs: []desk.Program{
			{ID: "GAMES", Name: "GAMES", Icon: icon.Folder, Programs: []desk.Program{{ID: "SNAKE", Name: "SNAKE", Icon: icon.Bolt}, {ID: "MINES", Name: "MINES", Icon: icon.Flag}}},
			{ID: "NOTEPAD", Name: "NOTEPAD", Icon: icon.FileText},
		}},
		{ID: "HELP", Name: "HELP", Icon: icon.Question},
	}
	tt := view(t, 700, 500, newWorld(), func() {
		desk.StartMenu("Start", progs, func(path string) { launched = path }).Disabled(off)
	})
	click(t, tt, "Start")
	if _, ok := tt.Find("PROGRAMS"); !ok {
		t.Fatal("START did not open")
	}
	// Right goes in, Left comes back out, Enter runs.
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if _, ok := tt.Find("MINES"); !ok {
		t.Fatalf("two Rights did not reach GAMES: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if launched != "PROGRAMS/NOTEPAD" {
		t.Fatalf("launched %q", launched)
	}
	if _, ok := tt.Find("PROGRAMS"); ok {
		t.Fatal("the menu stayed open after a launch")
	}
	// Clicks: a submenu opens, a program runs.
	click(t, tt, "Start")
	click(t, tt, "PROGRAMS")
	click(t, tt, "GAMES")
	click(t, tt, "MINES")
	if launched != "PROGRAMS/GAMES/MINES" {
		t.Fatalf("clicks launched %q", launched)
	}
	// Turned off while open, it closes.
	click(t, tt, "Start")
	set(tt, off, true)
	tt.Frame()
	if _, ok := tt.Find("PROGRAMS"); ok {
		t.Fatal("a START turned off stayed open")
	}
	click(t, tt, "Start")
	if _, ok := tt.Find("PROGRAMS"); ok {
		t.Fatal("a disabled START opened")
	}
}

func TestStartMenuOpensSubmenusUnderThePointer(t *testing.T) {
	progs := []desk.Program{{ID: "TOOLS", Name: "TOOLS", Icon: icon.Folder, Programs: []desk.Program{{ID: "HAMMER", Name: "HAMMER", Icon: icon.Sword}}}, {ID: "QUIT", Name: "QUIT", Icon: icon.Power}}
	tt := view(t, 700, 500, newWorld(), func() { desk.StartMenu("Start", progs, func(string) {}) })
	click(t, tt, "Start")
	tt.Key(0, ui.KeyDown)
	r := find(t, tt, "TOOLS")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if _, ok := tt.Find("HAMMER"); !ok {
		t.Fatalf("pointing at TOOLS did not open it: %q", tt.Texts())
	}
}

func TestTrayIconsAreOneTabStop(t *testing.T) {
	clicked := ""
	tt := view(t, 400, 200, newWorld(), func() {
		desk.TrayIcons("Tray", []desk.TrayIcon{{ID: "w", Icon: icon.Wifi, Tip: "ONLINE"}, {ID: "v", Icon: icon.Volume, Tip: "LOUD"}}, func(id string) { clicked = id })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if clicked != "v" || !tt.Focused("LOUD") {
		t.Fatalf("Tab, Right, Enter clicked %q", clicked)
	}
	// Focused, the tip shows in a bubble too.
	if n := strings.Count(strings.Join(tt.Texts(), "|"), "LOUD"); n < 2 {
		t.Fatalf("LOUD shows %d times: %q", n, tt.Texts())
	}
}

func TestDockRaisesAndLaunches(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		launched := ""
		tt := view(t, 400, 200, wd, func() {
			desk.Dock("Dock", []desk.DockApp{{ID: "m", Name: "MAIL", Icon: icon.Mail}, {ID: "u", Name: "MUSIC", Icon: icon.Music}}, func(id string) { launched = id })
		})
		x, y, _, _ := dots(find(t, tt, "MAIL"))
		top := func() int {
			for j := y; j < y+40; j++ {
				if count(tt.Image(), x, j, 30, 1, pixel.Ink) > 0 {
					return j - y
				}
			}
			return -1
		}
		rest := top()
		tt.Key(0, ui.KeyTab)
		first := top()
		later(tt, time.Second)
		up := top()
		// Focused, it rises eight dots: stepping, or at once reduced.
		if up != rest-8 || reduce != (first == up) {
			t.Errorf("reduce %v: rest %d, first %d, risen %d", reduce, rest, first, up)
		}
		tt.Key(0, ui.KeyEnter)
		if launched != "m" {
			t.Errorf("Enter launched %q", launched)
		}
	}
}

func TestControlPanelOpensByKeysAndClicks(t *testing.T) {
	opened := ""
	applets := []desk.Applet{{ID: "s", Name: "SOUND", Icon: icon.Volume}, {ID: "c", Name: "CLOCK", Icon: icon.Clock}, {ID: "p", Name: "POWER", Icon: icon.Power}}
	tt := view(t, 500, 200, newWorld(), func() {
		desk.ControlPanel("Panel", applets, func(id string) { opened = id })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if opened != "p" {
		t.Fatalf("End, Enter opened %q", opened)
	}
	r := find(t, tt, "Panel")
	tt.ClickAt(ui.Point{X: r.X + 2*33, Y: r.Y + 2*20})
	if opened != "s" {
		t.Fatalf("a click on SOUND opened %q", opened)
	}
}

func TestWallpaperPickerChooses(t *testing.T) {
	paper, changed := ui.NewSignal(desk.Checks), 0
	tt := view(t, 500, 300, newWorld(), func() {
		desk.WallpaperPicker("Paper", paper).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if paper.Peek() != desk.Dots || changed != 1 {
		t.Fatalf("Down, Enter chose %d, %d changes", paper.Peek(), changed)
	}
	find(t, tt, "DOTS")
	shot := append([]byte(nil), tt.Image().Pix...)
	set(tt, paper, desk.Waves)
	if string(shot) == string(tt.Image().Pix) || changed != 1 {
		t.Fatalf("set from outside: %d changes, or no new look", changed)
	}
}

func TestStartMenuHoldsStillAsSubmenusOpen(t *testing.T) {
	progs := []desk.Program{
		{ID: "TOOLS", Name: "TOOLS", Icon: icon.Folder, Programs: []desk.Program{{ID: "SAW", Name: "SAW", Icon: icon.Sword}, {ID: "AXE", Name: "AXE", Icon: icon.Sword}, {ID: "HOE", Name: "HOE", Icon: icon.Leaf}}},
		{ID: "QUIT", Name: "QUIT", Icon: icon.Power},
	}
	for _, low := range []bool{false, true} {
		launched := ""
		tt := view(t, 700, 500, newWorld(), func() {
			// Low on the window, the menu opens upward.
			ui.Box().Style(style.Height(map[bool]float32{false: 0, true: 420}[low]))
			desk.StartMenu("Start", progs, func(path string) { launched = path })
		})
		click(t, tt, "Start")
		before := find(t, tt, "TOOLS")
		click(t, tt, "TOOLS")
		if after := find(t, tt, "TOOLS"); after != before {
			t.Errorf("low %v: TOOLS moved from %v to %v", low, before, after)
		}
		click(t, tt, "AXE")
		if launched != "TOOLS/AXE" {
			t.Errorf("low %v: launched %q", low, launched)
		}
	}
}
