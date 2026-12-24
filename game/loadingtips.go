package game

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LoadingTipsOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// tipTurn is how long a tip shows.
const tipTurn = 4 * time.Second

// LoadingTips turns tips every 4 s under a progress bar.
func LoadingTips[V ui.ListValue[string], F ui.FloatValue](tips V, value F, o LoadingTipsOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("LoadingTips Width", o.Width, 200)
	read := reader[string]("LoadingTips", "", tips)
	need("LoadingTips", "", "non-nil value", value)
	if x, ok := any(tips).([]string); ok && len(x) == 0 {
		panic("game: LoadingTips has no tips")
	}
	// Tips turn on the wall clock, like a loader's dots.
	now := pixel.At(func(now time.Time) time.Time { return now.Truncate(tipTurn).Add(tipTurn) })
	tip := ui.NewMemo(func() string {
		list, turn := read(), now.Get().Truncate(tipTurn)
		if len(list) == 0 {
			return ""
		}
		return list[int(turn.Unix()/int64(tipTurn/time.Second))%len(list)]
	})
	name := k.Msg("tip")
	lines := func() []string { return pixel.Wrap(tip.Get(), w-tagW(name)-4, 3) }
	return ui.Column().Style(style.Gap(k.D(6)), style.Width(k.D(w))).Children(func() {
		feedback.Progress(k.Msg("loading"), value, feedback.ProgressOptions{Width: w - 4 - pixel.MicroWidth("100%"), Percent: true})
		el := ui.Box().Role(ui.RoleStatus).Label(func() string { return name + ": " + tip.Get() })
		sized(k, el, func() int { return w }, func() int { return len(lines()) * pixel.LineHeight })
		pixel.Paint(k, el, func(g pixel.Canvas) {
			tag(g, 0, 3, name, pixel.Accent)
			for i, l := range pixel.Wrap(tip.Peek(), w-tagW(name)-4, 3) {
				g.Text(tagW(name)+4, i*pixel.LineHeight, l, pixel.Faint, 1)
			}
		}, func() { tip.Get() })
	})
}
