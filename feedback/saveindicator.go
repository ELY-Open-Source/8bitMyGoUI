package feedback

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SaveIndicatorOptions struct{}

// spin is the floppy's width, frame by frame.
var spin = [4]int{12, 8, 2, 8}

// SaveIndicator spins a floppy while saving, then shows SAVED ✓.
func SaveIndicator[V ui.BoolValue](saving V, o SaveIndicatorOptions) ui.Element {
	need("SaveIndicator", "saving", saving)
	k, busy := pixel.K(), pixel.Bool(saving)
	ever := ui.NewSignal(false)
	ui.Watch(busy.Get, func(on, _ bool) {
		if on {
			ever.Set(true)
		}
	})
	word := ui.NewMemo(func() string {
		if busy.Get() {
			return k.Msg("saving") + "…"
		}
		return k.Msg("saved")
	})
	ink := func(*pixel.Palette) pixel.Slot {
		if busy.Get() {
			return pixel.Faint
		}
		return pixel.Good
	}
	return ui.Box().Children(func() {
		pixel.Show(ever, func() {
			ui.Row().Role(ui.RoleStatus).Label(word).Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
				disk := ui.Box().Style(size(k, 12, 12))
				pixel.Paint(k, disk, func(g pixel.Canvas) {
					if !busy.Peek() {
						g.Sprite(0, 0, icon.Check, 0, pixel.Good, 1)
						return
					}
					// A coin spin: columns squeeze in, crisp.
					w := spin[g.Busy(8)%4]
					x0 := (12 - w) / 2
					for x := range w {
						sx := x * 12 / w
						g.Clip(x0+x, 0, 1, 12, func() { g.Sprite(x0+x-sx, 0, icon.Save, 0, pixel.Info, 1) })
					}
				}, func() { busy.Get() })
				pixel.Text(word, pixel.TextOptions{Pick: ink})
			})
		})
	})
}
