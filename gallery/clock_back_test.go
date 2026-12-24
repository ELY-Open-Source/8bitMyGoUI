package gallery

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// The Tester's clock never steps back; pixel tests that step.
func TestDemosShowNoNegativesAsTheClockRuns(t *testing.T) {
	negative := regexp.MustCompile(`(^|[\s(:])-\d`)
	for _, e := range Entries() {
		tt := play(e)
		// Press up to three buttons, then run on.
		for _, b := range buttons(tt, 3) {
			if r, ok := tt.Find(b); ok {
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
		}
		tt.Advance(500 * time.Millisecond)
		// Negative numbers shown before are content, not faults.
		before := map[string]bool{}
		for _, s := range tt.Texts() {
			before[s] = true
		}
		tt.Advance(300 * time.Millisecond)
		for _, s := range tt.Texts() {
			if negative.MatchString(s) && !before[s] {
				t.Errorf("%s shows %q as the clock ran", e.Slug(), s)
			}
		}
		clean(t, tt)
	}
}

// play opens e's demo alone, at a set time.
func play(e Entry) *ui.Tester {
	return ui.NewTesterWith(func() {
		pixel.Use(pixel.Settings{Palette: pixel.Fixed(pixel.SpringDay)})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() { e.Demo(func(string) {}) })
	}, 640, 480, ui.TesterOptions{Now: time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC)})
}

// buttons names up to n pressable words on screen.
func buttons(tt *ui.Tester, n int) []string {
	var out []string
	for _, s := range tt.Texts() {
		if len(out) < n && len(s) > 1 && s == upper(s) && strings.ContainsAny(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
			out = append(out, s)
		}
	}
	return out
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

func TestPlayingMediaRunsOn(t *testing.T) {
	for _, slug := range []string{"346-audioplayer", "353-cassette", "360-videoframe"} {
		e, ok := find(slug)
		if !ok {
			t.Fatalf("no entry %s", slug)
		}
		tt := play(e)
		if err := tt.Click("PLAY"); err != nil {
			t.Fatalf("%s: %v", slug, err)
		}
		tt.Advance(700 * time.Millisecond)
		clean(t, tt)
	}
}
