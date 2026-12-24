package tabletop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MeepleOptions struct {
	// Player picks its color, 0 to 5.
	Player int
	// Empty leaves the slot open.
	Empty func() bool
}

// Meeple is a player's token, standing in its slot.
func Meeple(text string, o MeepleOptions) ui.Element {
	k := pixel.K()
	if o.Player < 0 || o.Player >= len(players) {
		panic(fmt.Sprintf("tabletop: Meeple player %d", o.Player))
	}
	empty := pixel.Flag(o.Empty)
	e := ui.Box().Style(s.Width(k.D(data.SlotSize)), s.Height(k.D(data.SlotSize))).Role(ui.RoleImage).Label(text).Description(func() string {
		if empty.Get() {
			return k.Msg("empty")
		}
		return ""
	})
	pixel.Paint(k, e, func(g pixel.Canvas) {
		// Slots look alike everywhere: an empty item slot holds it.
		data.DrawSlot(g, 0, 0, data.Item{}, data.ItemSlotOptions{})
		if empty.Peek() {
			return
		}
		at := (data.SlotSize - 12) / 2
		for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			g.Silhouette(at+d[0], at+d[1], icon.Meeple, 0, pixel.Edge, 1)
		}
		g.Sprite(at, at, icon.Meeple, 0, players[o.Player], 1)
	}, func() { empty.Get() })
	return e
}
