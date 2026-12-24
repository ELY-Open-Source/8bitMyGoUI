package game

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Member is a party member: portrait, HP and MP.
type Member struct {
	ID                   string
	Name                 string
	Portrait             *pixel.Sprite
	HP, MaxHP, MP, MaxMP int
}

func memberID(m Member) string { return m.ID }

type PartyFramesOptions struct{}

// PartyFrames stacks member cards; a fallen member greys out.
func PartyFrames[V ui.ListValue[Member]](text string, members V, o PartyFramesOptions) ui.Element {
	k := pixel.K()
	all := followed(reader[Member]("PartyFrames", text, members), func(list []Member) {
		unique("PartyFrames", text, list, memberID)
		for _, m := range list {
			if m.Portrait == nil {
				panic(fmt.Sprintf("game: member %q has no portrait", m.Name))
			}
		}
	})
	all.Peek()
	root := ui.Column().Style(style.Gap(k.D(3)), style.Align(style.Start)).Role(ui.RoleGroup).Label(text)
	return root.Children(func() {
		each(all, memberID, func(id string, m *ui.Memo[Member]) {
			down := func() bool { return m.Get().HP == 0 }
			card := ui.Row().Style(style.Gap(k.D(4)), style.Padding(k.D(3)), style.Align(style.Center)).
				Role(ui.RoleGroup).Label(func() string { return m.Get().Name })
			pixel.Paint(k, card, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face) }, func() {})
			card.Children(func() {
				face := ui.Box()
				sized(k, face, func() int { return 28 }, func() int { return 28 })
				pixel.Paint(k, face, func(g pixel.Canvas) {
					now := m.Peek()
					g.Frame(0, 0, 28, 28, pixel.Sunken, pixel.Well)
					if now.HP == 0 {
						g.Silhouette(2, 2, now.Portrait, 0, pixel.Shade, 2)
						return
					}
					g.Sprite(2, 2, now.Portrait, 0, pixel.Ink, 2)
				}, func() { m.Get() })
				ui.Column().Style(style.Gap(k.D(1))).Children(func() {
					pixel.Text(func() string { return m.Get().Name }, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
						if down() {
							return pixel.Faint
						}
						return pixel.Ink
					}})
					HealthBar("HP", func() int { return m.Get().HP }, func() int { return m.Get().MaxHP }, HealthBarOptions{Width: 72})
					ManaBar("MP", func() int { return m.Get().MP }, func() int { return m.Get().MaxMP }, ManaBarOptions{Width: 72})
				})
			})
		})
	})
}

// each makes a row per ID, whose item follows.
func each[T comparable](all *ui.Memo[[]T], id func(T) string, row func(string, *ui.Memo[T])) {
	ids := ui.NewMemoFunc(func() []string {
		var out []string
		for _, it := range all.Get() {
			out = append(out, id(it))
		}
		return out
	}, slices.Equal[[]string])
	pixel.For(ids, func(s string) string { return s }, func(s string) {
		var last T
		row(s, ui.NewMemo(func() T {
			list := all.Get()
			// A row on its way out keeps its item.
			if i := place(list, s, id); i >= 0 {
				last = list[i]
			}
			return last
		}))
	})
}
