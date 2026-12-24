package game

import (
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Line is a battle log line; Slot zero is Ink.
type Line struct {
	Text string
	Slot pixel.Slot
}

type BattleLogOptions struct {
	// Width and Height are dots; zeros mean 180 by 68.
	Width, Height int
}

// BattleLog keeps the newest lines last; old ones roll off.
func BattleLog[V ui.ListValue[Line]](text string, lines V, o BattleLogOptions) ui.Element {
	k := pixel.K()
	all := followed(reader[Line]("BattleLog", text, lines), func([]Line) {})
	w, h := pixel.Or("BattleLog Width", o.Width, 180), pixel.Or("BattleLog Height", o.Height, 68)
	n := (h - 4) / pixel.LineHeight
	if n < 1 {
		panic("game: BattleLog is shorter than a line")
	}
	el := ui.Box().Role(ui.RoleStatus).Label(text).Description(func() string {
		if l := all.Get(); len(l) > 0 {
			return l[len(l)-1].Text
		}
		return ""
	})
	sized(k, el, func() int { return w }, func() int { return h })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		lines := all.Peek()
		shown := lines[max(0, len(lines)-n):]
		g.Frame(0, 0, w, h, pixel.Sunken, pixel.Well)
		g.Clip(2, 2, w-4, h-4, func() {
			for i, l := range shown {
				g.Text(4, h-2-(len(shown)-i)*pixel.LineHeight, l.Text, l.Slot, 1)
			}
		})
	}, func() { all.Get() })
	return el
}
