package feedback_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view opens a window; reduce stops motion.
func view(t testing.TB, w, h float32, reduce bool, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Reduce: reduce}, build)
}

// wait moves the clock on and builds a frame.
func wait(tt *uitest.Window, d time.Duration) { tt.Advance(d) }

// slots are the palette slots of a box's dots.
func slots(t *testing.T, img *image.RGBA, r ui.Rect) []pixel.Slot {
	t.Helper()
	var out []pixel.Slot
	for y := int(r.Y); y < int(r.Y+r.H); y += 2 {
		for x := int(r.X); x < int(r.X+r.W); x += 2 {
			c, found := img.RGBAAt(x, y), false
			for s, pc := range pixel.SpringDay.Colors {
				if pc.R == c.R && pc.G == c.G && pc.B == c.B {
					out, found = append(out, pixel.Slot(s)), true
					break
				}
			}
			if !found {
				t.Fatalf("pixel %d,%d off the palette", x, y)
			}
		}
	}
	return out
}

func count(s []pixel.Slot, want pixel.Slot) int {
	n := 0
	for _, v := range s {
		if v == want {
			n++
		}
	}
	return n
}

func equal[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// moves reports whether the labeled box changes as time passes.
func moves(t *testing.T, tt *uitest.Window, label string, d time.Duration) bool {
	t.Helper()
	before := slots(t, tt.Image(), tt.Find(label))
	wait(tt, d)
	return !equal(before, slots(t, tt.Image(), tt.Find(label)))
}

func TestProgressFillsChunksAndRuns(t *testing.T) {
	v := ui.NewSignal(0.5)
	tt := view(t, 400, 200, true, func() {
		feedback.Progress("Load", v, feedback.ProgressOptions{Width: 103, Percent: true})
	})
	// 103 dots hold 20 chunks of 4×4 dots.
	if n := count(slots(t, tt.Image(), tt.Find("Load")), pixel.Accent); n != 10*4*4 {
		t.Fatalf("half a bar lit %d dots, want %d", n, 10*4*4)
	}
	wide := tt.Find("Load").W
	uitest.Set(tt, v, -1)
	if got := tt.Find("Load").W; got >= wide || got != 206 {
		t.Fatalf("an unknown progress is %v wide, was %v", got, wide)
	}
	if !moves(t, tt, "Load", 200*time.Millisecond) {
		t.Fatal("an unknown progress stood still under Reduce Motion")
	}
}

func TestProgressPanicsPastOne(t *testing.T) {
	v := ui.NewSignal(0.5)
	tt := view(t, 400, 200, true, func() { feedback.Progress("Load", v, feedback.ProgressOptions{}) })
	uitest.MustPanic(t, "feedback: Progress value 1.5 is past 1", func() { uitest.Set(tt, v, 1.5) })
	uitest.MustPanic(t, "feedback: Progress value 1.5 is past 1", func() {
		view(t, 400, 200, true, func() { feedback.Progress("Load", 1.5, feedback.ProgressOptions{}) })
	})
}

func TestLoadersKeepMovingUnderReduceMotion(t *testing.T) {
	tt := view(t, 400, 300, true, func() {
		feedback.Spinner("Spin", feedback.SpinnerOptions{Scale: 2})
		feedback.DotsLoader("Dots", feedback.DotsLoaderOptions{})
		feedback.BarsLoader("Bars", feedback.BarsLoaderOptions{})
		feedback.Hourglass("Sand", feedback.HourglassOptions{})
	})
	for _, l := range []string{"Spin", "Dots", "Bars", "Sand"} {
		if !moves(t, tt, l, 300*time.Millisecond) {
			t.Errorf("%s stood still", l)
		}
	}
}

func TestMeterLevels(t *testing.T) {
	v := ui.NewSignal(0.0)
	tt := view(t, 300, 100, false, func() {
		feedback.Meter("HP", v, feedback.MeterOptions{Warning: 0.6, Critical: 0.9})
	})
	ran := 0
	for n, want := range map[float64]pixel.Slot{0.3: pixel.Good, 0.7: pixel.Warn, 0.95: pixel.Bad} {
		ran++
		uitest.Set(tt, v, n)
		if count(slots(t, tt.Image(), tt.Find("HP")), want) == 0 {
			t.Errorf("%v shows no %v", n, want)
		}
	}
	if ran != 3 {
		t.Fatal("no level ran")
	}
}

func TestSkeletonShineStopsUnderReduceMotion(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := view(t, 400, 200, reduce, func() {
			feedback.Skeleton(feedback.SkeletonOptions{Avatar: true})
		})
		if moved := moves(t, tt, "NOW LOADING", 250*time.Millisecond); moved == reduce {
			t.Errorf("reduce %v: the shine moved %v", reduce, moved)
		}
	}
}

func TestLoadingScreenRotatesTips(t *testing.T) {
	tt := view(t, 600, 300, false, func() {
		feedback.LoadingScreen(feedback.LoadingScreenOptions{Tips: []string{"Save often.", "Pet the slime."}})
	})
	r := tt.Find("NOW LOADING")
	tips := ui.Rect{X: r.X, Y: r.Y + 2*2*pixel.LineHeight + 16, W: r.W, H: 2 * 2 * pixel.LineHeight}
	before := slots(t, tt.Image(), tips)
	wait(tt, 4*time.Second)
	if equal(before, slots(t, tt.Image(), tips)) {
		t.Fatal("the tip did not change after four seconds")
	}
}

func TestNilParts(t *testing.T) {
	ran := 0
	for want, fn := range map[string]func(){
		"Alert requires non-nil title":          func() { feedback.Alert((func() string)(nil), "m", feedback.AlertOptions{}) },
		`Alert "t" requires non-nil message`:    func() { feedback.Alert("t", (func() string)(nil), feedback.AlertOptions{}) },
		"BusyOverlay requires non-nil busy":     func() { feedback.BusyOverlay((func() bool)(nil), feedback.BusyOverlayOptions{}, func() {}) },
		"BusyOverlay requires non-nil content":  func() { feedback.BusyOverlay(true, feedback.BusyOverlayOptions{}, nil) },
		"ComboCounter requires non-nil count":   func() { feedback.ComboCounter(nil, feedback.ComboCounterOptions{}) },
		"CountUp requires non-nil value":        func() { feedback.CountUp(nil, feedback.CountUpOptions{}) },
		"LevelUp requires non-nil level":        func() { feedback.LevelUp(nil, feedback.LevelUpOptions{}) },
		`Meter "m" requires non-nil value`:      func() { feedback.Meter("m", (*ui.Signal[float64])(nil), feedback.MeterOptions{}) },
		`Progress "p" requires non-nil value`:   func() { feedback.Progress("p", (*ui.Signal[float64])(nil), feedback.ProgressOptions{}) },
		"Pulse requires non-nil content":        func() { feedback.Pulse(feedback.PulseOptions{}, nil) },
		"SaveIndicator requires non-nil saving": func() { feedback.SaveIndicator((*ui.Signal[bool])(nil), feedback.SaveIndicatorOptions{}) },
		"Shake requires non-nil content":        func() { feedback.Shake(feedback.ShakeOptions{}, nil) },
		"Toasts requires non-nil queue":         func() { feedback.Toasts(nil, feedback.ToastsOptions{}) },
		"Pulse invalid Slot 16":                 func() { feedback.Pulse(feedback.PulseOptions{Slot: pixel.Slots}, func() {}) },
		"CountUp invalid Scale 5":               func() { feedback.CountUp(func() int { return 0 }, feedback.CountUpOptions{Scale: 5}) },
	} {
		ran++
		uitest.MustPanic(t, "feedback: "+want, func() { view(t, 100, 100, false, fn) })
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
