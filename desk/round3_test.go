package desk_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
)

func TestNarrowSizesStayInsideOrPanic(t *testing.T) {
	mustPanic(t, "thin window", func() {
		view(t, 600, 400, newWorld(), func() {
			desk.AppWindow("W", ui.NewSignal(0), ui.NewSignal(0), desk.AppWindowOptions{Width: 1, Height: 10}, func() {})
		})
	})
	mustPanic(t, "thin boot", func() {
		view(t, 600, 400, newWorld(), func() { desk.BootScreen("B", nil, desk.BootScreenOptions{Width: 100}) })
	})
	for _, tc := range []struct {
		label string
		build func()
	}{
		{"BIOS", func() {
			desk.BootScreen("BIOS", []string{"A LONG POST LINE THAT RUNS ON"}, desk.BootScreenOptions{Width: 120})
		}},
		{"Snake", func() { desk.Snake("Snake", desk.SnakeOptions{Cols: 6, Rows: 4, Seed: 1}) }},
	} {
		tt := view(t, 800, 500, newWorld(), tc.build)
		x, y, w, h := dots(find(t, tt, tc.label))
		if n := spill(tt.Image(), x, y, w, h); n > 0 {
			t.Errorf("%s spills %d dots", tc.label, n)
		}
	}
}
