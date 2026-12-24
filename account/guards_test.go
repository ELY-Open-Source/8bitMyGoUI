package account_test

import (
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// offPalette counts pixels of a box no palette color matches.
func offPalette(img *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c, hit := img.RGBAAt(x, y), false
			// PalettePicker shows every palette, so any will do.
			for _, pal := range pixel.Palettes {
				for _, p := range pal.Colors {
					hit = hit || p.R == c.R && p.G == c.G && p.B == c.B
				}
			}
			if !hit {
				n++
			}
		}
	}
	return n
}

func TestPatchNotesReadInChinese(t *testing.T) {
	tt := view(t, 400, 200, uitest.Options{Locale: pixel.Zh}, func() {
		account.PatchNotes("更新", []account.Patch{{Version: "v2", Added: []string{"船"}}}, account.PatchNotesOptions{})
	})
	find(t, tt, "新增: 船")
}

func TestAccountStaysOnThePaletteWhenOff(t *testing.T) {
	sig := ui.NewSignal[int]
	str := ui.NewSignal[string]
	builds := map[string]func() ui.Element{
		"access": func() ui.Element {
			return account.AccessibilityOptions("X", ui.NewSignal(account.Access{Dot: 2}))
		},
		"creator":  func() ui.Element { return account.CharacterCreator("X", ui.NewSignal(account.Look{})) },
		"switcher": func() ui.Element { return account.AccountSwitcher("X", [4]string{"Aria", "", "", ""}, sig(0)) },
		"feedback": func() ui.Element {
			return account.FeedbackForm("X", sig(3), str("hi"), func() {}, account.FeedbackFormOptions{})
		},
		"keys": func() ui.Element {
			return account.KeyBindings("X", ui.NewSignalFunc([]account.Binding{{Action: "Jump", Key: ui.KeyZ}}, nil), account.KeyBindingsOptions{})
		},
		"difficulty": func() ui.Element { return account.DifficultySelect("X", sig(1)) },
		"login": func() ui.Element {
			return account.LoginForm("X", str("a"), str("b"), func() {}, account.LoginFormOptions{})
		},
		"cycler": func() ui.Element {
			return account.OptionCycler("X", []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, str("a"), account.OptionCyclerOptions{})
		},
		"palettes": func() ui.Element { return account.PalettePicker("X", sig(0)) },
		"players":  func() ui.Element { return account.PlayerSelect("X", sig(1), account.PlayerSelectOptions{}) },
		"grid":     func() ui.Element { return account.PasswordGrid("X", str("AB"), account.PasswordGridOptions{}) },
		"sessions": func() ui.Element {
			return account.SessionList("X", []account.Session{{Device: "Phone", Seen: time.Unix(0, 0)}}, func(string) {}, account.SessionListOptions{})
		},
		"mixer":     func() ui.Element { return account.VolumeMixer("X", ui.NewSignal(account.Mix{BGM: 0.5})) },
		"twofactor": func() ui.Element { return account.TwoFactor("X", str("12"), account.TwoFactorOptions{}) },
	}
	ran := 0
	for name, build := range builds {
		for _, inert := range []bool{false, true} {
			tt := view(t, 700, 400, uitest.Options{Inert: inert}, func() {
				el := build()
				if !inert {
					el.Disabled(true)
				}
			})
			ran++
			if n := offPalette(tt.Image(), ui.Rect{W: 700, H: 400}); n != 0 {
				t.Errorf("%s, inert %v: %d pixels off the palette", name, inert, n)
			}
		}
	}
	if ran != 28 {
		t.Fatalf("ran %d of 28 cases", ran)
	}
}

func TestLoginFormLeavesFocusWhenOff(t *testing.T) {
	name, pass, fails := ui.NewSignal("a"), ui.NewSignal("b"), ui.NewSignal(0)
	tt := view(t, 500, 300, uitest.Options{}, func() {
		ui.Column().Children(func() {
			ui.ButtonBase().Label("elsewhere").Style(style.Width(40), style.Height(20))
			account.LoginForm("WELCOME", name, pass, func() {}, account.LoginFormOptions{Failures: fails.Get})
		})
	})
	click(t, tt, "elsewhere")
	// A failure lands in the frame Inert begins.
	tt.Inert.Set(true)
	uitest.Set(tt, fails, 1)
	if tt.Focused("PASSWORD") {
		t.Fatal("an inert form took the focus")
	}
}

func TestOptionCyclerKeysIgnoreThePointer(t *testing.T) {
	sel := ui.NewSignal("a")
	tt := view(t, 400, 200, uitest.Options{}, func() {
		account.OptionCycler("Speed", []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}}, sel, account.OptionCyclerOptions{})
	})
	r := find(t, tt, "Speed")
	tt.MoveTo(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyTab)
	for range 2 {
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
	}
	if sel.Peek() != "b" {
		t.Fatalf("four presses with the pointer on the left gave %s, want b", sel.Peek())
	}
}

func TestKeyBindingsTakeAnyNextKey(t *testing.T) {
	binds := ui.NewSignalFunc([]account.Binding{{Action: "Help", Key: ui.KeyH}}, nil)
	tt := view(t, 400, 200, uitest.Options{}, func() {
		account.KeyBindings("Keys", binds, account.KeyBindingsOptions{})
	})
	click(t, tt, "Keys")
	for _, k := range []ui.Key{ui.KeyF1, ui.KeySlash, ui.KeyPageDown} {
		tt.Key(0, k)
		if binds.Peek()[0].Key != k {
			t.Fatalf("the next key, %v, did not bind: %v", k, binds.Peek()[0].Key)
		}
		tt.Key(0, ui.KeyEnter)
	}
}

func TestTwoFactorTakesASCIIDigitsOnly(t *testing.T) {
	mustPanic(t, "fullwidth digits", func() {
		view(t, 400, 200, uitest.Options{}, func() {
			account.TwoFactor("C", ui.NewSignal("１２"), account.TwoFactorOptions{})
		})
	})
}

func TestTwoFactorBarFollowsAnOddPeriod(t *testing.T) {
	// At 30 s, 1.1 s periods leave 0.8 s.
	code := ui.NewSignal("")
	tt := view(t, 400, 200, uitest.Options{Now: time.Unix(30, 0)}, func() {
		account.TwoFactor("Code", code, account.TwoFactorOptions{Period: 1100 * time.Millisecond})
	})
	x, y, w, _ := dots(find(t, tt, "TIME LEFT"))
	n := count(tt.Image(), x, y+2, w, 1, pixel.Bad)
	if want := (w - 4) * 8 / 11; n < want-1 || n > want+1 {
		t.Fatalf("the bar is %d dots, want %d", n, want)
	}
}

func TestProfileCardWantsMicroStatNames(t *testing.T) {
	mustPanic(t, "a stat named in hanzi", func() {
		view(t, 400, 200, uitest.Options{}, func() {
			account.ProfileCard(account.Profile{Name: "A", Level: 1, Stats: []account.Stat{{Name: "体力", Value: 1, Max: 2}}}, account.ProfileCardOptions{})
		})
	})
}

func TestKeyBindingsBindSpaceAfterEnter(t *testing.T) {
	binds := ui.NewSignalFunc([]account.Binding{{Action: "Jump", Key: ui.KeyZ}}, nil)
	tt := view(t, 400, 200, uitest.Options{}, func() {
		account.KeyBindings("Keys", binds, account.KeyBindingsOptions{})
	})
	click(t, tt, "Keys")
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if binds.Peek()[0].Key != ui.KeySpace {
		t.Fatalf("Enter, then Space bound %v", binds.Peek()[0].Key)
	}
}

func TestTwoFactorTakesTextAndThePasteCommand(t *testing.T) {
	code, sent := ui.NewSignal(""), 0
	tt := view(t, 400, 200, uitest.Options{}, func() {
		account.TwoFactor("Code", code, account.TwoFactorOptions{OnSubmit: func(string) { sent++ }})
	})
	click(t, tt, "Code")
	tt.Type("12")
	// Browsers paste through the command, as cmd/web sends it.
	tt.SetClipboard("a3b4c5d6e7")
	tt.Command("paste")
	if _, ok := tt.TextCaret(); !ok || code.Peek() != "123456" || sent != 1 {
		t.Fatalf("typing and the paste command gave %q, sent %d", code.Peek(), sent)
	}
}

func TestPalettePickerArrowsMoveByRows(t *testing.T) {
	chosen := ui.NewSignal(0)
	tt := view(t, 600, 300, uitest.Options{}, func() {
		account.PalettePicker("Palettes", chosen)
	})
	tt.Key(0, ui.KeyTab)
	got := []int{}
	for _, k := range []ui.Key{ui.KeyDown, ui.KeyRight, ui.KeyUp} {
		tt.Key(0, k)
		tt.Key(0, ui.KeyEnter)
		got = append(got, chosen.Peek())
	}
	if got[0] != 4 || got[1] != 5 || got[2] != 1 {
		t.Fatalf("Down, Right, Up chose %v, want [4 5 1]", got)
	}
}

func TestNegativeCountsPanic(t *testing.T) {
	mustPanic(t, "a width of -1", func() {
		view(t, 400, 200, uitest.Options{}, func() {
			account.OptionCycler("S", []input.Option{{ID: "a", Label: "A"}}, ui.NewSignal("a"), account.OptionCyclerOptions{Width: -1})
		})
	})
	mustPanic(t, "-1 failures", func() {
		view(t, 400, 200, uitest.Options{}, func() {
			account.LoginForm("L", ui.NewSignal(""), ui.NewSignal(""), func() {}, account.LoginFormOptions{Failures: func() int { return -1 }})
		})
	})
}

func TestTwoFactorBarSurvivesALongPeriod(t *testing.T) {
	code := ui.NewSignal("")
	tt := view(t, 400, 200, uitest.Options{Now: time.Unix(30, 0)}, func() {
		account.TwoFactor("Code", code, account.TwoFactorOptions{Period: 4 * 365 * 24 * time.Hour})
	})
	x, y, w, _ := dots(find(t, tt, "TIME LEFT"))
	if n := count(tt.Image(), x, y+2, w, 1, pixel.Good); n < w-5 {
		t.Fatalf("a four-year period 30 s in fills %d of %d dots", n, w-4)
	}
}

func TestProfileCardFillsAtHugeValues(t *testing.T) {
	tt := view(t, 1300, 300, uitest.Options{}, func() {
		account.ProfileCard(account.Profile{Name: "A", Level: 1, Stats: []account.Stat{{Name: "HP", Value: math.MaxInt, Max: math.MaxInt}}}, account.ProfileCardOptions{Width: 600})
	})
	x, y, w, _ := dots(find(t, tt, "HP"))
	v := fmt.Sprintf("%d/%d", math.MaxInt, math.MaxInt)
	inner := w - pixel.MicroWidth("HP") - pixel.MicroWidth(v) - 12
	if n := count(tt.Image(), x, y+4, w, 1, pixel.Good); n != inner {
		t.Fatalf("a full meter of huge numbers fills %d of %d dots", n, inner)
	}
}

func TestProfileCardKeepsLongNamesOffTheBar(t *testing.T) {
	stats := []account.Stat{{Name: "AGILITY", Value: 1, Max: 2}, {Name: "HP", Value: 12500, Max: 12500}}
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.ProfileCard(account.Profile{Name: "A", Level: 1, Stats: stats}, account.ProfileCardOptions{})
	})
	// Both bars start after AGILITY and end before 12500/12500.
	nw, vw := pixel.MicroWidth("AGILITY"), pixel.MicroWidth("12500/12500")
	for _, s := range stats {
		x, y, w, _ := dots(find(t, tt, s.Name))
		inner := w - nw - vw - 12
		img := tt.Image()
		if n := count(img, x, y+4, w, 1, pixel.Good); n != inner*s.Value/s.Max || at(img, x+nw+6, y+4) != pixel.Good {
			t.Errorf("%s fills %d dots, want %d from dot %d", s.Name, n, inner*s.Value/s.Max, nw+6)
		}
	}
	// Frames under 3×3 panic, so a card too narrow fails.
	mustPanic(t, "no room for a bar", func() {
		view(t, 500, 300, uitest.Options{}, func() {
			account.ProfileCard(account.Profile{Name: "A", Level: 1, Stats: stats}, account.ProfileCardOptions{Width: 60})
		})
	})
}

func TestAccountTurnedOffTakesNoEdit(t *testing.T) {
	sel := ui.NewSignal("a")
	binds := ui.NewSignalFunc([]account.Binding{{Action: "Jump", Key: ui.KeyZ}}, nil)
	name, pass, fails := ui.NewSignal("a"), ui.NewSignal("b"), ui.NewSignal(0)
	tt := view(t, 500, 400, uitest.Options{}, func() {
		ui.Column().Children(func() {
			account.OptionCycler("Speed", []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, sel, account.OptionCyclerOptions{}).Disabled(true)
			account.KeyBindings("Keys", binds, account.KeyBindingsOptions{}).Disabled(true)
			account.LoginForm("WELCOME", name, pass, func() {}, account.LoginFormOptions{Failures: fails.Get}).Disabled(true)
		})
	})
	for _, label := range []string{"Speed", "Keys"} {
		r := find(t, tt, label)
		tt.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyQ)
	}
	uitest.Set(tt, fails, 1)
	if sel.Peek() != "a" || binds.Peek()[0].Key != ui.KeyZ || tt.Focused("PASSWORD") {
		t.Fatalf("turned off: %s, %v, focus %v", sel.Peek(), binds.Peek()[0].Key, tt.Focused("PASSWORD"))
	}
}
