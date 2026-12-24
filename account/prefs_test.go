package account_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSettingsListSetsRowsUnderTitles(t *testing.T) {
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.SettingsList("Settings", []account.SettingsSection{
			{Title: "AUDIO", Settings: []account.Setting{{Label: "Music", Control: func() {
				ui.ButtonBase().Label("toggle").Style(style.Width(20), style.Height(20))
			}}}},
		}, account.SettingsListOptions{})
	})
	// The row label only shows; the control carries the name.
	title, ctl := find(t, tt, "AUDIO"), find(t, tt, "toggle")
	if named := tt.Shows("Music"); named || !(title.Y+title.H <= ctl.Y && ctl.X > 100) {
		t.Fatalf("title %v, control %v, label named %v", title, ctl, named)
	}
}

func TestOptionCyclerWrapsBothWays(t *testing.T) {
	sel, changed := ui.NewSignal("s"), 0
	opts := []input.Option{{ID: "s", Label: "SLOW"}, {ID: "n", Label: "NORMAL"}, {ID: "f", Label: "FAST"}}
	tt := view(t, 400, 200, uitest.Options{}, func() {
		account.OptionCycler("Speed", opts, sel, account.OptionCyclerOptions{}).OnChange(func() { changed++ })
	})
	r := find(t, tt, "Speed")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + r.H/2})
	if sel.Peek() != "f" || changed != 1 {
		t.Fatalf("a click on the left half from 0 gave %s", sel.Peek())
	}
	tt.Key(0, ui.KeyRight)
	if sel.Peek() != "s" {
		t.Fatalf("Right from the last gave %s", sel.Peek())
	}
	tt.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyLeft)
	if sel.Peek() != "s" || changed != 4 {
		t.Fatalf("right half then Left gave %s", sel.Peek())
	}
	mustPanic(t, "a choice past the options", func() {
		view(t, 400, 200, uitest.Options{}, func() {
			account.OptionCycler("S", opts, ui.NewSignal("x"), account.OptionCyclerOptions{})
		})
	})
}

func TestKeyBindingsRebindAndMarkConflicts(t *testing.T) {
	binds := ui.NewSignalFunc([]account.Binding{{ID: "j", Action: "Jump", Key: ui.KeySpace}, {ID: "a", Action: "Attack", Key: ui.KeyZ}, {ID: "d", Action: "Dash", Key: ui.KeyX}}, nil)
	changed := 0
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.KeyBindings("Keys", binds, account.KeyBindingsOptions{}).OnChange(func() { changed++ })
	})
	key := func(row int) ui.Key { return binds.Peek()[row].Key }
	r := find(t, tt, "Keys")
	x, y, w, _ := dots(r)
	rh := pixel.LineHeight + 4
	bad := func(row int) int { return count(tt.Image(), x+w-40, y+row*rh, 40, rh, pixel.Bad) }
	if bad(1) != 0 || bad(2) != 0 {
		t.Fatal("no conflict yet, but a key is Bad")
	}
	// Click Dash, press Z: Z is Attack's too.
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + float32(2*2*rh+rh)})
	tt.Key(0, ui.KeyZ)
	if key(2) != ui.KeyZ || changed != 1 || bad(1) == 0 || bad(2) == 0 {
		t.Fatalf("Dash on Z: %v, conflict marks %d %d", key(2), bad(1), bad(2))
	}
	// Waiting, an arrow binds; Escape gives up.
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyLeft)
	if key(1) != ui.KeyLeft {
		t.Fatalf("Up, Enter, Left bound %v", key(1))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyQ)
	if key(1) != ui.KeyLeft || changed != 2 {
		t.Fatal("Escape did not give up the rebind")
	}
	mustPanic(t, "a key without a cap", func() {
		view(t, 500, 300, uitest.Options{}, func() {
			account.KeyBindings("K", ui.NewSignalFunc([]account.Binding{{Action: "Help", Key: ui.KeyEscape}}, nil), account.KeyBindingsOptions{})
		})
	})
}

func TestControllerMapPaintsButtonsAndLabels(t *testing.T) {
	tt := view(t, 700, 300, uitest.Options{}, func() {
		account.ControllerMap("Pad", map[account.PadButton]string{account.ButtonA: "JUMP"}, account.ControllerMapOptions{})
	})
	x, y, _, _ := dots(find(t, tt, "Pad"))
	img := tt.Image()
	if at(img, x+70+130, y+45) != pixel.Bad || at(img, x+70+120, y+55) != pixel.Warn || count(img, x+236, y+46, 40, 12, pixel.Ink) == 0 {
		t.Fatal("A is not red, B not gold, or JUMP is missing")
	}
	mustPanic(t, "an unknown button", func() {
		view(t, 700, 300, uitest.Options{}, func() {
			account.ControllerMap("P", map[account.PadButton]string{99: "?"}, account.ControllerMapOptions{})
		})
	})
}

func TestProfileCardShowsStats(t *testing.T) {
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.ProfileCard(account.Profile{Name: "Aria", Title: "Slayer", Level: 12, Stats: []account.Stat{{Name: "HP", Value: 10, Max: 40}}}, account.ProfileCardOptions{})
	})
	find(t, tt, "Slayer")
	find(t, tt, "LV 12")
	x, y, w, _ := dots(find(t, tt, "HP"))
	// The bar sits between the name and value columns.
	nw, vw := pixel.MicroWidth("HP"), pixel.MicroWidth("10/40")
	inner := w - nw - vw - 12
	if n := count(tt.Image(), x+nw+6, y+4, inner, 1, pixel.Good); n < inner/4-1 || n > inner/4+1 {
		t.Fatalf("HP 10/40 fills %d of %d dots", n, inner)
	}
	mustPanic(t, "a stat past its most", func() {
		view(t, 500, 300, uitest.Options{}, func() {
			account.ProfileCard(account.Profile{Name: "A", Level: 1, Stats: []account.Stat{{Name: "HP", Value: 5, Max: 4}}}, account.ProfileCardOptions{})
		})
	})
}

func TestCharacterCreatorCyclesTheAvatar(t *testing.T) {
	look, changed := ui.NewSignal(account.Look{}), 0
	tt := view(t, 600, 300, uitest.Options{}, func() {
		account.CharacterCreator("Hero", look).OnChange(func() { changed++ })
	})
	find(t, tt, "SPIKY, DOTS, TUNIC, DARK, DARK")
	r := find(t, tt, "HAIR COLOR")
	tt.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	tt.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	img := tt.Image()
	pic := find(t, tt, "SPIKY, DOTS, TUNIC, RED, DARK")
	x, y, _, _ := dots(pic)
	// Spiky hair at row 2, column 5, scale 3.
	if look.Peek().HairColor != 2 || changed != 2 || at(img, x+4+3*5, y+4+3*2) != pixel.Bad {
		t.Fatalf("hair color %d, hair dot %v", look.Peek().HairColor, at(tt.Image(), x+4+3*5, y+4+3*2))
	}
}

func TestAccountShowsWhatTheAppSets(t *testing.T) {
	access, look := ui.NewSignal(account.Access{Dot: 2}), ui.NewSignal(account.Look{})
	mix := ui.NewSignal(account.Mix{})
	sw, level, pal, count, stars := ui.NewSignal(1), ui.NewSignal(1), ui.NewSignal(1), ui.NewSignal(1), ui.NewSignal(1)
	words, name, code, grid, pick := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("a")
	binds := ui.NewSignalFunc([]account.Binding{{ID: "j", Action: "Jump", Key: ui.KeyZ}}, nil)
	two := []input.Option{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}
	changed, ran := 0, 0
	lang := ui.NewSignal("a")
	for _, tc := range []struct {
		name  string
		build func() ui.Element
		set   func()
	}{
		{"access", func() ui.Element { return account.AccessibilityOptions("X", access) }, func() { access.Set(account.Access{Reduce: true, Dot: 3}) }},
		{"creator", func() ui.Element { return account.CharacterCreator("X", look) }, func() { look.Set(account.Look{Hair: 1}) }},
		{"switcher", func() ui.Element { return account.AccountSwitcher("X", [4]string{}, sw) }, func() { sw.Set(2) }},
		{"difficulty", func() ui.Element { return account.DifficultySelect("X", level) }, func() { level.Set(3) }},
		{"palettes", func() ui.Element { return account.PalettePicker("X", pal) }, func() { pal.Set(5) }},
		{"players", func() ui.Element { return account.PlayerSelect("X", count, account.PlayerSelectOptions{}) }, func() { count.Set(2) }},
		{"mixer", func() ui.Element { return account.VolumeMixer("X", mix) }, func() { mix.Set(account.Mix{SE: 1}) }},
		{"feedback", func() ui.Element {
			return account.FeedbackForm("X", stars, words, func() {}, account.FeedbackFormOptions{})
		}, func() { stars.Set(4); words.Set("hi") }},
		{"login", func() ui.Element { return account.LoginForm("X", name, name, func() {}, account.LoginFormOptions{}) }, func() { name.Set("me") }},
		{"cycler", func() ui.Element { return account.OptionCycler("X", two, pick, account.OptionCyclerOptions{}) }, func() { pick.Set("b") }},
		{"language", func() ui.Element {
			return account.LanguagePicker("X", []account.Language{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}, lang, account.LanguagePickerOptions{})
		}, func() { lang.Set("b") }},
		{"keys", func() ui.Element { return account.KeyBindings("X", binds, account.KeyBindingsOptions{}) }, func() { binds.Set([]account.Binding{{ID: "j", Action: "Jump", Key: ui.KeyQ}}) }},
		{"grid", func() ui.Element { return account.PasswordGrid("X", grid, account.PasswordGridOptions{}) }, func() { grid.Set("AB") }},
		{"twofactor", func() ui.Element { return account.TwoFactor("X", code, account.TwoFactorOptions{}) }, func() { code.Set("12") }},
	} {
		tt := view(t, 700, 400, uitest.Options{}, func() { tc.build().OnChange(func() { changed++ }) })
		was := bytes.Clone(tt.Image().Pix)
		tc.set()
		tt.Frame()
		ran++
		if bytes.Equal(was, tt.Image().Pix) {
			t.Errorf("%s did not show the new value", tc.name)
		}
	}
	if ran != 14 || changed != 0 {
		t.Fatalf("ran %d of 14 cases, %d changes from the app's own Set", ran, changed)
	}
}
