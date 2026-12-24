package agent_test

import (
	"bytes"
	"image"
	"log/slog"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// world is the settings a test view opens under.
type world struct{ reduce bool }

func newWorld() *world { return &world{} }

// view builds in a column, two pixels a dot.
func view(t testing.TB, w, h int, wd *world, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, float32(w), float32(h), uitest.Options{Reduce: wd.reduce}, func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(build)
	})
}

// fixed reads v for a followed parameter.
func fixed[T any](v T) func() T { return func() T { return v } }

func click(tt *uitest.Window, label string) {
	tt.Click(label)
}

func find(tt *uitest.Window, label string) ui.Rect {
	return tt.Find(label)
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
func moves(tt *uitest.Window) bool {
	first := append([]byte(nil), tt.Image().Pix...)
	for range 15 {
		tt.Advance(time.Second / 15)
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
