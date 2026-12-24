package project_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view opens a window failing on misplaced reads or writes.
func view(t *testing.T, w, h float32, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{}, build)
}

// count is how many dots in a box hold s.
func count(tt *uitest.Window, x, y, w, h int, s pixel.Slot) int {
	return tt.Dots().Count(x, y, w, h, s)
}

// dots is a found box in dots.
func dots(r ui.Rect) (x, y, w, h int) {
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}
