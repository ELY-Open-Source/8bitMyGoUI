package chat

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Reaction is an emoji count; Mine marks your own.
type Reaction struct {
	ID    string
	Emoji string
	Count int
	Mine  bool
}

type ReactionsOptions struct {
	// OnToggle hears the chip toggled.
	OnToggle func(id string)
}

func reactionID(r Reaction) string { return r.ID }

// Reactions shows emoji chips with counts; a click toggles yours.
func Reactions(text string, rs *ui.Signal[[]Reaction], o ReactionsOptions) ui.Element {
	need("Reactions", text, "rs signal", rs)
	k := pixel.K()
	checked := func() []Reaction {
		all := rs.Get()
		for _, r := range all {
			if r.Count < 0 || r.Mine && r.Count == 0 {
				panic(fmt.Sprintf("chat: reaction %q counts %d, mine %v", r.Emoji, r.Count, r.Mine))
			}
			emoji(r.Emoji)
		}
		return all
	}
	root := ui.Row().Style(style.Gap(k.D(2))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(text)
	toggle := func(id string, mine bool) {
		all := slices.Clone(rs.Peek())
		i := slices.IndexFunc(all, func(r Reaction) bool { return r.ID == id })
		if i < 0 || all[i].Mine == mine {
			return
		}
		all[i].Mine = mine
		if mine {
			all[i].Count++
		} else {
			all[i].Count--
		}
		rs.Set(all)
		slog.Debug("8bit: reaction toggled", "label", text, "emoji", all[i].Emoji, "mine", mine)
		root.SetChanged()
		if o.OnToggle != nil {
			o.OnToggle(id)
		}
	}
	return root.Children(func() {
		pixel.For(func() []string { return unique("Reactions", text, checked(), reactionID) }, same, func(id string) {
			item := ui.NewMemo(func() Reaction { return find(rs.Get(), reactionID, id) })
			mine := ui.NewMemo(func() bool { return item.Get().Mine })
			on := ui.NewSignal(mine.Peek())
			ui.Watch(mine.Get, func(v, _ bool) { on.Set(v) })
			el := pixel.Shell(ui.ToggleBase(on).Label(ui.NewMemo(func() string { return fmt.Sprintf("%s %d", item.Get().Emoji, item.Get().Count) })))
			el.Style(style.Width(func() float32 { return k.D(20 + pixel.MicroWidth(strconv.Itoa(item.Get().Count))) }), style.Height(k.D(16)))
			el.OnChange(func() { toggle(id, on.Peek()) })
			pixel.Paint(k, el, func(g pixel.Canvas) {
				r := item.Peek()
				if r.Emoji == "" {
					return
				}
				art := emoji(r.Emoji)
				fill, ink := pixel.Face, pixel.Ink
				if r.Mine {
					fill, ink = pixel.Accent, pixel.AccentInk
				}
				g.Frame(0, 0, g.W, g.H, pixel.Notched, fill)
				g.Sprite(2, 2, art.sp, 0, art.ink, 1)
				g.Micro(16, 6, strconv.Itoa(r.Count), ink, 1)
				g.Finish(g.State(el))
			}, func() { item.Get() })
		})
	})
}
