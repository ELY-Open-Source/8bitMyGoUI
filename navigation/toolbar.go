package navigation

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ToolbarOptions struct{}

// Toolbar holds tool buttons as one Tab stop; arrows move.
func Toolbar(text string, o ToolbarOptions, content func()) ui.Element {
	needs("Toolbar", text, content != nil, "non-nil content")
	k := pixel.K()
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(k.D(2)), style.Padding(k.D(3)), style.Align(style.Center)).
		Role(ui.RoleToolbar).Label(text).FocusGroup(ui.Horizontal)
	pixel.Paint(k, root, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face) }, nil)
	return root.Children(content)
}
