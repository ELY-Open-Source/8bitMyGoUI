package text_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// shown makes each component around a text that changes.
var shown = map[string]func(s func() string){
	"BlinkText":    func(s func() string) { text.BlinkText(s, text.BlinkTextOptions{}) },
	"Code":         func(s func() string) { text.Code(s, text.CodeOptions{}) },
	"GradientText": func(s func() string) { text.GradientText(s, text.GradientTextOptions{}) },
	"Heading":      func(s func() string) { text.Heading(s, text.HeadingOptions{}) },
	"Highlight":    func(s func() string) { text.Highlight(s, "2", text.HighlightOptions{}) },
	"Highlight query": func(s func() string) {
		text.Highlight("12 345", s, text.HighlightOptions{})
	},
	"Kbd":          func(s func() string) { text.Kbd(s, text.KbdOptions{}) },
	"Link":         func(s func() string) { text.Link(s, "https://example.com", text.LinkOptions{}) },
	"Marquee":      func(s func() string) { text.Marquee(s, text.MarqueeOptions{}) },
	"MicroText":    func(s func() string) { text.MicroText(s, text.MicroTextOptions{}) },
	"OutlineText":  func(s func() string) { text.OutlineText(s, text.OutlineTextOptions{}) },
	"Paragraph":    func(s func() string) { text.Paragraph(s, text.ParagraphOptions{}) },
	"Quote":        func(s func() string) { text.Quote(s, text.QuoteOptions{Cite: "1"}) },
	"RainbowText":  func(s func() string) { text.RainbowText(s, text.RainbowTextOptions{}) },
	"ScrambleText": func(s func() string) { text.ScrambleText(s, text.ScrambleTextOptions{}) },
	"SevenSegment": func(s func() string) { text.SevenSegment(s, text.SevenSegmentOptions{}) },
	"ShadowText":   func(s func() string) { text.ShadowText(s, text.ShadowTextOptions{}) },
	"ShakeText":    func(s func() string) { text.ShakeText(s, text.ShakeTextOptions{}) },
	"Typewriter":   func(s func() string) { text.Typewriter(s, text.TypewriterOptions{}) },
	"WaveText":     func(s func() string) { text.WaveText(s, text.WaveTextOptions{}) },
}

// Each change alone looks as if made so.
func TestTextsFollow(t *testing.T) {
	day, night := pixel.SpringDay, pixel.WinterNight
	for name, view := range shown {
		// A scope's palette repaints only what follows it.
		open := func(s *ui.Signal[string], p *ui.Signal[*pixel.Palette]) *uitest.Window {
			// Reduce Motion rests every animation where it compares.
			return uitest.Open(t, 200, 200, uitest.Options{Palette: day, Reduce: true}, func() {
				pixel.Scope(pixel.Settings{Palette: p.Get}, func() { view(s.Get) })
			})
		}
		s, p := ui.NewSignal("12"), ui.NewSignal(day)
		w := open(s, p)
		same := func(s string, p *pixel.Palette) bool {
			return bytes.Equal(w.Image().Pix, open(ui.NewSignal(s), ui.NewSignal(p)).Image().Pix)
		}
		if same("345", day) {
			t.Errorf("%s draws both texts alike", name)
		}
		// The second text is as wide as the first.
		for _, next := range []string{"345", "543"} {
			if uitest.Set(w, s, next); !same(next, day) {
				t.Errorf("%s kept its text before %s", name, next)
			}
			w.Dots().Keep()
		}
		if uitest.Set(w, p, night); !same("543", night) {
			t.Errorf("%s kept its old palette", name)
		}
	}
}
