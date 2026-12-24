package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// QuestLog lists quests; the chosen one is tracked and detailed.
func QuestLog[V ui.ListValue[Quest]](text string, quests V, tracked *ui.Signal[string]) ui.Element {
	k := pixel.K()
	need("QuestLog", text, "non-nil tracked signal", tracked)
	read := reader[Quest]("QuestLog", text, quests)
	all := followed(read, func(list []Quest) {
		unique("QuestLog", text, list, questID)
		for _, q := range list {
			q.check()
		}
	})
	at := ui.NewMemo(func() int {
		list := all.Get()
		i := place(list, tracked.Get(), questID)
		if i < 0 && len(list) > 0 {
			panic(fmt.Sprintf("game: QuestLog tracks %d of %d", i, len(list)))
		}
		return i
	})
	if x, ok := any(quests).([]Quest); ok && len(x) == 0 {
		panic("game: QuestLog tracks -1 of 0")
	}
	at.Peek()
	// chosen is the tracked quest; none is an empty one.
	chosen := func() Quest {
		if i := at.Get(); i >= 0 {
			return all.Get()[i]
		}
		return Quest{}
	}
	// now is id's quest as it stands.
	now := func(id string) Quest {
		list := all.Get()
		if i := place(list, id, questID); i >= 0 {
			return list[i]
		}
		return Quest{}
	}
	root := ui.Row().Style(style.Gap(k.D(10)), style.Align(style.Start))
	return root.Children(func() {
		list := data.List(text, all, questID, tracked, data.ListOptions[Quest]{Height: 6 * pixel.LineHeight},
			func(q Quest) string { return q.Title }, func(q Quest) {
				id := q.ID
				ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
					box := ui.Box()
					sized(k, box, func() int { return 12 }, func() int { return 12 })
					pixel.Paint(k, box, func(g pixel.Canvas) {
						switch {
						case tracked.Peek() == id:
							g.Sprite(0, 0, icon.Flag, 0, pixel.Accent, 1)
						case now(id).done():
							g.Sprite(0, 0, icon.Check, 0, pixel.Good, 1)
						}
					}, func() {
						tracked.Get()
						now(id)
					})
					pixel.Text(func() string { return now(id).Title }, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
						if now(id).done() {
							return pixel.Faint
						}
						return pixel.Ink
					}})
				})
			})
		list.Style(style.Width(k.D(128)))
		list.OnChange(func() {
			slog.Debug("8bit: quest tracked", "label", text, "quest", now(tracked.Peek()).Title)
			root.SetChanged()
		})
		ui.Column().Style(style.Gap(k.D(2))).Children(func() {
			pixel.Text(k.Msg("tracking"), pixel.TextOptions{Slot: pixel.Faint})
			QuestTracker(chosen, QuestTrackerOptions{})
		})
	})
}
