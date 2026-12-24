package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var screenFxEntries = []Entry{
	{309, "Scanlines", "扫描线", "fx", "Every other row, half shaded. Instant CRT.", demoScanlines},
	{310, "Vignette", "暗角", "fx", "The corners dither into the dark.", demoVignette},
	{311, "ScreenShake", "震屏", "fx", "Something big just landed.", demoScreenShake},
	{312, "Flash", "闪白", "fx", "A step of light, then half a step. Never under Reduce Motion.", demoFlash},
	{313, "FadeDither", "抖动淡出", "fx", "Fades through Bayer levels, never through opacity.", demoFadeDither},
	{314, "IrisWipe", "光圈转场", "fx", "The circle closes on the middle. That's all, folks.", demoIrisWipe},
	{315, "Dissolve", "溶解", "fx", "Dots give up one batch at a time, in shuffled order.", demoDissolve},
	{316, "Mosaic", "马赛克", "fx", "Blocks grow to eight dots, then the picture comes back.", demoMosaic},
	{317, "Glitch", "故障", "fx", "Rows slip and two colors trade places. Blow on the cartridge.", demoGlitch},
	{318, "Sparkle", "闪光", "fx", "Four stars take turns around a shiny thing.", demoSparkle},
	{319, "Explosion", "爆炸", "fx", "Fireball, smoke, debris. Stand back.", demoExplosion},
	{320, "Confetti", "彩纸", "fx", "Bits of every color tumble down. You won!", demoConfetti},
}

// stage is a little world in the palette's season.
func stage() {
	k := pixel.K()
	season := func() pixel.Season { return k.Palette().Get().Season }
	hour := func() int { return hourOf(k.Palette().Get()) }
	fx.SeasonScene(season, hour, fx.SeasonSceneOptions{Width: 128, Height: 72, Label: pixel.Fixed("stage")})
}

func demoScanlines(log func(string)) {
	ui.Column().Style(s.Align(s.Start)).Children(func() {
		fx.Scanlines(fx.ScanlinesOptions{}, func() { stage() })
	})
}

func demoVignette(log func(string)) {
	ui.Column().Style(s.Align(s.Start)).Children(func() {
		fx.Vignette(fx.VignetteOptions{}, func() { stage() })
	})
}

func demoScreenShake(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6)), s.Align(s.Start)).Children(func() {
		fx.ScreenShake(fx.ScreenShakeOptions{Cue: cue.Get}, stage)
		input.Button("SHAKE", func() {
			cue.Set(cue.Peek() + 1)
			log("rumble!")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoFlash(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6)), s.Align(s.Start)).Children(func() {
		fx.Flash(fx.FlashOptions{Cue: cue.Get}, stage)
		input.Button("FLASH", func() {
			cue.Set(cue.Peek() + 1)
			log("flash")
		}, input.ButtonOptions{Size: input.Small})
	})
}

// toggled shows content under a transition, with its toggle.
func toggled(text string, log func(string), effect func(on *ui.Signal[bool], content func())) {
	k := pixel.K()
	on := ui.NewSignal(false)
	ui.Column().Style(s.Gap(k.D(6)), s.Align(s.Start)).Children(func() {
		effect(on, stage)
		input.Toggle(text, on, input.ToggleOptions{Size: input.Small}).OnChange(func() {
			log(fmt.Sprintf("%s %v", text, on.Peek()))
		})
	})
}

func demoFadeDither(log func(string)) {
	toggled("FADE OUT", log, func(on *ui.Signal[bool], content func()) { fx.FadeDither(on, fx.FadeDitherOptions{}, content) })
}

func demoIrisWipe(log func(string)) {
	toggled("CLOSE", log, func(on *ui.Signal[bool], content func()) { fx.IrisWipe(on, fx.IrisWipeOptions{}, content) })
}

func demoDissolve(log func(string)) {
	toggled("DISSOLVE", log, func(on *ui.Signal[bool], content func()) { fx.Dissolve(on, fx.DissolveOptions{}, content) })
}

func demoMosaic(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	picture := ui.NewMemo(func() *pixel.Sprite { return display.Reduce(sunset, 48, 32, k.Palette().Get()) })
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
			fx.Mosaic(picture.Get, fx.MosaicOptions{Cue: cue.Get, Scale: 2, Label: "sunset"})
			fx.Mosaic(pixel.Fixed(slime), fx.MosaicOptions{Cue: cue.Get, Scale: 3, Label: "slime"})
		})
		input.Button("PIXELATE", func() {
			cue.Set(cue.Peek() + 1)
			log("pixelate")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoGlitch(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	picture := ui.NewMemo(func() *pixel.Sprite { return display.Reduce(sunset, 48, 32, k.Palette().Get()) })
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
			fx.Glitch(picture.Get, fx.GlitchOptions{Cue: cue.Get, Scale: 2, Label: "sunset"})
			fx.Glitch(pixel.Fixed(slime), fx.GlitchOptions{Cue: cue.Get, Scale: 3, Label: "slime"})
		})
		input.Button("GLITCH", func() {
			cue.Set(cue.Peek() + 1)
			log("glitch")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoSparkle(log func(string)) {
	k := pixel.K()
	layout.Layers(layout.LayersOptions{}, func() {
		ui.Box().Style(s.Width(k.D(48)), s.Height(k.D(48)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			display.Gem(display.Legendary, display.GemOptions{Scale: 2})
		})
	}, func() { fx.Sparkle(fx.SparkleOptions{Size: 48, Label: "sparkles"}) })
}

func demoExplosion(log func(string)) {
	k := pixel.K()
	boom := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		fx.Explosion(fx.ExplosionOptions{Cue: boom.Get, Label: "blast"})
		input.Button("BOOM", func() {
			boom.Set(boom.Peek() + 1)
			log("boom")
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoConfetti(log func(string)) {
	k := pixel.K()
	layout.Layers(layout.LayersOptions{}, func() {
		ui.Box().Style(s.Width(k.D(140)), s.Height(k.D(64)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			pixel.Text("YOU WIN!", pixel.TextOptions{Scale: 2, Slot: pixel.Accent})
		})
	}, func() { fx.Confetti(fx.ConfettiOptions{Width: 140, Height: 64, Label: "confetti"}) })
}
