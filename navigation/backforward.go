package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BackForwardOptions struct {
	// OnMove hears a step through the history.
	OnMove func()
}

// BackForward walks a router's history with ◀ and ▶.
func BackForward(r *ui.Router, o BackForwardOptions) ui.Element {
	k := pixel.K()
	needs("BackForward", k.Msg("history"), r != nil, "non-nil router")
	root := ui.Row().Style(style.Gap(k.D(2))).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Label(k.Msg("history"))
	step := func(art *pixel.Sprite, name string, can func() bool, go_ func()) {
		off := func() bool { return !can() }
		el := input.IconButton(pixel.Fixed(art), name, func() {
			go_()
			slog.Debug("8bit: history", "path", r.Path())
			if o.OnMove != nil {
				o.OnMove()
			}
		}, input.IconButtonOptions{Size: input.Small}).Disabled(ui.NewMemo(off))
		pixel.Park(el, off)
	}
	root.Children(func() {
		step(icon.ChevronLeft, k.Msg("back"), r.CanGoBack, r.Back)
		step(icon.ChevronRight, k.Msg("forward"), r.CanGoForward, r.Forward)
	})
	return root
}
