package datetime

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// day is a week strip cell in dots.
const dayW, dayH = 22, 2 * pixel.LineHeight

// WeekStrip shows date's week; Left and Right step days.
func WeekStrip(text string, date *ui.Signal[time.Time]) ui.Element {
	needs("WeekStrip", text, "date signal", date)
	k := pixel.K()
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	set := func(to time.Time) {
		if to.Equal(date.Peek()) {
			return
		}
		date.Set(to)
		slog.Debug("8bit: week strip", "label", text, "date", to.Format("2006-01-02"))
		el.SetChanged()
	}
	sunday := func() time.Time { return date.Peek().AddDate(0, 0, -int(date.Peek().Weekday())) }
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			set(date.Peek().AddDate(0, 0, -1))
		case ui.KeyRight:
			set(date.Peek().AddDate(0, 0, 1))
		case ui.KeyEnter, ui.KeySpace:
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.Y >= k.D(dayH) {
			return
		}
		if i := int(ev.X / k.D(dayW)); i < 7 {
			set(sunday().AddDate(0, 0, i))
		}
	})
	el.Description(func() string { return date.Get().Format("2006-01-02") })
	el.Style(style.Width(k.D(7*dayW)), style.Height(k.D(dayH)))
	names, now := weekdays(k), today()
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, first := g.State(el), sunday()
		for i := range 7 {
			d, x := first.AddDate(0, 0, i), i*dayW
			if sameDay(d, date.Peek()) {
				g.Frame(x, 0, dayW, dayH, pixel.Sunken, pixel.Well)
			}
			n := strconv.Itoa(d.Day())
			g.Text(x+(dayW-pixel.Measure(names[i]))/2, 0, names[i], pixel.Faint, 1)
			g.Text(x+(dayW-pixel.Measure(n))/2, pixel.LineHeight-2, n, pixel.Ink, 1)
			if sameDay(d, now.Peek()) {
				g.HLine(x+4, dayH-2, dayW-8, pixel.Accent)
			}
		}
		g.Finish(st)
	}, func() {
		date.Get()
		now.Get()
	})
	return el
}
