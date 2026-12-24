package overlay

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TooltipOptions struct{}

// tipWidth caps a tip's text in dots.
const tipWidth = 160

// Tooltip bubbles text after 500 ms, or on keyboard focus.
func Tooltip[T ui.StringValue](text T, o TooltipOptions, trigger func()) ui.Element {
	need("Tooltip", "text", text)
	words := pixel.Str(text)
	need(named("Tooltip", words.Peek()), "trigger", trigger)
	k := pixel.K()
	wrap := ui.Box()
	show := hint(wrap, 500*time.Millisecond)
	wrap.Children(trigger)
	pixel.Show(show, func() {
		bubble(wrap, 0, nil, func() {
			tip := ui.Box().Role(ui.RoleTooltip).Label(words)
			tip.Children(func() {
				pixel.Text(words, pixel.TextOptions{Wrap: true}).Style(s.Width(func() s.Length {
					return s.Length(k.D(min(pixel.Measure(words.Get()), tipWidth)))
				}))
			})
		})
	})
	return wrap
}
