package datetime

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type DigitalClockOptions struct {
	// Scale is 1–4; zero means 2.
	Scale int
}

// DigitalClock shows HH:MM:SS in seven segments; colons blink.
func DigitalClock(o DigitalClockOptions) ui.Element {
	k := pixel.K()
	sc := pixel.Or("DigitalClock Scale", o.Scale, 2)
	if sc > 4 {
		panic(fmt.Sprintf("datetime: DigitalClock Scale %d outside 1–4", sc))
	}
	now := every(time.Second, nil)
	show := func(layout string) func() string { return func() string { return now.Get().Format(layout) } }
	digits := func(layout string) { text.SevenSegment(show(layout), text.SevenSegmentOptions{Scale: sc}) }
	colon := func() {
		el := ui.Box().Role(ui.RoleNone).Style(style.Width(k.D(3*sc)), style.Height(k.D(11*sc)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			// The colon blinks each half second, unless reduced.
			if g.Step(4)%4 < 2 {
				g.Rect(sc, 3*sc, sc, sc, pixel.Bad)
				g.Rect(sc, 7*sc, sc, sc, pixel.Bad)
			}
		}, nil)
	}
	return ui.Row().Style(style.Gap(k.D(2 * sc))).Role(ui.RoleText).Label(show("15:04:05")).Children(func() {
		digits("15")
		colon()
		digits("04")
		colon()
		digits("05")
	})
}
