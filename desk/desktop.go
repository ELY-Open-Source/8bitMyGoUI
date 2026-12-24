package desk

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DesktopOptions struct {
	// Wallpaper follows; nil is Checks.
	Wallpaper func() Wallpaper
	// Width and Height are dots; zeros mean 320 by 200.
	Width, Height int
}

// Desktop lays icons down a dithered wallpaper, column by column.
func Desktop(text string, o DesktopOptions, icons func()) ui.Element {
	k := pixel.K()
	need(icons != nil, "Desktop", text, "non-nil icons")
	wp := pixel.Flag(o.Wallpaper)
	ui.Effect(func() { wp.Get().name(k) })
	w, h := pixel.Or("Desktop Width", o.Width, 320), pixel.Or("Desktop Height", o.Height, 200)
	root := ui.Column().Style(style.Width(k.D(w)), style.Height(k.D(h)), style.Wrap(true), style.AlignContent(style.Start), style.Padding(k.D(4)), style.Gap(k.D(2)), style.Overflow(style.Clip)).
		FocusGroup(ui.Horizontal | ui.Vertical).Role(ui.RoleGroup).Label(text)
	pixel.Paint(k, root, func(g pixel.Canvas) {
		paper(g, 0, 0, w, h, wp.Peek())
	}, func() { wp.Get() })
	return root.Children(icons)
}
