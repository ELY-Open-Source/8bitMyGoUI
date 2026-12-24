package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// KeyHint pairs a control with what it does.
type KeyHint struct {
	ID, Key, Action string
}

type KeyHintsOptions struct{}

// KeyHints shows controls, as Ⓐ CONFIRM Ⓑ BACK.
func KeyHints[V ui.ListValue[KeyHint]](hints V, o KeyHintsOptions) ui.Element {
	need("KeyHints", "hints", hints)
	k := pixel.K()
	read := listOf[KeyHint](hints)
	list := ui.NewMemoFunc(func() []KeyHint {
		l := read()
		ids := make([]string, len(l))
		for i, h := range l {
			ids[i] = h.ID
		}
		checkIDs("KeyHints", ids)
		return l
	}, nil)
	row := ui.Row().Style(s.Gap(k.D(10)), s.Padding(k.D(3), k.D(6)), s.Align(s.Center)).Role(ui.RoleGroup)
	pixel.Paint(k, row, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Flat, pixel.Face) }, nil)
	row.Children(func() {
		pixel.For(list, func(h KeyHint) string { return h.ID }, func(first KeyHint) {
			hint := ui.NewMemo(func() KeyHint {
				for _, h := range list.Get() {
					if h.ID == first.ID {
						return h
					}
				}
				return first
			})
			key := ui.NewMemo(func() string { return hint.Get().Key })
			action := ui.NewMemo(func() string { return hint.Get().Action })
			ui.Row().Style(s.Gap(k.D(3)), s.Align(s.Center)).Role(ui.RoleText).Label(func() string { return key.Get() + " " + action.Get() }).Children(func() {
				pixel.Show(func() bool { return len([]rune(key.Get())) == 1 && pixel.MicroOK(key.Get()) }, func() {
					cap := ui.Box().Style(s.Size(k.D(11), s.Length(k.D(11))))
					pixel.Paint(k, cap, func(g pixel.Canvas) {
						g.Disc(5, 5, 5, pixel.Ink)
						g.Micro((11-pixel.MicroWidth(key.Peek()))/2, (11-pixel.MicroHeight)/2, key.Peek(), pixel.Back, 1)
					}, func() { key.Get() })
				}, func() {
					text.Kbd(key, text.KbdOptions{})
				})
				pixel.Text(action, pixel.TextOptions{})
			})
		})
	})
	return row
}
