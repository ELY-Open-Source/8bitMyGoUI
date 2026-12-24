package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func open(t *testing.T, w, h float32, view func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, view)
}

// panics fails unless view panics with just want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.MustPanic(t, want, func() { open(t, 400, 200, view) })
}

// column is the top row and count of s.
func column(d uitest.Dots, x, h int, s pixel.Slot) (top, n int) {
	top = -1
	for y := range h {
		if d.At(x, y) == s {
			if top < 0 {
				top = y
			}
			n++
		}
	}
	return top, n
}

func values(v ...float64) *ui.Signal[[]float64] { return ui.NewSignalFunc(v, nil) }
