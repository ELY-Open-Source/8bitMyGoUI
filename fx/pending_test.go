package fx_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// waited counts the cases that ran.
var waited int

// waits lands v in a pending build, then calls then.
func waits[T any](t *testing.T, name string, v T, build func(a *ui.Async[T]), then func(source *ui.AsyncSource[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		waited++
		open := func(landed bool) (*uitest.Window, *ui.AsyncSource[T]) {
			var source *ui.AsyncSource[T]
			w := view(t, 160, 96, pixel.SpringDay, false, func() {
				var a *ui.Async[T]
				a, source = ui.NewAsyncSource[T]()
				if landed {
					source.Resolve(v)
				}
				build(a)
			})
			return w, source
		}
		blank := view(t, 160, 96, pixel.SpringDay, false, func() {}).Image().Pix
		live, source := open(false)
		want, landed := open(true)
		if !bytes.Equal(live.Image().Pix, blank) {
			t.Error("pending, it draws")
		}
		source.Resolve(v)
		live.Frame()
		want.Frame()
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("landed, it looks unlike one made with the value")
		}
		if then != nil {
			then(source)
			then(landed)
			for _, w := range []*uitest.Window{live, want} {
				w.Frame()
				next(w, 12)
			}
			if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
				t.Error("later, it looks unlike one made with the value")
			}
		}
		if bytes.Equal(want.Image().Pix, blank) {
			t.Fatal("with its value it draws nothing: the test shows nothing")
		}
	})
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	waited = 0
	waits(t, "SunMoon", 12, func(a *ui.Async[int]) { fx.SunMoon(a.Get, fx.SunMoonOptions{}) }, nil)
	waits(t, "SeasonScene's season", pixel.Autumn, func(a *ui.Async[pixel.Season]) {
		fx.SeasonScene(a.Get, pixel.Fixed(10), fx.SeasonSceneOptions{})
	}, nil)
	waits(t, "SeasonScene's hour", 22, func(a *ui.Async[int]) {
		fx.SeasonScene(pixel.Fixed(pixel.Winter), a.Get, fx.SeasonSceneOptions{})
	}, nil)
	for name, build := range map[string]func(sp func() *pixel.Sprite){
		"Glitch": func(sp func() *pixel.Sprite) { fx.Glitch(sp, fx.GlitchOptions{}) },
		"Mosaic": func(sp func() *pixel.Sprite) { fx.Mosaic(sp, fx.MosaicOptions{}) },
		"PaletteCycle": func(sp func() *pixel.Sprite) {
			fx.PaletteCycle(sp, []pixel.Slot{pixel.Accent, pixel.Good}, fx.PaletteCycleOptions{})
		},
	} {
		waits(t, name+"'s sprite", portal, func(a *ui.Async[*pixel.Sprite]) { build(a.Get) }, nil)
	}
	for name, build := range map[string]func(cue func() int){
		"Explosion": func(cue func() int) { fx.Explosion(fx.ExplosionOptions{Cue: cue}) },
		"Lightning": func(cue func() int) { fx.Lightning(fx.LightningOptions{Cue: cue}) },
		"Flash":     func(cue func() int) { fx.Flash(fx.FlashOptions{Cue: cue}, bare) },
		"Glitch":    func(cue func() int) { fx.Glitch(pixel.Fixed(quilt), fx.GlitchOptions{Cue: cue}) },
	} {
		// The first value sets off nothing, the second does.
		waits(t, name+"'s cue", 3, func(a *ui.Async[int]) { build(a.Get) }, func(source *ui.AsyncSource[int]) { source.Resolve(4) })
	}
	for name, build := range map[string]func(on *ui.Async[bool]){
		"Dissolve":   func(on *ui.Async[bool]) { fx.Dissolve(on, fx.DissolveOptions{}, bare) },
		"FadeDither": func(on *ui.Async[bool]) { fx.FadeDither(on, fx.FadeDitherOptions{}, bare) },
		"IrisWipe":   func(on *ui.Async[bool]) { fx.IrisWipe(on, fx.IrisWipeOptions{}, bare) },
	} {
		waits(t, name, true, build, nil)
	}
	for name, build := range drawn {
		cue, covered := ui.NewSignal(0), ui.NewSignal(false)
		waits(t, name+" under a palette", pixel.WinterNight, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, func() { build(cue.Get, covered) })
		}, func(*ui.AsyncSource[*pixel.Palette]) {
			cue.Set(1)
			covered.Set(true)
		})
	}
	if waited == 0 {
		t.Fatal("no case ran")
	}
}
