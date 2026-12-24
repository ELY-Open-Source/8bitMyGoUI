package datetime

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// AlarmEntry is an alarm: time, days, and if it rings.
type AlarmEntry struct {
	ID           string
	Hour, Minute int
	// Days ring on, Sunday first.
	Days [7]bool
	On   bool
}

// Alarm lists alarms: time, days and a lever each.
func Alarm(text string, alarms *ui.Signal[[]AlarmEntry]) ui.Element {
	needs("Alarm", text, "alarms signal", alarms)
	k := pixel.K()
	col := ui.Column().Style(style.Gap(k.D(4))).Role(ui.RoleList).Label(text)
	names := weekdays(k)
	// Rows leave On out, so a lever keeps its focus.
	rows := ui.NewMemoFunc(func() []AlarmEntry {
		list := slices.Clone(alarms.Get())
		for i, a := range list {
			if a.Hour < 0 || a.Hour > 23 || a.Minute < 0 || a.Minute > 59 {
				panic(fmt.Sprintf("datetime: alarm %02d:%02d is no time", a.Hour, a.Minute))
			}
			list[i].On = false
		}
		return list
	}, slices.Equal[[]AlarmEntry])
	return col.Children(func() {
		pixel.For(rows, func(a AlarmEntry) string { return a.ID }, func(a AlarmEntry) {
			find := func(list []AlarmEntry) int {
				return slices.IndexFunc(list, func(b AlarmEntry) bool { return b.ID == a.ID })
			}
			rings := func() bool {
				list := alarms.Get()
				i := find(list)
				return i >= 0 && list[i].On
			}
			i := find(alarms.Peek())
			on := ui.NewSignal(i >= 0 && alarms.Peek()[i].On)
			ui.Watch(rings, func(v, _ bool) { on.Set(v) })
			at := fmt.Sprintf("%02d:%02d", a.Hour, a.Minute)
			ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Role(ui.RoleListItem).Label(at).Children(func() {
				pixel.Text(at, pixel.TextOptions{Scale: 2, Pick: func(*pixel.Palette) pixel.Slot {
					if on.Get() {
						return pixel.Ink
					}
					return pixel.Faint
				}})
				ui.Row().Style(style.Gap(k.D(3))).Children(func() {
					for d, n := range names {
						day := pixel.Faint
						if a.Days[d] {
							day = pixel.Accent
						}
						pixel.Text(n, pixel.TextOptions{Slot: day})
					}
				})
				lever := input.Switch("", on, input.SwitchOptions{Label: at})
				lever.OnChange(func() {
					list := slices.Clone(alarms.Peek())
					i := find(list)
					if i < 0 {
						return
					}
					list[i].On = on.Peek()
					alarms.Set(list)
					slog.Debug("8bit: alarm", "label", text, "at", at, "on", list[i].On)
					col.SetChanged()
				})
			})
		})
	})
}
