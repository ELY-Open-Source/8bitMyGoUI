package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestVeiledPointersDoNothing(t *testing.T) {
	for _, e := range Entries() {
		for _, at := range [][2]float32{{30, 20}, {120, 40}, {240, 60}, {60, 120}, {200, 160}, {360, 100}, {100, 260}, {300, 320}} {
			inert, logs := ui.NewSignal(false), []string{}
			tt := ui.NewTesterWith(func() {
				pixel.Use(pixel.Settings{Palette: pixel.Fixed(pixel.SpringDay), Inert: inert.Get})
				ui.Current().Root().Disabled(inert)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).
					Children(func() { e.Demo(func(s string) { logs = append(logs, s) }) })
			}, 640, 480, ui.TesterOptions{Now: time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC)})
			tt.MoveTo(ui.Point{X: at[0], Y: at[1]})
			before := len(logs)
			// The veil falls with the click, then with a notch.
			inert.Set(true)
			tt.ClickAt(ui.Point{X: at[0], Y: at[1]})
			tt.Scroll(ui.Point{X: at[0], Y: at[1]}, 0, 40)
			clean(t, tt)
			if len(logs) > before {
				t.Errorf("%s: a click or wheel at %v under a falling veil logged %q", e.Slug(), at, logs[before:])
				break
			}
		}
	}
}
