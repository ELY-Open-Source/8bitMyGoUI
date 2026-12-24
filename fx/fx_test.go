package fx_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// refresh is the time a Tester's frame takes.
const refresh = 16 * time.Millisecond

// step is the window's frame at fps, as pixel counts.
func step(w *uitest.Window, fps int64) int {
	return int(w.Now().UnixNano() / (int64(time.Second) / fps))
}

// wait shows the window exactly d later.
func wait(w *uitest.Window, d time.Duration) { w.Advance(d - refresh) }

// next shows the next step, just past its edge.
func next(w *uitest.Window, fps int) {
	wait(w, time.Second/time.Duration(fps)+time.Microsecond)
}

// view builds w×h dots, 2px each.
func view(t *testing.T, w, h int, pal *pixel.Palette, reduce bool, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, float32(2*w), float32(2*h), uitest.Options{Palette: pal, Reduce: reduce}, build)
}

// dots reads w×h dots as slots; -1 is off-palette.
func dots(img *image.RGBA, pal *pixel.Palette, w, h int) [][]int {
	out := make([][]int, h)
	for y := range h {
		out[y] = make([]int, w)
		for x := range w {
			c, s := img.RGBAAt(2*x, 2*y), -1
			for i, pc := range pal.Colors {
				if pc.R == c.R && pc.G == c.G && pc.B == c.B {
					s = i
					break
				}
			}
			out[y][x] = s
		}
	}
	return out
}

// count is how many dots of a box hold s.
func count(d [][]int, x, y, w, h int, s pixel.Slot) int {
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if d[j][i] == int(s) {
				n++
			}
		}
	}
	return n
}

func same(a, b [][]int) bool {
	for y := range a {
		for x := range a[y] {
			if a[y][x] != b[y][x] {
				return false
			}
		}
	}
	return true
}

// solid is a one-slot w×h box under effects.
func solid(w, h int, slot pixel.Slot) {
	k := pixel.K()
	ui.Box().Style(s.Size(k.D(w), s.Length(k.D(h)))).Label("content").Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		g.Rect(0, 0, g.W, g.H, slot)
	})
}

var portal = pixel.MustSprite("agcagc\ncagcag")

func TestAmbientEffectsMoveButHoldStillUnderReduceMotion(t *testing.T) {
	for name, build := range map[string]func(){
		"PaletteCycle": func() {
			fx.PaletteCycle(pixel.Fixed(portal), []pixel.Slot{pixel.Accent, pixel.Good, pixel.Info}, fx.PaletteCycleOptions{})
		},
		"SunMoon":   func() { fx.SunMoon(pixel.Fixed(12), fx.SunMoonOptions{Width: 80, Height: 48}) },
		"Clouds":    func() { fx.Clouds(fx.CloudsOptions{Width: 80, Height: 48}) },
		"Starfield": func() { fx.Starfield(fx.StarfieldOptions{Width: 80, Height: 48}) },
		"Rain":      func() { fx.Rain(fx.RainOptions{Width: 80, Height: 48}) },
		"Snow":      func() { fx.Snow(fx.SnowOptions{Width: 80, Height: 48}) },
		"Petals":    func() { fx.Petals(fx.PetalsOptions{Width: 80, Height: 48}) },
		"Leaves":    func() { fx.Leaves(fx.LeavesOptions{Width: 80, Height: 48}) },
		"Fireflies": func() { fx.Fireflies(fx.FirefliesOptions{Width: 80, Height: 48}) },
		"Waterfall": func() { fx.Waterfall(fx.WaterfallOptions{Width: 40, Height: 48}) },
		"Ocean":     func() { fx.Ocean(fx.OceanOptions{Width: 80, Height: 48}) },
		"Fire":      func() { fx.Fire(fx.FireOptions{}) },
		"Lava":      func() { fx.Lava(fx.LavaOptions{Width: 80, Height: 48}) },
		"Aurora":    func() { fx.Aurora(fx.AuroraOptions{Width: 80, Height: 48}) },
		"Mountains": func() { fx.Mountains(fx.MountainsOptions{Width: 80, Height: 48}) },
		"Season": func() {
			fx.SeasonScene(pixel.Fixed(pixel.Winter), pixel.Fixed(22), fx.SeasonSceneOptions{Width: 80, Height: 48})
		},
		"Sparkle":    func() { fx.Sparkle(fx.SparkleOptions{}) },
		"Confetti":   func() { fx.Confetti(fx.ConfettiOptions{Width: 80, Height: 48}) },
		"NightSky":   func() { fx.Sky(fx.SkyOptions{Width: 80, Height: 48}) },
		"NightSnows": func() { fx.Snow(fx.SnowOptions{Width: 80, Height: 48}) },
	} {
		// A day sky holds still: only stars move.
		pal := pixel.SpringDay
		if name == "NightSky" || name == "NightSnows" || name == "Season" {
			pal = pixel.WinterNight
		}
		for _, reduce := range []bool{false, true} {
			w := view(t, 80, 48, pal, reduce, build)
			first := dots(w.Image(), pal, 80, 48)
			moved := false
			for _, d := range []time.Duration{300, 700, 1300} {
				wait(w, d*time.Millisecond)
				moved = moved || !same(first, dots(w.Image(), pal, 80, 48))
			}
			if moved == reduce {
				t.Errorf("%s, reduce %v: moved %v", name, reduce, moved)
			}
		}
	}
}
