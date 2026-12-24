package fx_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// drawn builds every effect that draws in its scope's palette.
var drawn = map[string]func(cue func() int, covered *ui.Signal[bool]){
	"Aurora":     func(func() int, *ui.Signal[bool]) { fx.Aurora(fx.AuroraOptions{}) },
	"Clouds":     func(func() int, *ui.Signal[bool]) { fx.Clouds(fx.CloudsOptions{}) },
	"Confetti":   func(func() int, *ui.Signal[bool]) { fx.Confetti(fx.ConfettiOptions{}) },
	"Fire":       func(func() int, *ui.Signal[bool]) { fx.Fire(fx.FireOptions{}) },
	"Fireflies":  func(func() int, *ui.Signal[bool]) { fx.Fireflies(fx.FirefliesOptions{}) },
	"Lava":       func(func() int, *ui.Signal[bool]) { fx.Lava(fx.LavaOptions{}) },
	"Leaves":     func(func() int, *ui.Signal[bool]) { fx.Leaves(fx.LeavesOptions{}) },
	"Mountains":  func(func() int, *ui.Signal[bool]) { fx.Mountains(fx.MountainsOptions{}) },
	"Ocean":      func(func() int, *ui.Signal[bool]) { fx.Ocean(fx.OceanOptions{}) },
	"Petals":     func(func() int, *ui.Signal[bool]) { fx.Petals(fx.PetalsOptions{}) },
	"Rain":       func(func() int, *ui.Signal[bool]) { fx.Rain(fx.RainOptions{}) },
	"Sky":        func(func() int, *ui.Signal[bool]) { fx.Sky(fx.SkyOptions{}) },
	"Snow":       func(func() int, *ui.Signal[bool]) { fx.Snow(fx.SnowOptions{}) },
	"Sparkle":    func(func() int, *ui.Signal[bool]) { fx.Sparkle(fx.SparkleOptions{}) },
	"Starfield":  func(func() int, *ui.Signal[bool]) { fx.Starfield(fx.StarfieldOptions{}) },
	"SunMoon":    func(func() int, *ui.Signal[bool]) { fx.SunMoon(pixel.Fixed(12), fx.SunMoonOptions{}) },
	"Waterfall":  func(func() int, *ui.Signal[bool]) { fx.Waterfall(fx.WaterfallOptions{}) },
	"Explosion":  func(cue func() int, _ *ui.Signal[bool]) { fx.Explosion(fx.ExplosionOptions{Cue: cue}) },
	"Lightning":  func(cue func() int, _ *ui.Signal[bool]) { fx.Lightning(fx.LightningOptions{Cue: cue}) },
	"Glitch":     func(cue func() int, _ *ui.Signal[bool]) { fx.Glitch(pixel.Fixed(quilt), fx.GlitchOptions{Cue: cue}) },
	"Mosaic":     func(cue func() int, _ *ui.Signal[bool]) { fx.Mosaic(pixel.Fixed(quilt), fx.MosaicOptions{Cue: cue}) },
	"Flash":      func(cue func() int, _ *ui.Signal[bool]) { fx.Flash(fx.FlashOptions{Cue: cue}, bare) },
	"Scanlines":  func(func() int, *ui.Signal[bool]) { fx.Scanlines(fx.ScanlinesOptions{}, bare) },
	"Vignette":   func(func() int, *ui.Signal[bool]) { fx.Vignette(fx.VignetteOptions{}, bare) },
	"Dissolve":   func(_ func() int, on *ui.Signal[bool]) { fx.Dissolve(on, fx.DissolveOptions{}, bare) },
	"FadeDither": func(_ func() int, on *ui.Signal[bool]) { fx.FadeDither(on, fx.FadeDitherOptions{}, bare) },
	"IrisWipe":   func(_ func() int, on *ui.Signal[bool]) { fx.IrisWipe(on, fx.IrisWipeOptions{}, bare) },
	"PaletteCycle": func(func() int, *ui.Signal[bool]) {
		fx.PaletteCycle(pixel.Fixed(portal), []pixel.Slot{pixel.Accent, pixel.Good}, fx.PaletteCycleOptions{})
	},
}

// bare repaints nothing, so a cover must do it itself.
func bare() { ui.Box().Style(s.Size(64, 32)) }

func lit() { solid(32, 16, pixel.Lit) }

func TestEffectsFollowTheirScopesPalette(t *testing.T) {
	for name, build := range drawn {
		// under shows build midway, then under the last palette.
		under := func(first, last *pixel.Palette) (before, after []byte) {
			pal, cue, covered := ui.NewSignal(first), ui.NewSignal(0), ui.NewSignal(false)
			w := view(t, 160, 96, pixel.SpringDay, false, func() {
				pixel.Scope(pixel.Settings{Palette: pal.Get}, func() { build(cue.Get, covered) })
			})
			cue.Set(1)
			uitest.Set(w, covered, true)
			next(w, 12)
			before = w.Image().Pix
			uitest.Set(w, pal, last)
			return before, w.Image().Pix
		}
		day, turned := under(pixel.AutumnDay, pixel.WinterNight)
		_, night := under(pixel.WinterNight, pixel.WinterNight)
		if bytes.Equal(day, turned) || !bytes.Equal(turned, night) {
			t.Errorf("%s kept some of its first palette", name)
		}
	}
}

func TestCuedEffectsAndTransitionsRestAfterwards(t *testing.T) {
	cues := map[string]bool{"Explosion": true, "Lightning": true, "Glitch": true, "Mosaic": true, "Flash": true,
		"Dissolve": true, "FadeDither": true, "IrisWipe": true}
	ran := 0
	for name, build := range drawn {
		if !cues[name] {
			continue
		}
		ran++
		cue, covered := ui.NewSignal(0), ui.NewSignal(false)
		w := view(t, 100, 100, pixel.SpringDay, false, func() { build(cue.Get, covered) })
		rests(t, w, name+" before")
		cue.Set(1)
		uitest.Set(w, covered, true)
		if w.Timers() == 0 {
			t.Errorf("%s asks for no next step", name)
		}
		w.Advance(2 * time.Second)
		rests(t, w, name+" after")
	}
	if ran != len(cues) {
		t.Fatalf("%d of %d effects ran", ran, len(cues))
	}
}

func rests(t *testing.T, w *uitest.Window, when string) {
	t.Helper()
	if w.Timers() != 0 || w.FrameRequested() {
		t.Errorf("%s: %d timers, a frame asked %v", when, w.Timers(), w.FrameRequested())
	}
}

func TestScreenShakeTakesEachJoltInTurn(t *testing.T) {
	w, cue := cued(t, false, 40, 40, func(cue func() int) {
		fx.ScreenShake(fx.ScreenShakeOptions{Cue: cue, Amount: 6}, func() { solid(20, 10, pixel.Info) })
	})
	jolts := [][2]int{{6, -4}, {-6, 4}, {4, 6}, {-6, -4}, {4, 2}, {-2, -4}, {2, 2}, {-2, 0}, {0, 0}}
	run := func(steps int) {
		t.Helper()
		uitest.Set(w, cue, cue.Peek()+1)
		for i, j := range jolts[:steps] {
			if x, y, _, _ := w.Box("content"); x != 6+j[0] || y != 6+j[1] {
				t.Fatalf("jolt %d put the content at %d,%d", i, x, y)
			}
			w.Dots().Keep()
			next(w, 15)
		}
	}
	rests(t, w, "before")
	// A cue midway starts over.
	run(4)
	run(len(jolts))
	rests(t, w, "after")
	run(3)
	w.SetReduceMotion(true)
	w.SetReduceMotion(false)
	w.Frame()
	if x, y, _, _ := w.Box("content"); x != 6 || y != 6 {
		t.Fatalf("a shake spent midway left the content at %d,%d", x, y)
	}
	rests(t, w, "spent")
}

func TestTransitionsTakeEveryBool(t *testing.T) {
	on := ui.NewSignal(false)
	for name, build := range map[string]func(){
		"signal": func() { fx.FadeDither(on, fx.FadeDitherOptions{}, lit) },
		"func":   func() { fx.FadeDither(on.Get, fx.FadeDitherOptions{}, lit) },
		"memo":   func() { fx.FadeDither(ui.NewMemo(on.Get), fx.FadeDitherOptions{}, lit) },
		"plain":  func() { fx.FadeDither(true, fx.FadeDitherOptions{}, lit) },
	} {
		on.Set(false)
		w := view(t, 32, 16, pixel.SpringDay, false, build)
		ink := func() int { return count(dots(w.Image(), pixel.SpringDay, 32, 16), 0, 0, 32, 16, pixel.Ink) }
		if got := ink(); got != 0 != (name == "plain") {
			t.Errorf("%s: %d dots covered at first", name, got)
		}
		uitest.Set(w, on, true)
		w.Advance(time.Second)
		if got := ink(); got != 512 {
			t.Errorf("%s: %d of 512 dots covered", name, got)
		}
	}
}

func TestSunMoonFollowsItsHourAndLabel(t *testing.T) {
	hour := ui.NewSignal(12)
	w := view(t, 160, 96, pixel.SpringDay, true, func() {
		fx.SunMoon(hour.Get, fx.SunMoonOptions{Label: func() string {
			if hour.Get() == 12 {
				return "noon"
			}
			return "later"
		}})
	})
	if a, ok := w.AccessNamed("noon"); !ok || a.Role != ui.RoleImage {
		t.Fatalf("the picture reads as %v, %v", a.Role, ok)
	}
	uitest.Set(w, hour, 18)
	if d := w.Dots(); d.At(15, 63) != pixel.Lit || d.At(85, 10) != pixel.Back || !w.Shows("later") {
		t.Fatal("at 18 the moon must rise low left")
	}
	uitest.MustPanic(t, "fx: SunMoon hour 24 outside 0–23", func() { hour.Set(24) })
	uitest.Set(w, hour, 6)
	if got := w.Dots().At(15, 63); got != pixel.Warn {
		t.Fatalf("the next good hour shows %v", got)
	}
}

func TestSeasonSceneFollowsItsSeasonAndHour(t *testing.T) {
	season, hour := ui.NewSignal(pixel.Spring), ui.NewSignal(10)
	shot := func(w *uitest.Window) []byte { return w.Image().Pix }
	label := func() string { return fmt.Sprintf("season %d", season.Get()) }
	scene := func() { fx.SeasonScene(season.Get, hour.Get, fx.SeasonSceneOptions{Label: label}) }
	w := view(t, 160, 96, pixel.SpringDay, true, scene)
	same := func(when string) {
		t.Helper()
		if !bytes.Equal(shot(w), shot(view(t, 160, 96, pixel.SpringDay, true, scene))) {
			t.Errorf("%s: not the picture of a new scene", when)
		}
	}
	first := shot(w)
	uitest.Set(w, season, pixel.Winter)
	if bytes.Equal(first, shot(w)) {
		t.Fatal("winter looks like spring")
	}
	same("winter")
	if a, ok := w.AccessNamed("season 3"); !ok || a.Role != ui.RoleImage {
		t.Errorf("winter reads as %v, %v", a.Role, ok)
	}
	uitest.Set(w, hour, 22)
	same("night")
	uitest.MustPanic(t, "fx: SeasonScene season 4", func() { season.Set(pixel.Winter + 1) })
	uitest.Set(w, season, pixel.Autumn)
	same("autumn")
	uitest.MustPanic(t, "fx: SeasonScene hour -1 outside 0–23", func() { hour.Set(-1) })
	uitest.Set(w, hour, 5)
	same("dawn")
}

func TestSpritesFollow(t *testing.T) {
	small, twin, big := pixel.MustSprite("gg"), pixel.MustSprite("rr"), pixel.MustSprite("rrr\nrrr")
	for name, tc := range map[string]struct {
		side  int
		build func(sp func() *pixel.Sprite)
	}{
		"Glitch": {3, func(sp func() *pixel.Sprite) { fx.Glitch(sp, fx.GlitchOptions{Scale: 2, Label: "art"}) }},
		"Mosaic": {0, func(sp func() *pixel.Sprite) { fx.Mosaic(sp, fx.MosaicOptions{Scale: 2, Label: "art"}) }},
		"PaletteCycle": {0, func(sp func() *pixel.Sprite) {
			fx.PaletteCycle(sp, []pixel.Slot{pixel.Accent, pixel.Info}, fx.PaletteCycleOptions{Scale: 2, Label: "art"})
		}},
	} {
		art := ui.NewSignal(small)
		w := view(t, 40, 20, pixel.SpringDay, false, func() { tc.build(art.Get) })
		shows := func(sp *pixel.Sprite, ink pixel.Slot) {
			t.Helper()
			_, _, wide, high := w.Box("art")
			if wide != 2*(sp.W+2*tc.side) || high != 2*sp.H || w.Dots().Count(2*tc.side, 0, 2*sp.W, 2*sp.H, ink) != 4*sp.W*sp.H {
				t.Errorf("%s: %d×%d dots do not show %v", name, wide, high, ink)
			}
		}
		shows(small, pixel.Good)
		uitest.Set(w, art, twin)
		shows(twin, pixel.Bad)
		uitest.Set(w, art, big)
		shows(big, pixel.Bad)
		uitest.MustPanic(t, `fx: `+name+` "art" sp returned nil`, func() { art.Set(nil) })
		uitest.Set(w, art, small)
		shows(small, pixel.Good)
	}
}

func TestLabelsMakeImages(t *testing.T) {
	w := view(t, 160, 96, pixel.SpringDay, true, func() {
		fx.Ocean(fx.OceanOptions{Label: "sea", Height: 20})
		fx.Ocean(fx.OceanOptions{Height: 20})
	})
	if a, ok := w.AccessNamed("sea"); !ok || a.Role != ui.RoleImage {
		t.Fatalf("a labeled effect reads as %v, %v", a.Role, ok)
	}
	if all := w.AccessAll(); len(all) != 1 {
		t.Fatalf("an effect without a label is read out: %+v", all)
	}
}

func TestOnlyAmbientEffectsClipToTheirBox(t *testing.T) {
	past := func(build func() ui.Element) int {
		w := view(t, 40, 40, pixel.SpringDay, true, func() { build().Style(s.Width(16)) })
		return 32*40 - w.Dots().Count(8, 0, 32, 40, pixel.Back)
	}
	if n := past(func() ui.Element { return fx.Ocean(fx.OceanOptions{}) }); n != 0 {
		t.Errorf("a narrowed Ocean drew %d dots past its box", n)
	}
	if n := past(func() ui.Element { return fx.Fire(fx.FireOptions{}) }); n == 0 {
		t.Error("a narrowed Fire was cut")
	}
}

func TestFixedInputIsChecked(t *testing.T) {
	var on *ui.Signal[bool]
	band := []pixel.Slot{pixel.Accent, pixel.Good}
	art, bad := pixel.Fixed(quilt), pixel.Slot(pixel.Slots)
	for want, build := range map[string]func(){
		"pixel: Rain Width -1 is negative":  func() { fx.Rain(fx.RainOptions{Width: -1}) },
		"fx: Fire Scale 5 outside 1–4":      func() { fx.Fire(fx.FireOptions{Scale: 5}) },
		"fx: SunMoon requires non-nil hour": func() { fx.SunMoon(nil, fx.SunMoonOptions{}) },
		`fx: SunMoon "sun" requires non-nil hour`: func() {
			fx.SunMoon(nil, fx.SunMoonOptions{Label: pixel.Fixed("sun")})
		},
		"fx: SeasonScene requires non-nil season":                        func() { fx.SeasonScene(nil, pixel.Fixed(1), fx.SeasonSceneOptions{}) },
		"fx: SeasonScene requires non-nil hour":                          func() { fx.SeasonScene(pixel.Fixed(pixel.Spring), nil, fx.SeasonSceneOptions{}) },
		"fx: Dissolve requires non-nil covered":                          func() { fx.Dissolve(on, fx.DissolveOptions{}, lit) },
		"fx: FadeDither requires non-nil covered":                        func() { fx.FadeDither(on, fx.FadeDitherOptions{}, lit) },
		"fx: IrisWipe requires non-nil closed":                           func() { fx.IrisWipe(on, fx.IrisWipeOptions{}, lit) },
		"fx: Dissolve requires non-nil content":                          func() { fx.Dissolve(true, fx.DissolveOptions{}, nil) },
		"fx: FadeDither requires non-nil content":                        func() { fx.FadeDither(true, fx.FadeDitherOptions{}, nil) },
		"fx: IrisWipe requires non-nil content":                          func() { fx.IrisWipe(true, fx.IrisWipeOptions{}, nil) },
		"fx: Flash requires non-nil content":                             func() { fx.Flash(fx.FlashOptions{}, nil) },
		"fx: Scanlines requires non-nil content":                         func() { fx.Scanlines(fx.ScanlinesOptions{}, nil) },
		"fx: Vignette requires non-nil content":                          func() { fx.Vignette(fx.VignetteOptions{}, nil) },
		"fx: ScreenShake requires non-nil content":                       func() { fx.ScreenShake(fx.ScreenShakeOptions{}, nil) },
		"fx: Glitch requires non-nil sp":                                 func() { fx.Glitch(nil, fx.GlitchOptions{}) },
		"fx: Mosaic requires non-nil sp":                                 func() { fx.Mosaic(nil, fx.MosaicOptions{}) },
		`fx: PaletteCycle "door" requires non-nil sp`:                    func() { fx.PaletteCycle(nil, band, fx.PaletteCycleOptions{Label: "door"}) },
		"fx: PaletteCycle invalid fps 16 (4 to 15)":                      func() { fx.PaletteCycle(art, band, fx.PaletteCycleOptions{FPS: 16}) },
		"fx: PaletteCycle invalid band [8 8] (distinct slots, 0 to 15)":  func() { fx.PaletteCycle(art, []pixel.Slot{8, 8}, fx.PaletteCycleOptions{}) },
		"fx: PaletteCycle invalid band [8 16] (distinct slots, 0 to 15)": func() { fx.PaletteCycle(art, []pixel.Slot{8, bad}, fx.PaletteCycleOptions{}) },
		"fx: PaletteCycle invalid slot 16 (0 to 15)":                     func() { fx.PaletteCycle(art, band, fx.PaletteCycleOptions{Slot: bad}) },
		"fx: Glitch invalid slot 16 (0 to 15)":                           func() { fx.Glitch(art, fx.GlitchOptions{Slot: bad}) },
		"fx: Mosaic invalid slot 16 (0 to 15)":                           func() { fx.Mosaic(art, fx.MosaicOptions{Slot: bad}) },
		`fx: Sparkle "shine" invalid slot 16 (0 to 15)`:                  func() { fx.Sparkle(fx.SparkleOptions{Slot: bad, Label: "shine"}) },
		"fx: Dissolve invalid slot 16 (0 to 15)":                         func() { fx.Dissolve(true, fx.DissolveOptions{Slot: bad}, lit) },
		"fx: FadeDither invalid slot 16 (0 to 15)":                       func() { fx.FadeDither(true, fx.FadeDitherOptions{Slot: bad}, lit) },
		"fx: IrisWipe invalid slot 16 (0 to 15)":                         func() { fx.IrisWipe(true, fx.IrisWipeOptions{Slot: bad}, lit) },
		"fx: Flash invalid slot 16 (0 to 15)":                            func() { fx.Flash(fx.FlashOptions{Slot: bad}, lit) },
		"fx: Scanlines invalid slot 16 (0 to 15)":                        func() { fx.Scanlines(fx.ScanlinesOptions{Slot: bad}, lit) },
		"fx: Vignette invalid slot 16 (0 to 15)":                         func() { fx.Vignette(fx.VignetteOptions{Slot: bad}, lit) },
	} {
		uitest.MustPanic(t, want, func() { view(t, 40, 40, pixel.SpringDay, false, build) })
	}
}
