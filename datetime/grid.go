package datetime

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// cell is a day's square in dots.
const cell = pixel.LineHeight

// look is how one day of a month grid draws.
type look struct{ chosen, between bool }

// addMonths moves t n months, keeping the day inside.
func addMonths(t time.Time, n int) time.Time {
	y, m, d := t.Date()
	first := time.Date(y, m+time.Month(n), 1, 0, 0, 0, 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return onDay(t, time.Date(first.Year(), first.Month(), min(d, last), 0, 0, 0, 0, t.Location()))
}

// firstCell is the grid's first day, a Sunday.
func firstCell(cur time.Time) time.Time {
	y, m, _ := cur.Date()
	first := time.Date(y, m, 1, 0, 0, 0, 0, cur.Location())
	return first.AddDate(0, 0, -int(first.Weekday()))
}

// month moves cur by keys; clicks, Enter and Space pick.
func month(text string, cur *ui.Signal[time.Time], mark func(time.Time) look, reads func(), done func(changed, picked bool)) (root, grid ui.Element) {
	k := pixel.K()
	set := func(to time.Time, picked bool) {
		changed := !to.Equal(cur.Peek())
		cur.Set(to)
		if changed || picked {
			done(changed, picked)
		}
	}
	root = ui.Column().Style(style.Gap(k.D(2))).Role(ui.RoleGroup).Label(text)
	root.Children(func() {
		title := func() string {
			d := cur.Get()
			return fmt.Sprintf("%s %d", monthName(k, d.Month()), d.Year())
		}
		pager(title, 7*cell, func(d int) { set(addMonths(cur.Peek(), d), false) })
		names := weekdays(k)
		head := ui.Box().Role(ui.RoleNone).Style(style.Width(k.D(7*cell)), style.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, head, func(g pixel.Canvas) {
			for i, n := range names {
				// Micro letters leave room between two-letter names.
				if pixel.MicroOK(n) {
					g.Micro(i*cell+(cell-pixel.MicroWidth(n))/2, 6, n, pixel.Faint, 1)
				} else {
					g.Text(i*cell+(cell-pixel.Measure(n))/2, 0, n, pixel.Faint, 1)
				}
			}
		}, nil)
		grid = pixel.Shell(ui.Box().Focusable().Role(ui.RoleTable).Label(text))
		grid.Style(style.Width(k.D(7*cell)), style.Height(k.D(6*cell)))
		grid.Description(func() string { return cur.Get().Format("2006-01-02") })
		grid.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			at := cur.Peek()
			head := at.AddDate(0, 0, 1-at.Day())
			switch ev.Key {
			case ui.KeyLeft:
				set(at.AddDate(0, 0, -1), false)
			case ui.KeyRight:
				set(at.AddDate(0, 0, 1), false)
			case ui.KeyUp:
				set(at.AddDate(0, 0, -7), false)
			case ui.KeyDown:
				set(at.AddDate(0, 0, 7), false)
			case ui.KeyPageUp:
				set(addMonths(at, -1), false)
			case ui.KeyPageDown:
				set(addMonths(at, 1), false)
			case ui.KeyHome:
				set(head, false)
			case ui.KeyEnd:
				set(addMonths(head, 1).AddDate(0, 0, -1), false)
			case ui.KeyEnter, ui.KeySpace:
				set(at, true)
			default:
				return false
			}
			return true
		})
		grid.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 {
				return
			}
			if col, row := int(ev.X/k.D(cell)), int(ev.Y/k.D(cell)); col < 7 && row < 6 {
				set(onDay(cur.Peek(), firstCell(cur.Peek()).AddDate(0, 0, row*7+col)), true)
			}
		})
		el, now := grid, today()
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st, at, day0 := g.State(el), cur.Peek(), firstCell(cur.Peek())
			for i := range 42 {
				day, x, y := day0.AddDate(0, 0, i), i%7*cell, i/7*cell
				lk, ink := mark(day), pixel.Ink
				if day.Month() != at.Month() {
					ink = pixel.Faint
				}
				if lk.between {
					g.Veil(x, y, cell, cell, pixel.Accent, 4)
				}
				if lk.chosen {
					g.Frame(x, y, cell, cell, pixel.Sunken, pixel.Well)
				}
				n := strconv.Itoa(day.Day())
				g.Text(x+(cell-pixel.Measure(n))/2, y, n, ink, 1)
				if sameDay(day, now.Peek()) {
					g.HLine(x+3, y+cell-2, cell-6, pixel.Accent)
				}
				if st.Focus && sameDay(day, at) {
					g.Rect(x, y, cell, 1, pixel.Accent)
					g.Rect(x, y+cell-1, cell, 1, pixel.Accent)
					g.Rect(x, y, 1, cell, pixel.Accent)
					g.Rect(x+cell-1, y, 1, cell, pixel.Accent)
				}
			}
			g.Finish(st)
		}, func() {
			cur.Get()
			now.Get()
			if reads != nil {
				reads()
			}
		})
	})
	return root, grid
}

// pager heads a grid: ◀ title ▶ call turn.
func pager(title func() string, w int, turn func(d int)) {
	k := pixel.K()
	arrow := func(sp *pixel.Sprite, name string, d int) {
		input.IconButton(func() *pixel.Sprite { return sp }, name, func() { turn(d) }, input.IconButtonOptions{Size: input.Small})
	}
	ui.Row().Style(style.Width(k.D(w)), style.Align(style.Center)).Children(func() {
		arrow(icon.ChevronLeft, k.Msg("prev"), -1)
		ui.Row().Style(style.Grow(1), style.Justify(style.Center)).Children(func() { pixel.Text(title, pixel.TextOptions{}) })
		arrow(icon.ChevronRight, k.Msg("next"), 1)
	})
}
