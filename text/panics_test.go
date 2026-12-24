package text_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// refused opens view, which must panic with just want.
func refused(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.MustPanic(t, want, func() { uitest.Open(t, 200, 100, uitest.Options{}, view) })
}

func TestFixedValuesArePanics(t *testing.T) {
	for want, view := range map[string]func(){
		"text: Odometer value -1 is negative":                func() { text.Odometer(pixel.Fixed(-1), text.OdometerOptions{}) },
		"text: Odometer value 1000 needs more than 3 digits": func() { text.Odometer(pixel.Fixed(1000), text.OdometerOptions{Digits: 3}) },
		`pixel: micro font lacks 'É'`:                        func() { text.MicroText("é", text.MicroTextOptions{}) },
		"text: Scale 5 outside 1–4":                          func() { text.ShadowText("x", text.ShadowTextOptions{Scale: 5}) },
		"text: SevenSegment cannot show 'x'":                 func() { text.SevenSegment("x", text.SevenSegmentOptions{}) },
		"text: unknown Align 9":                              func() { text.Paragraph("x", text.ParagraphOptions{Align: 9}) },
		"pixel: MaxLines -1":                                 func() { text.Paragraph("x", text.ParagraphOptions{MaxLines: -1}) },
		"text: Heading Level 4 outside 1–3":                  func() { text.Heading("x", text.HeadingOptions{Level: 4}) },
		"text: Typewriter CPS 1001 over 1000":                func() { text.Typewriter("HI", text.TypewriterOptions{CPS: 1001}) },
	} {
		refused(t, want, view)
	}
}

func TestLaterValuesArePanics(t *testing.T) {
	seven, micro, count := ui.NewSignal("1"), ui.NewSignal("a"), ui.NewSignal(1)
	w := uitest.Open(t, 200, 100, uitest.Options{}, func() {
		text.SevenSegment(seven, text.SevenSegmentOptions{})
		text.MicroText(micro, text.MicroTextOptions{})
		text.Odometer(count.Get, text.OdometerOptions{Digits: 2})
	})
	uitest.MustPanic(t, "text: SevenSegment cannot show 'x'", func() { uitest.Set(w, seven, "x") })
	uitest.Set(w, seven, "2")
	uitest.MustPanic(t, "pixel: micro font lacks 'É'", func() { uitest.Set(w, micro, "é") })
	uitest.Set(w, micro, "b")
	uitest.MustPanic(t, "text: Odometer value -1 is negative", func() { uitest.Set(w, count, -1) })
	uitest.Set(w, count, 2)
	uitest.MustPanic(t, "text: Odometer value 100 needs more than 2 digits", func() { uitest.Set(w, count, 100) })
	uitest.Set(w, count, 3)
	w.Dots().Keep()
}

func TestNilTextsArePanics(t *testing.T) {
	for name, view := range shown {
		if name != "Highlight query" {
			refused(t, fmt.Sprintf("text: %s requires non-nil text", name), func() { view(nil) })
		}
	}
	var none func() string
	refused(t, `text: Highlight "a" query requires non-nil text`, func() { text.Highlight("a", none, text.HighlightOptions{}) })
	refused(t, `text: Link "a" url requires non-nil text`, func() { text.Link("a", none, text.LinkOptions{}) })
	refused(t, "text: Odometer requires non-nil value", func() { text.Odometer(nil, text.OdometerOptions{}) })
}

func TestSlotsAndSpeedsHaveADomain(t *testing.T) {
	const bad = pixel.Slot(pixel.Slots)
	for _, tc := range []struct {
		name string
		view func()
	}{
		{"BlinkText", func() { text.BlinkText("a", text.BlinkTextOptions{Slot: bad}) }},
		{"Code", func() { text.Code("a", text.CodeOptions{Slot: bad}) }},
		{"GradientText", func() { text.GradientText("a", text.GradientTextOptions{Bottom: bad}) }},
		{"GradientText", func() { text.GradientText("a", text.GradientTextOptions{Top: bad}) }},
		{"Heading", func() { text.Heading("a", text.HeadingOptions{Slot: bad}) }},
		{"Highlight", func() { text.Highlight("a", "", text.HighlightOptions{Mark: bad}) }},
		{"Highlight", func() { text.Highlight("a", "", text.HighlightOptions{Slot: bad}) }},
		{"Marquee", func() { text.Marquee("a", text.MarqueeOptions{Slot: bad}) }},
		{"MicroText", func() { text.MicroText("a", text.MicroTextOptions{Slot: bad}) }},
		{"OutlineText", func() { text.OutlineText("a", text.OutlineTextOptions{Slot: bad}) }},
		{"Paragraph", func() { text.Paragraph("a", text.ParagraphOptions{Slot: bad}) }},
		{"RainbowText", func() { text.RainbowText("a", text.RainbowTextOptions{Band: []pixel.Slot{pixel.Bad, bad}}) }},
		{"ScrambleText", func() { text.ScrambleText("a", text.ScrambleTextOptions{Slot: bad}) }},
		{"ShadowText", func() { text.ShadowText("a", text.ShadowTextOptions{Slot: bad}) }},
		{"ShakeText", func() { text.ShakeText("a", text.ShakeTextOptions{Slot: bad}) }},
		{"Typewriter", func() { text.Typewriter("a", text.TypewriterOptions{Slot: bad}) }},
		{"WaveText", func() { text.WaveText("a", text.WaveTextOptions{Slot: bad}) }},
	} {
		refused(t, fmt.Sprintf(`text: %s "a" invalid slot 16 (0 to 15)`, tc.name), tc.view)
	}
	refused(t, `text: SevenSegment "1" invalid slot 16 (0 to 15)`, func() { text.SevenSegment("1", text.SevenSegmentOptions{Slot: bad}) })
	refused(t, `text: Odometer "1" invalid slot 16 (0 to 15)`, func() { text.Odometer(pixel.Fixed(1), text.OdometerOptions{Slot: bad}) })
	refused(t, `text: BlinkText "a" invalid fps 3 (4 to 15)`, func() { text.BlinkText("a", text.BlinkTextOptions{FPS: 3}) })
	refused(t, `text: ScrambleText "a" invalid fps 16 (4 to 15)`, func() { text.ScrambleText("a", text.ScrambleTextOptions{FPS: 16}) })
}
