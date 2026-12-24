package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// coachWidth is the bubble's text width in dots.
const coachWidth = 140

// Coachmark points a bubble at target: step count, NEXT ▶.
func Coachmark[M ui.StringValue](target ui.Element, message M, step, steps func() int, onNext func()) ui.Element {
	need("Coachmark", "message", message)
	words := pixel.Str(message)
	who := named("Coachmark", words.Peek())
	need(who, "step", step)
	need(who, "steps", steps)
	need(who, "onNext", onNext)
	if !target.Valid() {
		need(who, "target", nil)
	}
	k := pixel.K()
	count := ui.NewMemo(func() string {
		at, of := step(), steps()
		if at < 1 || at > of {
			panic(fmt.Sprintf("overlay: Coachmark step %d of %d", at, of))
		}
		return fmt.Sprintf("%d/%d", at, of)
	})
	count.Peek()
	return bubble(target, 0, nil, func() {
		ui.Column().Style(s.Width(k.D(coachWidth)), s.Gap(k.D(4))).Role(ui.RoleGroup).Label(words).Children(func() {
			text.Paragraph(words, text.ParagraphOptions{})
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				text.MicroText(count, text.MicroTextOptions{Slot: pixel.Faint})
				ui.Box().Style(s.Grow(1))
				input.Button(k.Msg("next_step"), func() {
					if k.Inert().Peek() {
						return
					}
					slog.Debug("8bit: coachmark next", "step", step(), "steps", steps())
					onNext()
				}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)})
			})
		})
	})
}
