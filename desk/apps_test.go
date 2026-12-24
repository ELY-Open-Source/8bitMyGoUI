package desk_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestAppWindowDragsArrowsAndStaysInside(t *testing.T) {
	x, y, closed, off := ui.NewSignal(10), ui.NewSignal(10), 0, ui.NewSignal(false)
	moved := 0
	tt := view(t, 700, 500, newWorld(), func() {
		ui.Box().Style(style.Width(640), style.Height(400)).Children(func() {
			desk.AppWindow("WIN", x, y, desk.AppWindowOptions{Width: 100, Height: 40, Room: [2]int{320, 200}, OnClose: func() { closed++ }}, func() {}).
				Disabled(off).OnChange(func() { moved++ })
		})
	})
	b := find(t, tt, "WIN")
	// The title bar drags the window by whole dots.
	tt.Press(ui.Point{X: b.X + 20, Y: b.Y + 10}, 0)
	tt.MoveTo(ui.Point{X: b.X + 20 + 41, Y: b.Y + 10 + 20})
	tt.Release(ui.Point{X: b.X + 20 + 41, Y: b.Y + 10 + 20})
	if x.Peek() != 30 || y.Peek() != 20 || moved == 0 {
		t.Fatalf("a 41×20 DIP drag left it at %d, %d", x.Peek(), y.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if x.Peek() != 34 || y.Peek() != 24 {
		t.Fatalf("arrows left it at %d, %d", x.Peek(), y.Peek())
	}
	// It stays in its room, title bar and all.
	for range 100 {
		tt.Key(0, ui.KeyRight)
	}
	if x.Peek() != 320-100-6 {
		t.Fatalf("far right is %d", x.Peek())
	}
	// On the bar, a key sent while turning off fails.
	click(t, tt, "CLOSE")
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("WIN") {
		t.Fatal("Shift+Tab did not reach the title bar")
	}
	set(tt, off, true)
	tt.Key(0, ui.KeyLeft)
	if closed != 1 || x.Peek() != 214 {
		t.Fatalf("closed %d; a disabled window moved to %d", closed, x.Peek())
	}
	// The app's own place shows, and is no user's change.
	at, before := find(t, tt, "WIN"), moved
	set(tt, x, 20)
	if got := find(t, tt, "WIN"); got.X >= at.X || moved != before {
		t.Fatalf("set from outside: %v then %v, %d changes", at, got, moved-before)
	}
}

func TestCalculatorAddsUp(t *testing.T) {
	changed := 0
	tt := view(t, 400, 300, newWorld(), func() { desk.Calculator("Calc").OnChange(func() { changed++ }) })
	tt.Key(0, ui.KeyTab)
	press := func(keys string) {
		for _, r := range keys {
			switch r {
			case '+':
				tt.Key(ui.Shift, ui.KeyEqual)
			case '*':
				tt.Key(ui.Shift, ui.Key8)
			case '-':
				tt.Key(0, ui.KeyMinus)
			case '/':
				tt.Key(0, ui.KeySlash)
			case '=':
				tt.Key(0, ui.KeyEqual)
			case 'C':
				tt.Key(0, ui.KeyC)
			default:
				tt.Key(0, ui.Key0+ui.Key(r-'0'))
			}
		}
	}
	for keys, want := range map[string]string{
		"12+30=": "42", "7/2=": "3.5", "2*3-1=": "5", "100+0=": "100", "1/3=": "0.3333333333", "0-5=": "-5", "5*0=": "0",
		"1/0=": "GAME OVER", "999999*999999=": "999998000001", "9999999*999999=": "GAME OVER", "100000000000+0=": "100000000000",
	} {
		press("C" + keys)
		if _, ok := tt.Find(want); !ok {
			t.Errorf("%s gave %q, want %q", keys, tt.Texts(), want)
		}
	}
	if changed == 0 {
		t.Fatal("no OnChange for the keys")
	}
	// After GAME OVER only C continues.
	press("C1/0=5")
	find(t, tt, "GAME OVER")
	press("C")
	find(t, tt, "0")
	// The pad's keys work by arrows and Enter too.
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnter)
	find(t, tt, "7")
}

func TestNotepadMenus(t *testing.T) {
	note, saved, changed := ui.NewSignal("hi"), 0, 0
	tt := view(t, 600, 400, newWorld(), func() {
		desk.Notepad("Pad", note, desk.NotepadOptions{OnSave: func() { saved++ }}).OnChange(func() { changed++ })
	})
	click(t, tt, "EDIT")
	click(t, tt, "TIME/DATE")
	if note.Peek() != "hi10:30 2026-09-02" || changed != 1 {
		t.Fatalf("TIME/DATE gave %q, %d changes", note.Peek(), changed)
	}
	click(t, tt, "FILE")
	click(t, tt, "SAVE")
	click(t, tt, "FILE")
	click(t, tt, "NEW")
	if saved != 1 || note.Peek() != "" || changed != 2 {
		t.Fatalf("saved %d, note %q, %d changes", saved, note.Peek(), changed)
	}
	shot := append([]byte(nil), tt.Image().Pix...)
	set(tt, note, "from outside")
	if string(shot) == string(tt.Image().Pix) || changed != 2 {
		t.Fatalf("set from outside: %d changes, %q", changed, tt.Texts())
	}
}

func TestRunDialogRunsOrQuits(t *testing.T) {
	wd := newWorld()
	run, ran, quit, changed := ui.NewSignal(""), 0, 0, 0
	tt := view(t, 600, 300, wd, func() {
		desk.RunDialog("Run", run, func(string) { ran++ }, desk.RunDialogOptions{OnCancel: func() { quit++ }}).OnChange(func() { changed++ })
	})
	click(t, tt, "OK")
	if ran != 0 {
		t.Fatal("a blank name ran")
	}
	click(t, tt, "OPEN:")
	log := logged(func() {
		tt.Type("snake")
		tt.Key(0, ui.KeyEnter)
	})
	if ran != 1 || changed == 0 || strings.Contains(log, "snake") || !strings.Contains(log, "runes=5") {
		t.Fatalf("ran %d; log:\n%s", ran, log)
	}
	click(t, tt, "OK")
	tt.Key(0, ui.KeyEscape)
	click(t, tt, "CANCEL")
	click(t, tt, "CLOSE")
	if ran != 2 || quit != 3 {
		t.Fatalf("ran %d, quit %d", ran, quit)
	}
	typed := changed
	shot := append([]byte(nil), tt.Image().Pix...)
	set(tt, run, "from outside")
	if string(shot) == string(tt.Image().Pix) || changed != typed {
		t.Fatalf("set from outside: %d changes, or no new look", changed-typed)
	}
	// Veiled, Enter in the field runs nothing.
	click(t, tt, "OPEN:")
	set(tt, wd.inert, true)
	tt.Key(0, ui.KeyEnter)
	if ran != 2 {
		t.Fatal("a veiled dialog ran")
	}
}

func TestClipboardPanelCopiesAndKeepsFocus(t *testing.T) {
	wd := newWorld()
	clips, copied := ui.NewSignalFunc([]desk.Clip{{ID: "a", Text: "alpha"}, {ID: "b", Text: "beta secret"}}, slices.Equal[[]desk.Clip]), ""
	tt := view(t, 600, 300, wd, func() {
		desk.ClipboardPanel("Clips", clips, desk.ClipboardPanelOptions{OnCopy: func(id string) { copied = id }})
	})
	log := logged(func() { click(t, tt, "beta secret") })
	x, y, w, h := dots(find(t, tt, "beta secret"))
	if copied != "b" || tt.Clipboard() != "beta secret" || strings.Contains(log, "secret") || count(tt.Image(), x, y, w, h, pixel.Good) == 0 {
		t.Fatalf("copied %q, clipboard %q, no COPIED!, or log:\n%s", copied, tt.Clipboard(), log)
	}
	// A new clip on top keeps the focus on beta.
	set(tt, clips, append([]desk.Clip{{ID: "g", Text: "gamma"}}, clips.Peek()...))
	if !tt.Focused("beta secret") {
		t.Fatal("the focus left beta")
	}
	later(tt, 3e9)
	x, y, w, h = dots(find(t, tt, "beta secret"))
	if count(tt.Image(), x, y, w, h, pixel.Good) > 0 {
		t.Fatal("COPIED! outstayed two seconds")
	}
}
