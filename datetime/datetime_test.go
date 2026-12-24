package datetime_test

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// start is Sunday 11 October 2026, 09:30 UTC.
var start = time.Date(2026, 10, 11, 9, 30, 0, 0, time.UTC)

// view opens a window at now; inert veils every control.
func view(t *testing.T, w, h float32, now time.Time, inert bool, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Now: now, Inert: inert}, build)
}

func find(t *testing.T, tt *uitest.Window, label string) ui.Rect {
	t.Helper()
	return tt.Find(label)
}

func click(t *testing.T, tt *uitest.Window, label string) {
	t.Helper()
	tt.Click(label)
}

func shows(tt *uitest.Window, label string) bool { return tt.Shows(label) }

// slot is the palette slot of pixel x, y.
func slot(t *testing.T, img *image.RGBA, x, y int) pixel.Slot {
	t.Helper()
	c := img.RGBAAt(x, y)
	for s, pc := range pixel.SpringDay.Colors {
		if pc.R == c.R && pc.G == c.G && pc.B == c.B {
			return pixel.Slot(s)
		}
	}
	t.Fatalf("pixel %d,%d is %v, off the palette", x, y, c)
	return 0
}

// keeps fails on off-palette colors or split dots.
func keeps(t *testing.T, img *image.RGBA) {
	t.Helper()
	b := img.Bounds()
	for y := 0; y+1 < b.Dy(); y += 2 {
		for x := 0; x+1 < b.Dx(); x += 2 {
			slot(t, img, x, y)
			c := img.RGBAAt(x, y)
			if img.RGBAAt(x+1, y) != c || img.RGBAAt(x, y+1) != c || img.RGBAAt(x+1, y+1) != c {
				t.Fatalf("dot at %d,%d is split", x/2, y/2)
			}
		}
	}
}

// count tallies dots of slot s in r.
func count(t *testing.T, img *image.RGBA, r ui.Rect, s pixel.Slot) int {
	t.Helper()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y += 2 {
		for x := int(r.X); x < int(r.X+r.W); x += 2 {
			if slot(t, img, x, y) == s {
				n++
			}
		}
	}
	return n
}

func day(t time.Time) string { return t.Format("2006-01-02") }

// heard counts the root's OnChange.
func heard(el ui.Element, n *int) { el.OnChange(func() { *n++ }) }

// pt is a point in the window.
func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }
