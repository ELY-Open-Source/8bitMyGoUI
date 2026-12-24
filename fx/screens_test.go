package fx_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestScanlinesShadeHalfOfEveryOtherRow(t *testing.T) {
	d := dots(view(t, 40, 20, pixel.SpringDay, false, func() {
		fx.Scanlines(fx.ScanlinesOptions{}, func() { solid(40, 20, pixel.Info) })
	}).Image(), pixel.SpringDay, 40, 20)
	for y := range 20 {
		if want := 20 * (y % 2); count(d, 0, y, 40, 1, pixel.Shade) != want {
			t.Fatalf("row %d holds %d Shade dots, want %d", y, count(d, 0, y, 40, 1, pixel.Shade), want)
		}
	}
}

func TestVignetteDarkensTowardTheEdges(t *testing.T) {
	d := dots(view(t, 80, 48, pixel.SpringDay, false, func() {
		fx.Vignette(fx.VignetteOptions{}, func() { solid(80, 48, pixel.Lit) })
	}).Image(), pixel.SpringDay, 80, 48)
	if d[0][0] != int(pixel.Ink) || d[47][79] != int(pixel.Ink) || count(d, 24, 14, 32, 20, pixel.Ink) != 0 {
		t.Fatal("corners must be solid and the middle clear")
	}
	if edge, in := count(d, 0, 0, 1, 48, pixel.Ink), count(d, 12, 0, 1, 48, pixel.Ink); edge <= in || in == 0 {
		t.Fatalf("the edge column holds %d dark dots, one further in %d", edge, in)
	}
}

// cued builds an effect whose cue the test changes.
func cued(t *testing.T, reduce bool, w, h int, build func(cue func() int)) (*uitest.Window, *ui.Signal[int]) {
	t.Helper()
	cue := ui.NewSignal(0)
	return view(t, w, h, pixel.SpringDay, reduce, func() { build(cue.Get) }), cue
}

func TestScreenShakeJoltsThenSettles(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		w, cue := cued(t, reduce, 40, 30, func(cue func() int) {
			fx.ScreenShake(fx.ScreenShakeOptions{Cue: cue}, func() { solid(20, 10, pixel.Info) })
		})
		at := func() (float32, float32) {
			r := w.Find("content")
			return r.X, r.Y
		}
		x0, y0 := at()
		uitest.Set(w, cue, cue.Peek()+1)
		// The first jolt is three dots right and two up.
		if x, y := at(); !reduce && (x != x0+6 || y != y0-4) || reduce && (x != x0 || y != y0) {
			t.Fatalf("reduce %v: content moved from %v,%v to %v,%v", reduce, x0, y0, x, y)
		}
		wait(w, time.Second)
		if x, y := at(); x != x0 || y != y0 {
			t.Fatalf("reduce %v: the shake did not settle", reduce)
		}
	}
}

func TestFlashFillsAStepThenHalfAStep(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		w, cue := cued(t, reduce, 40, 20, func(cue func() int) {
			fx.Flash(fx.FlashOptions{Cue: cue}, func() { solid(40, 20, pixel.Info) })
		})
		lit := func() int { return count(dots(w.Image(), pixel.SpringDay, 40, 20), 0, 0, 40, 20, pixel.Lit) }
		if lit() != 0 {
			t.Fatal("flashed before its cue")
		}
		uitest.Set(w, cue, cue.Peek()+1)
		want := []int{800, 400, 0}
		if reduce {
			want = []int{0, 0, 0}
		}
		for _, n := range want {
			if lit() != n {
				t.Fatalf("reduce %v: %d Lit dots, want %d", reduce, lit(), n)
			}
			wait(w, 100*time.Millisecond)
		}
	}
}

func TestFadeDitherStepsThroughBayerLevels(t *testing.T) {
	covered := ui.NewSignal(true)
	w := view(t, 32, 16, pixel.SpringDay, false, func() {
		fx.FadeDither(covered, fx.FadeDitherOptions{}, func() { solid(32, 16, pixel.Lit) })
	})
	dark := func() int { return count(dots(w.Image(), pixel.SpringDay, 32, 16), 0, 0, 32, 16, pixel.Ink) }
	// It starts covered; uncovering drops two levels a step.
	uitest.Set(w, covered, false)
	for level := 16; level >= 0; level -= 2 {
		if dark() != 32*level {
			t.Fatalf("level %d: %d dark dots", level, dark())
		}
		next(w, 12)
	}
}

func TestIrisWipeClosesOnTheMiddle(t *testing.T) {
	closed := ui.NewSignal(false)
	w := view(t, 64, 32, pixel.SpringDay, false, func() {
		fx.IrisWipe(closed, fx.IrisWipeOptions{}, func() { solid(64, 32, pixel.Lit) })
	})
	uitest.Set(w, closed, true)
	last := -1
	for step := range 9 {
		d := dots(w.Image(), pixel.SpringDay, 64, 32)
		n := count(d, 0, 0, 64, 32, pixel.Ink)
		switch {
		case n <= last && step < 8:
			t.Fatalf("step %d: the iris did not close further", step)
		case count(d, 0, 0, 32, 32, pixel.Ink) != count(d, 32, 0, 32, 32, pixel.Ink):
			t.Fatalf("step %d: the iris is off the middle", step)
		case step < 8 && d[16][32] != int(pixel.Lit), step == 8 && n != 64*32:
			t.Fatalf("step %d: the middle shows %d", step, d[16][32])
		}
		last = n
		next(w, 12)
	}
}

func TestDissolveCoversDotsInShuffledOrder(t *testing.T) {
	covered := ui.NewSignal(false)
	w := view(t, 64, 32, pixel.SpringDay, false, func() {
		fx.Dissolve(covered, fx.DissolveOptions{}, func() { solid(64, 32, pixel.Lit) })
	})
	uitest.Set(w, covered, true)
	var prev [][]int
	for step := range 9 {
		d := dots(w.Image(), pixel.SpringDay, 64, 32)
		if n := count(d, 0, 0, 64, 32, pixel.Ink); n < 2048*step/8-120 || n > 2048*step/8+120 {
			t.Fatalf("step %d covered %d of 2048", step, n)
		}
		for y := range d {
			for x := range d[y] {
				if prev != nil && prev[y][x] == int(pixel.Ink) && d[y][x] != int(pixel.Ink) {
					t.Fatalf("step %d uncovered %d,%d", step, x, y)
				}
			}
		}
		// Halfway, every row and column is part covered.
		if step == 4 {
			for y := range 32 {
				if n := count(d, 0, y, 64, 1, pixel.Ink); n == 0 || n == 64 {
					t.Fatalf("row %d has %d of 64 covered", y, n)
				}
			}
			for x := range 64 {
				if n := count(d, x, 0, 1, 32, pixel.Ink); n == 0 || n == 32 {
					t.Fatalf("column %d has %d of 32 covered", x, n)
				}
			}
		}
		prev = d
		next(w, 12)
	}
}

// quilt is 16×16 dots of four slots; neighbors differ.
var quilt = pixel.SpriteOf(16, 16, func(x, y int) (pixel.Slot, bool) {
	return []pixel.Slot{pixel.Good, pixel.Info, pixel.Bad, pixel.Warn}[(x+y*3)%4], true
})

func TestMosaicGrowsBlocksThenSharpens(t *testing.T) {
	w, cue := cued(t, false, 16, 16, func(cue func() int) { fx.Mosaic(pixel.Fixed(quilt), fx.MosaicOptions{Cue: cue}) })
	plain := dots(w.Image(), pixel.SpringDay, 16, 16)
	uitest.Set(w, cue, cue.Peek()+1)
	for step, b := range []int{1, 2, 3, 4, 6, 8, 6, 4, 3, 2, 1} {
		d := dots(w.Image(), pixel.SpringDay, 16, 16)
		for y := range 16 {
			for x := range 16 {
				if d[y][x] != d[y/b*b][x/b*b] {
					t.Fatalf("step %d: block %d is not one slot at %d,%d", step, b, x, y)
				}
			}
		}
		if b == 1 != same(d, plain) {
			t.Fatalf("step %d: blocks of %d, picture changed %v", step, b, !same(d, plain))
		}
		wait(w, 100*time.Millisecond)
	}
}

func TestMosaicBlocksTakeTheirCommonestSlot(t *testing.T) {
	// One Good dot in a field of Bad.
	sp := pixel.SpriteOf(8, 8, func(x, y int) (pixel.Slot, bool) {
		if x == 0 && y == 0 {
			return pixel.Good, true
		}
		return pixel.Bad, true
	})
	w, cue := cued(t, false, 8, 8, func(cue func() int) { fx.Mosaic(pixel.Fixed(sp), fx.MosaicOptions{Cue: cue}) })
	uitest.Set(w, cue, cue.Peek()+1)
	wait(w, 500*time.Millisecond)
	if d := dots(w.Image(), pixel.SpringDay, 8, 8); count(d, 0, 0, 8, 8, pixel.Bad) != 64 {
		t.Fatal("an 8-dot block must take its commonest slot")
	}
}

func TestGlitchScramblesAFewFramesThenSettles(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		w, cue := cued(t, reduce, 22, 16, func(cue func() int) { fx.Glitch(pixel.Fixed(quilt), fx.GlitchOptions{Cue: cue}) })
		plain := dots(w.Image(), pixel.SpringDay, 22, 16)
		uitest.Set(w, cue, cue.Peek()+1)
		changed := false
		for range 6 {
			changed = changed || !same(plain, dots(w.Image(), pixel.SpringDay, 22, 16))
			next(w, 15)
		}
		if changed == reduce || !same(plain, dots(w.Image(), pixel.SpringDay, 22, 16)) {
			t.Fatalf("reduce %v: glitched %v, then not back to the sprite", reduce, changed)
		}
	}
}

func TestCuesSpentUnderReduceMotionNeverReplay(t *testing.T) {
	for name, build := range map[string]func(cue func() int){
		"Lightning": func(cue func() int) { fx.Lightning(fx.LightningOptions{Cue: cue, Width: 32, Height: 32}) },
		"Explosion": func(cue func() int) { fx.Explosion(fx.ExplosionOptions{Cue: cue, Size: 32}) },
		"Mosaic":    func(cue func() int) { fx.Mosaic(pixel.Fixed(quilt), fx.MosaicOptions{Cue: cue}) },
		"Glitch":    func(cue func() int) { fx.Glitch(pixel.Fixed(quilt), fx.GlitchOptions{Cue: cue}) },
		"Flash": func(cue func() int) {
			fx.Flash(fx.FlashOptions{Cue: cue}, func() { solid(32, 16, pixel.Info) })
		},
		"ScreenShake": func(cue func() int) {
			fx.ScreenShake(fx.ScreenShakeOptions{Cue: cue}, func() { solid(20, 10, pixel.Info) })
		},
	} {
		w, cue := cued(t, false, 40, 40, build)
		before := dots(w.Image(), pixel.SpringDay, 40, 40)
		w.SetReduceMotion(true)
		uitest.Set(w, cue, cue.Peek()+1)
		w.SetReduceMotion(false)
		for _, d := range []time.Duration{0, 300 * time.Millisecond} {
			w.Advance(d)
			if !same(before, dots(w.Image(), pixel.SpringDay, 40, 40)) {
				t.Errorf("%s replayed a cue spent under Reduce Motion", name)
			}
		}
	}
}

func TestTransitionsKeepTheirEndAfterReduceMotion(t *testing.T) {
	covered := ui.NewSignal(false)
	w := view(t, 32, 16, pixel.SpringDay, false, func() {
		fx.FadeDither(covered, fx.FadeDitherOptions{}, func() { solid(32, 16, pixel.Lit) })
	})
	uitest.Set(w, covered, true)
	next(w, 12)
	for _, reduce := range []bool{true, false} {
		w.SetReduceMotion(reduce)
		w.Frame()
		if n := count(dots(w.Image(), pixel.SpringDay, 32, 16), 0, 0, 32, 16, pixel.Ink); n != 512 {
			t.Fatalf("reduce %v: %d of 512 covered", reduce, n)
		}
	}
}

// blank is whether a box shows only the page.
func blank(w *uitest.Window, wide, high int) bool {
	return count(dots(w.Image(), pixel.SpringDay, wide, high), 0, 0, wide, high, pixel.Back) == wide*high
}

func TestOneShotsRunOnlyOnTheirCue(t *testing.T) {
	for name, tc := range map[string]struct {
		fps   int
		steps int
		build func(cue func() int)
	}{
		"Explosion": {12, 8, func(cue func() int) { fx.Explosion(fx.ExplosionOptions{Cue: cue}) }},
		"Lightning": {15, 5, func(cue func() int) { fx.Lightning(fx.LightningOptions{Cue: cue, Width: 48, Height: 48}) }},
	} {
		for _, reduce := range []bool{false, true} {
			w, cue := cued(t, reduce, 48, 48, tc.build)
			if !blank(w, 48, 48) {
				t.Fatalf("%s showed before its cue", name)
			}
			uitest.Set(w, cue, cue.Peek()+1)
			for step := range tc.steps {
				if blank(w, 48, 48) != reduce {
					t.Fatalf("%s, reduce %v: step %d blank %v", name, reduce, step, !reduce)
				}
				next(w, tc.fps)
			}
			if !blank(w, 48, 48) {
				t.Fatalf("%s outlived its steps", name)
			}
		}
	}
}

func TestLightningFlashesThenForks(t *testing.T) {
	bolt := func(cue int) [][]int {
		w, c := cued(t, false, 48, 48, func(cue func() int) {
			fx.Lightning(fx.LightningOptions{Cue: cue, Width: 48, Height: 48})
		})
		uitest.Set(w, c, cue)
		if d := dots(w.Image(), pixel.SpringDay, 48, 48); count(d, 0, 0, 48, 48, pixel.Lit) != 48*48 {
			t.Fatal("a strike opens with a full flash")
		}
		next(w, 15)
		next(w, 15)
		return dots(w.Image(), pixel.SpringDay, 48, 48)
	}
	a, b := bolt(1), bolt(2)
	if count(a, 0, 0, 48, 48, pixel.Warn) == 0 || count(a, 0, 47, 48, 1, pixel.Warn) == 0 {
		t.Fatal("the bolt must reach the ground")
	}
	if same(a, b) {
		t.Fatal("two strikes drew the same bolt")
	}
}

func TestSparkleCirclesItsMiddle(t *testing.T) {
	w := view(t, 40, 40, pixel.SpringDay, false, func() { fx.Sparkle(fx.SparkleOptions{}) })
	var quarters [4]int
	for range 8 {
		d := dots(w.Image(), pixel.SpringDay, 40, 40)
		if count(d, 0, 0, 24, 24, pixel.Warn) != count(d, 0, 0, 40, 40, pixel.Warn) {
			t.Fatal("a star left the square")
		}
		for i, q := range [][2]int{{0, 0}, {12, 0}, {0, 12}, {12, 12}} {
			quarters[i] += count(d, q[0], q[1], 12, 12, pixel.Warn)
		}
		next(w, 10)
	}
	for i, n := range quarters {
		if n == 0 {
			t.Fatalf("no star twinkled in quarter %d", i)
		}
	}
}
