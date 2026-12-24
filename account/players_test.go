package account_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestLanguagePickerChooses(t *testing.T) {
	chosen, changed := ui.NewSignal("en"), 0
	tt := view(t, 400, 300, uitest.Options{}, func() {
		account.LanguagePicker("Language", []account.Language{{ID: "en", Name: "English"}, {ID: "de", Name: "Deutsch"}}, chosen, account.LanguagePickerOptions{}).OnChange(func() { changed++ })
	})
	if _, _, w, _ := dots(find(t, tt, "Language")); w != 160 {
		t.Fatalf("the list is %d dots wide, want 160", w)
	}
	click(t, tt, "Deutsch")
	if chosen.Peek() != "de" || changed != 1 {
		t.Fatalf("clicking Deutsch chose %s", chosen.Peek())
	}
}

func TestPalettePickerTilesWearTheirPalettes(t *testing.T) {
	chosen, changed := ui.NewSignal(0), 0
	tt := view(t, 600, 300, uitest.Options{}, func() {
		account.PalettePicker("Palettes", chosen).OnChange(func() { changed++ })
	})
	r := find(t, tt, "Palettes")
	// Tile 3's title bar is Summer Night's own Accent.
	want := pixel.SummerNight.Colors[pixel.Accent]
	if c := tt.Image().RGBAAt(int(r.X)+2*(3*56+12), int(r.Y)+2*7); c.R != want.R || c.G != want.G || c.B != want.B {
		t.Fatalf("Summer Night's tile title is %v, want %v", c, want)
	}
	tt.ClickAt(ui.Point{X: r.X + 2*(3*56+28), Y: r.Y + 2*20})
	x, y, _, _ := dots(r)
	// The chosen tile wears the app's Accent ring.
	if chosen.Peek() != 3 || changed != 1 || at(tt.Image(), x+3*56+28, y) != pixel.Accent {
		t.Fatalf("clicking Summer Night chose %d", chosen.Peek())
	}
}

func TestVolumeMixerFaders(t *testing.T) {
	sig, changed := ui.NewSignal(account.Mix{BGM: 0.5, SE: 0.5, Voice: 0.5}), 0
	tt := view(t, 400, 300, uitest.Options{}, func() {
		account.VolumeMixer("Mix", sig).OnChange(func() { changed++ })
	})
	r := find(t, tt, "SE")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + 2}, 0)
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + 2})
	mix := sig.Peek()
	if mix.SE < 0.9 || mix.BGM != 0.5 || mix.Voice != 0.5 || changed != 1 {
		t.Fatalf("pressing the top of SE gave %+v", mix)
	}
	mustPanic(t, "a level past 1", func() {
		view(t, 400, 300, uitest.Options{}, func() {
			account.VolumeMixer("M", ui.NewSignal(account.Mix{BGM: 2}))
		})
	})
}

func TestDifficultySelectMovesThePointer(t *testing.T) {
	chosen, changed := ui.NewSignal(1), 0
	tt := view(t, 400, 300, uitest.Options{}, func() {
		account.DifficultySelect("Difficulty", chosen).OnChange(func() { changed++ })
	})
	click(t, tt, "Difficulty")
	tt.Key(0, ui.KeyEnd)
	x, y, _, _ := dots(find(t, tt, "Difficulty"))
	img := tt.Image()
	// The pointer is on NIGHTMARE, which is Bad.
	if chosen.Peek() != 3 || changed == 0 || count(img, x, y+3*16, 12, 16, pixel.Accent) == 0 || count(img, x+14, y+3*16, 60, 16, pixel.Bad) == 0 {
		t.Fatalf("End chose %d", chosen.Peek())
	}
}

func TestAccessibilityOptionsSetBoth(t *testing.T) {
	sig, changed := ui.NewSignal(account.Access{Dot: 2}), 0
	tt := view(t, 500, 300, uitest.Options{}, func() {
		account.AccessibilityOptions("Access", sig).OnChange(func() { changed++ })
	})
	click(t, tt, "REDUCE MOTION")
	click(t, tt, "3")
	if a := sig.Peek(); !a.Reduce || a.Dot != 3 || changed != 2 {
		t.Fatalf("after the switch and 3: %+v, %d changes", a, changed)
	}
	mustPanic(t, "a dot of 5", func() {
		view(t, 500, 300, uitest.Options{}, func() {
			account.AccessibilityOptions("A", ui.NewSignal(account.Access{Dot: 5}))
		})
	})
}

func TestAccountSwitcherChoosesSlots(t *testing.T) {
	cur, changed := ui.NewSignal(0), 0
	tt := view(t, 600, 300, uitest.Options{}, func() {
		account.AccountSwitcher("Players", [4]string{"Aria", "", "", ""}, cur).OnChange(func() { changed++ })
	})
	find(t, tt, "P1, Aria, IN USE")
	click(t, tt, "P3, OPEN")
	if cur.Peek() != 2 || changed != 1 {
		t.Fatalf("P3 chose %d", cur.Peek())
	}
	// P3 is green; chosen, its frame is too.
	x, y, _, _ := dots(find(t, tt, "P3, OPEN, IN USE"))
	if at(tt.Image(), x+30, y) != pixel.Good {
		t.Fatal("the chosen card does not wear its player color")
	}
	// Aria's eyes sit 16 dots into her 32-dot face.
	x, y, _, _ = dots(find(t, tt, "P1, Aria"))
	if count(tt.Image(), x+16, y+30, 32, 4, pixel.Ink) == 0 {
		t.Fatal("Aria's face has no eyes")
	}
}

func TestPlayerSelectChooses(t *testing.T) {
	players, changed, chosen := ui.NewSignal(1), 0, 0
	tt := view(t, 400, 300, uitest.Options{}, func() {
		account.PlayerSelect("Players", players, account.PlayerSelectOptions{OnChoose: func() { chosen++ }}).OnChange(func() { changed++ })
	})
	click(t, tt, "Players")
	changed, chosen = 0, 0
	uitest.Set(tt, players, 1)
	tt.Key(0, ui.KeyDown)
	if players.Peek() != 2 || changed != 1 {
		t.Fatalf("Down gave %d players", players.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != 1 || players.Peek() != 2 {
		t.Fatalf("Enter chose %d times", chosen)
	}
	mustPanic(t, "three players", func() {
		view(t, 400, 300, uitest.Options{}, func() {
			account.PlayerSelect("P", ui.NewSignal(3), account.PlayerSelectOptions{})
		})
	})
}

func TestAboutAndPatchNotesRead(t *testing.T) {
	tt := view(t, 500, 400, uitest.Options{}, func() {
		ui.Row().Children(func() {
			account.About("GAME", "1.2", account.AboutOptions{Credits: []account.Credit{{Role: "Art", Name: "Ann"}}})
			account.PatchNotes("Notes", []account.Patch{{Version: "v2", Added: []string{"Boats"}, Fixed: []string{"Rain"}}}, account.PatchNotesOptions{Width: 120})
		})
	})
	for _, l := range []string{"VERSION 1.2", "CREDITS", "Art", "Ann", "ADDED: Boats", "FIXED: Rain"} {
		find(t, tt, l)
	}
	x, y, _, _ := dots(find(t, tt, "ADDED: Boats"))
	if count(tt.Image(), x, y, 30, 12, pixel.Good) == 0 {
		t.Fatal("the ADDED tag is not Good")
	}
	mustPanic(t, "no version", func() {
		view(t, 500, 400, uitest.Options{}, func() { account.About("G", "", account.AboutOptions{}) })
	})
}
