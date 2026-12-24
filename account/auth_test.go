package account_test

import (
	"bytes"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view shows build in a window, two pixels a dot.
func view(t *testing.T, w, h float32, o uitest.Options, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, o, build)
}

func click(t *testing.T, tt *uitest.Window, label string) {
	t.Helper()
	tt.Click(label)
}

func find(t *testing.T, tt *uitest.Window, label string) ui.Rect {
	t.Helper()
	return tt.Find(label)
}

// none is a color outside the palette.
const none pixel.Slot = 255

// at is the slot at dot x, y, or none.
func at(img *image.RGBA, x, y int) pixel.Slot {
	c := img.RGBAAt(2*x, 2*y)
	for s, want := range pixel.SpringDay.Colors {
		if c.R == want.R && c.G == want.G && c.B == want.B {
			return pixel.Slot(s)
		}
	}
	return none
}

// count is how many dots in a box hold s.
func count(img *image.RGBA, x, y, w, h int, s pixel.Slot) int {
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if at(img, i, j) == s {
				n++
			}
		}
	}
	return n
}

// dots is a found box in dots.
func dots(r ui.Rect) (x, y, w, h int) {
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

// logged runs fn with the debug log captured.
func logged(fn func()) string {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	fn()
	return buf.String()
}

func TestLoginFormSubmitsAndShakesOnFailure(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		name, pass, fails := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(0)
		sent, changed := 0, 0
		tt := view(t, 500, 300, uitest.Options{Reduce: reduce}, func() {
			account.LoginForm("WELCOME", name, pass, func() { sent++ }, account.LoginFormOptions{Failures: fails.Get}).OnChange(func() { changed++ })
		})
		click(t, tt, "LOGIN")
		if sent != 0 {
			t.Fatal("LOGIN sent an empty form")
		}
		log := logged(func() {
			click(t, tt, "NAME")
			tt.Type("player1")
			click(t, tt, "PASSWORD")
			tt.Type("hunter2")
			tt.Key(0, ui.KeyEnter)
		})
		if sent != 1 || strings.Contains(log, "hunter2") || strings.Contains(log, "player1") {
			t.Fatalf("Enter sent %d; the log must not hold credentials:\n%s", sent, log)
		}
		if changed != 2 {
			t.Fatalf("typing reported %d changes", changed)
		}
		x0, _, _, _ := dots(find(t, tt, "LOGIN"))
		// The caller says no: the password clears, focus comes back.
		click(t, tt, "NAME")
		uitest.Set(tt, fails, 1)
		if pass.Peek() != "" || name.Peek() != "player1" || !tt.HasText("WRONG NAME OR PASSWORD") || !tt.Focused("PASSWORD") {
			t.Fatalf("after a failure: %q %q, %q", name.Peek(), pass.Peek(), tt.Texts())
		}
		x1, _, _, _ := dots(find(t, tt, "LOGIN"))
		if moved := x1 != x0; moved == reduce {
			t.Fatalf("reduce %v: the form moved %v", reduce, moved)
		}
		tt.Advance(time.Second)
		if x2, _, _, _ := dots(find(t, tt, "LOGIN")); x2 != x0 {
			t.Fatalf("the shake did not settle: %d, was %d", x2, x0)
		}
		tt.Type("x")
		if tt.HasText("WRONG NAME OR PASSWORD") {
			t.Fatal("typing kept the warning up")
		}
	}
}

func TestPasswordGridSpellsAndEnds(t *testing.T) {
	pass, ended, changed := ui.NewSignal(""), false, 0
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.PasswordGrid("Grid", pass, account.PasswordGridOptions{Length: 4, OnSubmit: func(string) { ended = true }}).OnChange(func() { changed++ })
	})
	r := find(t, tt, "SYMBOLS")
	cell := func(i int) ui.Point { return ui.Point{X: r.X + float32(22*(i%8)+11), Y: r.Y + float32(22*(i/8)+11)} }
	log := logged(func() {
		for _, i := range []int{9, 20, 18, 19} {
			tt.ClickAt(cell(i))
		}
	})
	if pass.Peek() != "JUST" || changed != 4 || strings.Contains(log, "JUST") {
		t.Fatalf("spelled %q; log:\n%s", pass.Peek(), log)
	}
	tt.ClickAt(cell(0))
	if pass.Peek() != "JUST" || changed != 4 {
		t.Fatal("a full password took another symbol")
	}
	tt.Key(0, ui.KeyBackspace)
	click(t, tt, "BACK")
	if pass.Peek() != "JU" || changed != 6 {
		t.Fatalf("Backspace and BACK left %q", pass.Peek())
	}
	click(t, tt, "END")
	if ended {
		t.Fatal("END worked on a short password")
	}
	tt.ClickAt(cell(18))
	tt.ClickAt(cell(19))
	click(t, tt, "END")
	if !ended {
		t.Fatal("END on a full password did not end")
	}
	for name, p := range map[string]string{"lowercase": "ab", "too long": "ABCDE"} {
		mustPanic(t, name, func() {
			view(t, 500, 300, uitest.Options{}, func() {
				account.PasswordGrid("G", ui.NewSignal(p), account.PasswordGridOptions{Length: 4})
			})
		})
	}
}

func TestTwoFactorTakesDigitsAndPastes(t *testing.T) {
	code, sent, changed := ui.NewSignal(""), 0, 0
	tt := view(t, 500, 300, uitest.Options{Now: time.Unix(60*1000, 0)}, func() {
		account.TwoFactor("Code", code, account.TwoFactorOptions{OnSubmit: func(string) { sent++ }}).OnChange(func() { changed++ })
	})
	click(t, tt, "Code")
	log := logged(func() { tt.Type("42a7") })
	if code.Peek() != "427" || changed != 1 || strings.Contains(log, "427") {
		t.Fatalf("typed %q; log:\n%s", code.Peek(), log)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.SetClipboard("your code: 1-3-5-2-4-6, enjoy")
	tt.Key(ui.Cmd, ui.KeyV)
	// Paste fills the four boxes left, from 1352.
	if code.Peek() != "421352" || sent != 1 {
		t.Fatalf("paste gave %q, sent %d", code.Peek(), sent)
	}
	tt.Type("9")
	if code.Peek() != "421352" || sent != 1 {
		t.Fatalf("a seventh digit went in: %q, %d", code.Peek(), sent)
	}
	// Three seconds left in the period: the bar is Bad.
	tt.Advance(time.Unix(60*1000+27, 0).Sub(tt.Now()))
	x, y, w, _ := dots(find(t, tt, "TIME LEFT"))
	if count(tt.Image(), x, y+2, w, 2, pixel.Bad) == 0 {
		t.Fatal("the bar is not Bad with three seconds left")
	}
	mustPanic(t, "letters in the code", func() {
		view(t, 500, 300, uitest.Options{}, func() {
			account.TwoFactor("C", ui.NewSignal("12a"), account.TwoFactorOptions{})
		})
	})
}

func TestSessionListSignsOut(t *testing.T) {
	out := ""
	list := ui.NewSignalFunc([]account.Session{
		{ID: "l", Device: "Laptop", Seen: uitest.Start, Current: true}, {ID: "p", Device: "Phone", Seen: uitest.Start.Add(-2 * time.Hour)},
	}, nil)
	tt := view(t, 600, 300, uitest.Options{}, func() {
		account.SessionList("Devices", list, func(id string) { out = id }, account.SessionListOptions{})
	})
	find(t, tt, "THIS DEVICE")
	if !tt.HasText("2 H AGO") {
		t.Fatalf("no last-seen time in %q", tt.Texts())
	}
	click(t, tt, "SIGN OUT Phone")
	if out != "p" {
		t.Fatalf("SIGN OUT Phone signed out %q", out)
	}
	uitest.Set(tt, list, []account.Session{{ID: "p", Device: "Tablet", Seen: uitest.Start, Current: true}})
	if tt.Shows("SIGN OUT Phone") || !tt.Shows("SIGN OUT Tablet") || !tt.HasText("THIS DEVICE") {
		t.Fatalf("the new list does not show: %q", tt.Texts())
	}
}

func TestFeedbackFormSendsOnceRated(t *testing.T) {
	rating, words, sent, changed := ui.NewSignal(0), ui.NewSignal(""), false, 0
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.FeedbackForm("Feedback", rating, words, func() { sent = true }, account.FeedbackFormOptions{}).OnChange(func() { changed++ })
	})
	click(t, tt, "MESSAGE")
	tt.Type("more slimes")
	if changed == 0 {
		t.Fatal("typing did not report a change")
	}
	tt.Click("SEND ▶")
	if sent {
		t.Fatal("SEND worked without a rating")
	}
	was := changed
	click(t, tt, "4/5")
	log := logged(func() { click(t, tt, "SEND ▶") })
	if !sent || rating.Peek() == 0 || changed != was+1 || strings.Contains(log, "slimes") {
		t.Fatalf("sent %v at %d stars; log:\n%s", sent, rating.Peek(), log)
	}
}
