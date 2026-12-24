package desk_test

import (
	"bytes"
	"image"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// world is the settings a test view runs under.
type world struct {
	reduce bool
	inert  *ui.Signal[bool]
}

func newWorld() *world { return &world{inert: ui.NewSignal(false)} }

// view builds on the tester's clock, two pixels a dot.
func view(t *testing.T, w, h float32, wd *world, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(func() {
		pixel.Use(pixel.Settings{Palette: pixel.Fixed(pixel.SpringDay), Inert: wd.inert.Get})
		ui.Current().Root().Disabled(wd.inert)
		build()
	}, w, h, ui.TesterOptions{Now: time.Date(2026, 9, 2, 10, 30, 0, 0, time.UTC), ReduceMotion: wd.reduce})
	t.Cleanup(func() {
		if r := slices.Concat(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites()); len(r) > 0 {
			t.Errorf("misplaced reads and writes: %q", r)
		}
		tt.Close()
	})
	return tt
}

// later moves the clock on and builds the frames.
func later(tt *ui.Tester, d time.Duration) {
	tt.Advance(d)
	tt.Frame()
}

// set changes a signal from outside and shows the frame.
func set[T any](tt *ui.Tester, s *ui.Signal[T], v T) {
	s.Set(v)
	tt.Frame()
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("%v in %q", err, tt.Texts())
	}
}

func find(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, tt.Texts())
	}
	return r
}

// none is a color outside the palette.
const none pixel.Slot = 255

// at is the slot at dot x, y, or none.
func at(img *image.RGBA, x, y int) pixel.Slot {
	c := img.RGBAAt(2*x, 2*y)
	for s, want := range pixel.SpringDay.Colors {
		if c.R == want.R && c.G == want.G && c.B == want.B {
			return pixel.Slot(s)
		}
	}
	return none
}

// count is how many dots in a box hold s.
func count(img *image.RGBA, x, y, w, h int, s pixel.Slot) int {
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if at(img, i, j) == s {
				n++
			}
		}
	}
	return n
}

// dots is a found box in dots.
func dots(r ui.Rect) (x, y, w, h int) {
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

// logged runs fn with the debug log captured.
func logged(fn func()) string {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	fn()
	return buf.String()
}

// moves reports whether a view's picture changes over a second.
func moves(tt *ui.Tester) bool {
	first := append([]byte(nil), tt.Image().Pix...)
	for range 15 {
		later(tt, time.Second/15)
		if !bytes.Equal(first, tt.Image().Pix) {
			return true
		}
	}
	return false
}

// spill counts dots drawn outside a box.
func spill(img *image.RGBA, x, y, w, h int) int {
	n, b := 0, img.Bounds()
	for j := range b.Dy() / 2 {
		for i := range b.Dx() / 2 {
			if (i < x || i >= x+w || j < y || j >= y+h) && at(img, i, j) != pixel.Back {
				n++
			}
		}
	}
	return n
}
