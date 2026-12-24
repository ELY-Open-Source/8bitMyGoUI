package gallery

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestVeiledKeysDoNothing(t *testing.T) {
	// KeyUnknown stands for typed text, "a1".
	keys := []ui.Key{ui.KeyEnter, ui.KeySpace, ui.KeyUp, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.Key1, ui.KeyUnknown}
	for _, e := range Entries() {
		for i := range 3 * len(keys) {
			stop, key := i/len(keys), keys[i%len(keys)]
			inert, logs := ui.NewSignal(false), []string{}
			tt := ui.NewTesterWith(func() {
				pixel.Use(pixel.Settings{Palette: pixel.Fixed(pixel.SpringDay), Inert: inert.Get})
				ui.Current().Root().Disabled(inert)
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).
					Children(func() { e.Demo(func(s string) { logs = append(logs, s) }) })
			}, 640, 480, ui.TesterOptions{Now: time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC)})
			// Each key at each of the first three Tab stops.
			for range 1 + stop {
				tt.Key(0, ui.KeyTab)
			}
			before := len(logs)
			// The veil falls in the frame the key comes.
			inert.Set(true)
			if key == ui.KeyUnknown {
				tt.Type("a1")
			} else {
				tt.Key(0, key)
			}
			clean(t, tt)
			if len(logs) > before {
				t.Errorf("%s: %v under a falling veil logged %q", e.Slug(), key, logs[before:])
				break
			}
		}
	}
}
