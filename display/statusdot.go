package display

import (
	"cmp"
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type Status uint8

const (
	Online Status = iota
	Away
	Busy
	Offline
)

var (
	statusSlots = [...]pixel.Slot{Online: pixel.Good, Away: pixel.Warn, Busy: pixel.Bad, Offline: pixel.Faint}
	statusKeys  = [...]string{Online: "online", Away: "away", Busy: "busy", Offline: "offline"}
)

type StatusDotOptions struct {
	// Live makes an online dot blink.
	Live  bool
	Label string
}

// StatusDot is a 7-dot status light.
func StatusDot(status func() Status, o StatusDotOptions) ui.Element {
	if status == nil {
		panic(missing(who("StatusDot", o.Label), "status"))
	}
	k := pixel.K()
	now := ui.NewMemo(func() Status {
		s := status()
		if int(s) >= len(statusSlots) {
			panic(fmt.Sprintf("display: unknown Status %d", s))
		}
		return s
	})
	label := func() string { return cmp.Or(o.Label, k.Msg(statusKeys[now.Get()])) }
	return art(k, label, k.D(7), k.D(7), func(g pixel.Canvas) {
		s := now.Peek()
		g.Disc(3, 3, 3, pixel.Edge)
		if !(o.Live && s == Online && g.Step(4)%4 >= 2) {
			g.Disc(3, 3, 2, statusSlots[s])
			g.Dot(2, 2, pixel.Lit)
		}
	}, func() { now.Get() })
}
