package gallery

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestEveryFocusHasAName(t *testing.T) {
	for _, e := range Entries() {
		tt := ui.NewTester(func() {
			pixel.Use(pixel.Settings{Palette: pixel.Fixed(pixel.SpringDay)})
			// A named start, so Tab always lands and laps.
			input.Button("SENTINEL", func() {}, input.ButtonOptions{})
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { e.Demo(func(string) {}) })
		}, 640, 480)
		clean(t, tt)
		tt.Key(0, ui.KeyTab)
		for i := range 12 {
			tt.Key(0, ui.KeyTab)
			if tt.Focused("SENTINEL") {
				break
			}
			// Focused counts ancestors, so a named focus has a hit.
			named := false
			for _, s := range tt.Texts() {
				named = named || tt.Focused(s)
			}
			if !named {
				t.Errorf("%s: Tab %d focuses something with no name", e.Slug(), i+1)
				break
			}
		}
	}
}
