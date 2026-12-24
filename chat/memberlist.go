package chat

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Member is a name and how present they are.
type Member struct {
	ID     string
	Name   string
	Status display.Status
}

type MemberListOptions struct {
	// Width is in dots; zero means 140.
	Width int
}

// MemberList groups members online and offline, with status dots.
func MemberList[V ui.ListValue[Member]](text string, members V, o MemberListOptions) ui.Element {
	need("MemberList", text, "members", members)
	k := pixel.K()
	w := pixel.Or("MemberList Width", o.Width, 140)
	all := reader[Member](members)
	id := func(m Member) string { return m.ID }
	// Twins may fall into different groups.
	read := func() []Member {
		ms := all()
		unique("MemberList", text, ms, id)
		return ms
	}
	return ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(2))).Role(ui.RoleList).Label(text).Children(func() {
		for _, g := range []struct {
			key     string
			offline bool
			ink     pixel.Slot
		}{{"online", false, pixel.Ink}, {"offline", true, pixel.Faint}} {
			group := func() (ms []Member) {
				for _, m := range read() {
					if (m.Status == display.Offline) == g.offline {
						ms = append(ms, m)
					}
				}
				return ms
			}
			pixel.Show(ui.NewMemo(func() bool { return len(group()) > 0 }), func() {
				pixel.Text(func() string { return fmt.Sprintf("%s · %d", k.Msg(g.key), len(group())) }, pixel.TextOptions{Slot: pixel.Faint})
				pixel.For(group, id, func(m Member) {
					ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center), style.Padding(0, 0, 0, k.D(4))).Children(func() {
						display.StatusDot(pixel.Fixed(m.Status), display.StatusDotOptions{})
						pixel.Text(line(m.Name, w-15), pixel.TextOptions{Slot: g.ink})
					})
				})
			})
		}
	})
}
