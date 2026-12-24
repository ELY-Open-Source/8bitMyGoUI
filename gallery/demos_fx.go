package gallery

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var fxEntries = []Entry{
	{291, "PaletteCycle", "调色板循环", "fx", "Four slots take turns, so the rings seem to flow.", demoPaletteCycle},
	{292, "Sky", "天空", "fx", "Blue by day; by night, stars that blink.", demoSky},
	{293, "SunMoon", "日月", "fx", "Up at six, down at six. The moon takes the night shift.", demoSunMoon},
	{294, "Clouds", "云", "fx", "Far clouds dawdle, near clouds hurry.", demoClouds},
	{295, "Starfield", "星空", "fx", "Three layers of stars rush past. Hyperspace at 12 fps.", demoStarfield},
	{296, "Rain", "雨", "fx", "Slanted streaks, each landing with a tiny splash.", demoRain},
	{297, "Snow", "雪", "fx", "Flakes sway down; near ones are big and quick.", demoSnow},
	{298, "Petals", "樱花瓣", "fx", "Petals ride the breeze, turning as they fall.", demoPetals},
	{299, "Leaves", "落叶", "fx", "Leaves swing side to side on the way down.", demoLeaves},
	{300, "Fireflies", "萤火虫", "fx", "Little lights wander, glow, and rest.", demoFireflies},
	{301, "Waterfall", "瀑布", "fx", "Four slots cycling down make the water fall.", demoWaterfallFx},
	{302, "Ocean", "海浪", "fx", "Wave bands roll in by cycling, with glints on top.", demoOcean},
	{303, "Fire", "火焰", "fx", "Three flicker frames, heat rising through them.", demoFire},
	{304, "Lava", "熔岩", "fx", "Hot bands flow; bubbles swell and pop. Do not touch.", demoLava},
	{305, "Aurora", "极光", "fx", "Curtains of light, their colors sliding sideways.", demoAurora},
	{306, "Lightning", "闪电", "fx", "A flash, then a forked bolt. No two strikes alike.", demoLightning},
	{307, "Mountains", "山脉", "fx", "Three ridges scroll at three speeds. Parallax!", demoMountains},
	{308, "SeasonScene", "四季场景", "fx", "Pick a season and an hour; the world repaints itself.", demoSeasonScene},
}

// hourOf suits p: morning by day, late evening by night.
func hourOf(p *pixel.Palette) int {
	if p.Night {
		return 21
	}
	return 10
}

// paletteOf is the settings in force with season's palette.
func paletteOf(night func() bool) pixel.Settings {
	k := pixel.K()
	return pixel.Settings{Palette: func() *pixel.Palette { return pixel.Find(k.Palette().Get().Season, night()) }}
}

// over stacks an effect on a same-sized sky.
func over(w, h int, effect func()) {
	layout.Layers(layout.LayersOptions{}, func() { fx.Sky(fx.SkyOptions{Width: w, Height: h}) }, effect)
}

// portalBand rings the portal, outside in.
var portalBand = []pixel.Slot{pixel.Accent, pixel.AccentLit, pixel.Magic, pixel.Info}

var portal = pixel.SpriteOf(15, 15, func(x, y int) (pixel.Slot, bool) {
	d := math.Hypot(float64(x-7), float64(y-7))
	return portalBand[int(d)%len(portalBand)], d < 7.5
})

func demoPaletteCycle(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		fx.PaletteCycle(pixel.Fixed(portal), portalBand, fx.PaletteCycleOptions{Scale: 3, Label: "portal"})
		fx.PaletteCycle(pixel.Fixed(portal), portalBand, fx.PaletteCycleOptions{Scale: 2, FPS: 4, Label: "slow portal"})
	})
}

func demoSky(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		for _, night := range []bool{false, true} {
			pixel.Scope(paletteOf(pixel.Fixed(night)), func() {
				fx.Sky(fx.SkyOptions{Width: 68, Height: 64, Label: map[bool]string{false: "day sky", true: "night sky"}[night]})
			})
		}
	})
}

func demoSunMoon(log func(string)) {
	k := pixel.K()
	hour := ui.NewSignal(hourOf(k.Palette().Peek()))
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		pixel.Scope(paletteOf(func() bool { return hour.Get() < 6 || hour.Get() >= 18 }), func() {
			over(140, 72, func() {
				fx.SunMoon(hour.Get, fx.SunMoonOptions{Width: 140, Height: 72, Label: func() string { return fmt.Sprintf("%02d:00", hour.Get()) }})
			})
		})
		input.Stepper("Hour", hour, input.StepperOptions{Max: 23}).OnChange(func() { log(fmt.Sprintf("hour %02d", hour.Peek())) })
	})
}

func demoClouds(log func(string)) {
	over(140, 80, func() { fx.Clouds(fx.CloudsOptions{Width: 140, Height: 80, Label: "clouds"}) })
}

func demoStarfield(log func(string)) {
	fx.Starfield(fx.StarfieldOptions{Width: 140, Height: 80, Label: "stars"})
}

func demoRain(log func(string)) {
	over(140, 80, func() { fx.Rain(fx.RainOptions{Width: 140, Height: 80, Label: "rain"}) })
}

func demoSnow(log func(string)) {
	over(140, 80, func() { fx.Snow(fx.SnowOptions{Width: 140, Height: 80, Label: "snow"}) })
}

func demoPetals(log func(string)) {
	over(140, 80, func() { fx.Petals(fx.PetalsOptions{Width: 140, Height: 80, Label: "petals"}) })
}

func demoLeaves(log func(string)) {
	over(140, 80, func() { fx.Leaves(fx.LeavesOptions{Width: 140, Height: 80, Label: "leaves"}) })
}

func demoFireflies(log func(string)) {
	pixel.Scope(paletteOf(pixel.Fixed(true)), func() {
		over(140, 80, func() { fx.Fireflies(fx.FirefliesOptions{Width: 140, Height: 80, Label: "fireflies"}) })
	})
}

func demoWaterfallFx(log func(string)) {
	fx.Waterfall(fx.WaterfallOptions{Label: "waterfall"})
}

func demoOcean(log func(string)) {
	fx.Ocean(fx.OceanOptions{Width: 140, Label: "ocean"})
}

func demoFire(log func(string)) {
	fx.Fire(fx.FireOptions{Scale: 3, Label: "campfire"})
}

func demoLava(log func(string)) {
	fx.Lava(fx.LavaOptions{Width: 140, Label: "lava"})
}

func demoAurora(log func(string)) {
	pixel.Scope(paletteOf(pixel.Fixed(true)), func() {
		layout.Layers(layout.LayersOptions{}, func() { fx.Sky(fx.SkyOptions{Width: 140, Height: 80}) },
			func() { fx.Aurora(fx.AuroraOptions{Width: 140, Height: 80, Label: "aurora"}) },
			func() { fx.Mountains(fx.MountainsOptions{Width: 140, Height: 80}) })
	})
}

func demoLightning(log func(string)) {
	k := pixel.K()
	strike := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		pixel.Scope(paletteOf(pixel.Fixed(true)), func() {
			over(120, 80, func() { fx.Lightning(fx.LightningOptions{Cue: strike.Get, Width: 120, Height: 80, Label: "storm"}) })
		})
		input.Button("STRIKE", func() {
			strike.Set(strike.Peek() + 1)
			log(fmt.Sprintf("strike %d", strike.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoMountains(log func(string)) {
	over(140, 80, func() { fx.Mountains(fx.MountainsOptions{Width: 140, Height: 80, Label: "mountains"}) })
}

func demoSeasonScene(log func(string)) {
	k := pixel.K()
	p := k.Palette().Peek()
	ids := []string{"spring", "summer", "autumn", "winter"}
	seasons := []input.Option{{ID: ids[0], Label: "Spring"}, {ID: ids[1], Label: "Summer"}, {ID: ids[2], Label: "Autumn"}, {ID: ids[3], Label: "Winter"}}
	season, hour := ui.NewSignal(ids[p.Season]), ui.NewSignal(hourOf(p))
	at := func() pixel.Season { return pixel.Season(slices.Index(ids, season.Get())) }
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		fx.SeasonScene(at, hour.Get, fx.SeasonSceneOptions{Width: 144, Height: 80, Label: pixel.Fixed("the world")})
		input.Segmented("Season", seasons, season).OnChange(func() {
			log("season " + seasons[slices.Index(ids, season.Peek())].Label)
		})
		input.Stepper("Hour", hour, input.StepperOptions{Max: 23}).OnChange(func() { log(fmt.Sprintf("hour %02d", hour.Peek())) })
	})
}
