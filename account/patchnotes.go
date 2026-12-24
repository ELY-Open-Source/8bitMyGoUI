package account

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Patch is a version's changes, by kind.
type Patch struct {
	Version               string
	Added, Fixed, Changed []string
}

type PatchNotesOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

// PatchNotes lists versions, each line tagged ADDED, FIXED or CHANGED.
func PatchNotes(title string, patches []Patch, o PatchNotesOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("PatchNotes Width", o.Width, 240)
	// Tags draw in the main font, so any locale reads.
	tw := 0
	for _, key := range []string{"added", "fixed", "changed"} {
		tw = max(tw, pixel.Measure(k.Msg(key))+6)
	}
	return ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(3))).Role(ui.RoleGroup).Label(title).Children(func() {
		for i, pt := range patches {
			if i > 0 {
				ui.Box().Style(s.Height(k.D(4)))
			}
			text.ShadowText(pt.Version, text.ShadowTextOptions{Slot: pixel.Accent})
			for _, kind := range []struct {
				key   string
				slot  pixel.Slot
				lines []string
			}{{"added", pixel.Good, pt.Added}, {"fixed", pixel.Info, pt.Fixed}, {"changed", pixel.Warn, pt.Changed}} {
				tag := k.Msg(kind.key)
				for _, l := range kind.lines {
					ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Role(ui.RoleText).Label(tag + ": " + l).Children(func() {
						art := ui.Box().Style(s.Width(k.D(tw)), s.Height(k.D(pixel.LineHeight)))
						pixel.Paint(k, art, func(g pixel.Canvas) {
							g.Rect(0, 0, pixel.Measure(tag)+6, pixel.LineHeight, kind.slot)
							g.Text(3, 0, tag, pixel.AccentInk, 1)
						}, nil)
						pixel.Text(l, pixel.TextOptions{Wrap: true}).Style(s.Grow(1))
					})
				}
			}
		}
	})
}
