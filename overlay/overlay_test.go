package overlay_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view opens a window; inert veils every control.
func view(t *testing.T, w, h float32, inert bool, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Inert: inert}, build)
}

func btn(label string, fn func()) ui.Element { return input.Button(label, fn, input.ButtonOptions{}) }

func say(s string) { pixel.Text(s, pixel.TextOptions{}) }

func sig[T comparable](v T) *ui.Signal[T] { return ui.NewSignal(v) }

func on() bool { return true }

func acts(ids ...string) []overlay.Action {
	var out []overlay.Action
	for _, id := range ids {
		out = append(out, overlay.Action{ID: id, Label: id})
	}
	return out
}

// count tallies dots of slot s in r.
func count(w *uitest.Window, r ui.Rect, s pixel.Slot) int {
	return w.Dots().Count(int(r.X/2), int(r.Y/2), int(r.W/2), int(r.H/2), s)
}
