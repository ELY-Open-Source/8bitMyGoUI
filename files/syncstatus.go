package files

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// SyncState is where a sync stands.
type SyncState int

const (
	Synced SyncState = iota
	Syncing
	SyncFailed
)

type SyncStatusOptions struct{}

var (
	cloud = pixel.MustSprite(`
		....eeee....
		..eellllee..
		.ellllllllle
		elllllllllle
		elllllllllle
		elllllllllle
		.eeeeeeeeee.`)
	tick = pixel.MustSprite(`
		.......
		......g
		.....gg
		g...gg.
		gg.gg..
		.ggg...
		..g....`)
	// Four quarter turns of a round arrow.
	turning = pixel.MustSprite(`
		..ccc..
		.c...c.
		c....cc
		c...ccc
		c......
		.c...c.
		..ccc..

		..ccc..
		.c...c.
		c.....c
		c.....c
		c..c..c
		.c.ccc.
		...cc..

		..ccc..
		.c...c.
		......c
		ccc...c
		cc....c
		.c...c.
		..ccc..

		..cc...
		.ccc.c.
		c..c..c
		c.....c
		c.....c
		.c...c.
		..ccc..`)
	bang = pixel.MustSprite(`
		..rrr..
		.rrlrr.
		rrrlrrr
		rrrlrrr
		rrrrrrr
		.rrlrr.
		..rrr..`)
)

var syncs = [...]struct {
	msg  string
	ink  pixel.Slot
	mark *pixel.Sprite
}{
	{"synced", pixel.Faint, tick}, {"syncing", pixel.Ink, turning}, {"sync_failed", pixel.Bad, bang},
}

// SyncStatus is a cloud: synced, syncing (arrows turning) or failed.
func SyncStatus(state func() SyncState, o SyncStatusOptions) ui.Element {
	needPart("SyncStatus", "state", state)
	k := pixel.K()
	now := ui.NewMemo(func() SyncState {
		v := state()
		if v < Synced || v > SyncFailed {
			panic(fmt.Sprintf("files: SyncStatus state %d", v))
		}
		return v
	})
	now.Peek()
	say := func() string { return k.Msg(syncs[now.Get()].msg) }
	el := ui.Box().Style(s.Width(func() float32 { return k.D(16 + pixel.Measure(say())) }), s.Height(k.D(16))).
		Role(ui.RoleStatus).Label(say)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		at := now.Peek()
		v := syncs[at]
		g.Sprite(0, 3, cloud, 0, pixel.Ink, 1)
		// Syncing is work, so it turns under Reduce Motion.
		frame := 0
		if at == Syncing {
			frame = g.Busy(4) % 4
		}
		g.Sprite(7, 8, v.mark, frame, pixel.Ink, 1)
		g.Text(16, 0, k.Msg(v.msg), v.ink, 1)
	}, func() { now.Get() })
	return el
}
