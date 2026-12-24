package input

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RatingOptions struct {
	// Max is the number of marks; zero means 5.
	Max int
	// Hearts draws hearts instead of stars.
	Hearts bool
}

// Rating sets value by click or arrows; reclicking clears.
func Rating(text string, value *ui.Signal[int], o RatingOptions) ui.Element {
	needs("Rating", text, "value signal", value)
	n := pixel.Or("Rating Max", o.Max, 5)
	full, empty := icon.Star, icon.StarEmpty
	if o.Hearts {
		full, empty = icon.Heart, icon.HeartEmpty
	}
	k, row := pixel.K(), ui.Row()
	row.Role(ui.RoleRadioGroup).Label(text).FocusGroup(ui.Horizontal).Style(style.Gap(k.D(1)))
	row.Description(func() string { return fmt.Sprintf("%d/%d", value.Get(), n) })
	set := func(v int) {
		if v == value.Peek() {
			return
		}
		value.Set(v)
		slog.Debug("8bit: rating", "label", text, "value", v)
		row.SetChanged()
	}
	marks := make([]ui.Element, n)
	row.Children(func() {
		for i := 1; i <= n; i++ {
			el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleRadio).Label(fmt.Sprintf("%d/%d", i, n)))
			marks[i-1] = el
			el.Checked(func() bool { return value.Get() == i })
			el.Style(style.Size(k.D(full.W+2), style.Length(k.D(full.H+2))))
			el.OnClick(func() {
				if value.Peek() == i {
					set(0)
					return
				}
				set(i)
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				sp, ink := empty, pixel.Faint
				if i <= value.Peek() {
					sp, ink = full, pixel.Accent
				}
				g.Sprite(1, 1, sp, 0, ink, 1)
				g.Finish(g.State(el))
			}, func() { value.Get() })
		}
	})
	type focus struct {
		at      int
		visible bool
	}
	// Arrow moves show focus and choose; clicks toggle.
	ui.Watch(func() (f focus) {
		for i, el := range marks {
			if el.Focused() {
				f.at = i + 1
			}
			f.visible = el.FocusVisible() || f.visible
		}
		return f
	}, func(now, was focus) {
		if now.visible && now.at > 0 && was.at > 0 && now.at != was.at {
			set(now.at)
		}
	})
	return row
}
