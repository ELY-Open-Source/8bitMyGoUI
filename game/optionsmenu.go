package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Setting is an options row: a choice, or a level.
type Setting struct {
	ID      string
	Name    string
	Choices []string
	// Max makes a level row, 0 to Max, not Choices.
	Max   int
	Value *ui.Signal[int]
}

func settingID(s Setting) string { return s.ID }

// top is the setting's highest value.
func (s Setting) top() int {
	if s.Max > 0 {
		return s.Max
	}
	return len(s.Choices) - 1
}

// shown is the setting's value v as words.
func (s Setting) shown(v int) string {
	if s.Max > 0 {
		return fmt.Sprintf("%d/%d", v, s.Max)
	}
	return s.Choices[v]
}

// check fails on a setting with no sound value.
func (s Setting) check() {
	if (len(s.Choices) > 0) == (s.Max > 0) || s.Value == nil || s.Value.Get() < 0 || s.Value.Get() > s.top() {
		panic(fmt.Sprintf("game: setting %q needs Choices or Max, and a value in range", s.Name))
	}
}

// rowH is an options row's height in dots.
const rowH = pixel.LineHeight + 2

// OptionsMenu rows settings: Up and Down choose, ◀ ▶ change.
func OptionsMenu[V ui.ListValue[Setting]](text string, settings V, row *ui.Signal[string]) ui.Element {
	k := pixel.K()
	need("OptionsMenu", text, "non-nil row signal", row)
	all := followed(reader[Setting]("OptionsMenu", text, settings), func(list []Setting) {
		unique("OptionsMenu", text, list, settingID)
	})
	// values are each setting's, checked as they change.
	values := ui.NewMemoFunc(func() []int {
		list := all.Get()
		out := make([]int, len(list))
		for i, s := range list {
			s.check()
			out[i] = s.Value.Get()
		}
		return out
	}, nil)
	at := ui.NewMemo(func() int {
		list := all.Get()
		i := place(list, row.Get(), settingID)
		if i < 0 && len(list) > 0 {
			panic(fmt.Sprintf("game: OptionsMenu row %d of %d", i, len(list)))
		}
		return i
	})
	if x, ok := any(settings).([]Setting); ok && len(x) == 0 {
		panic("game: OptionsMenu row -1 of 0")
	}
	values.Peek()
	at.Peek()
	// cols are the arrows' and value's places in dots.
	aw := pixel.Measure("◀")
	cols := func() (ax, vx, value, bx int) {
		name := 0
		for _, s := range all.Get() {
			name = max(name, pixel.Measure(s.Name))
			value = max(value, 4*s.Max)
			for _, ch := range s.Choices {
				value = max(value, pixel.Measure(ch))
			}
		}
		ax = pixel.Hand.W + 4 + name + 10
		vx = ax + aw + 3
		return ax, vx, value, vx + value + 3
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleList).Label(text))
	changed := func(i int) {
		s := all.Peek()[i]
		slog.Debug("8bit: option", "label", text, "setting", s.Name, "value", s.shown(s.Value.Peek()))
		el.SetChanged()
	}
	step := func(i, d int) {
		s := all.Peek()[i]
		if v := s.Value.Peek() + d; v >= 0 && v <= s.top() {
			s.Value.Set(v)
			changed(i)
		}
	}
	move := func(i int) {
		if list := all.Peek(); i >= 0 && i < len(list) && list[i].ID != row.Peek() {
			row.Set(list[i].ID)
			changed(i)
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		i := at.Peek()
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyUp:
			move(i - 1)
		case ui.KeyDown:
			move(i + 1)
		case ui.KeyLeft, ui.KeyRight:
			if i >= 0 {
				d := 1
				if ev.Key == ui.KeyLeft {
					d = -1
				}
				step(i, d)
			}
		case ui.KeyEnter, ui.KeySpace:
		default:
			return false
		}
		return true
	})
	// A click picks its row; an arrow click steps too.
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 {
			return
		}
		var ax, bx int
		ui.Untrack(func() bool {
			ax, _, _, bx = cols()
			return true
		})
		dx, dy := int(ev.X/k.Dot()), int(ev.Y/k.Dot())
		if i := dy / rowH; i < len(all.Peek()) && dx < bx+aw {
			move(i)
			switch {
			case dx >= ax && dx < ax+aw:
				step(i, -1)
			case dx >= bx && dx < bx+aw:
				step(i, 1)
			}
		}
	})
	el.Description(func() string {
		i, v := at.Get(), values.Get()
		if i < 0 || i >= len(v) {
			return ""
		}
		s := all.Get()[i]
		return s.Name + ": " + s.shown(v[i])
	})
	sized(k, el, func() int { _, _, _, bx := cols(); return bx + aw }, func() int { return len(all.Get()) * rowH })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		var ax, vx, value, bx int
		ui.Untrack(func() bool {
			ax, vx, value, bx = cols()
			return true
		})
		for i, s := range all.Peek() {
			y, v := i*rowH, s.Value.Peek()
			if i == at.Peek() {
				g.Sprite(0, y+(rowH-pixel.Hand.H)/2, pixel.Hand, 0, pixel.Edge, 1)
			}
			g.Text(pixel.Hand.W+4, y, s.Name, pixel.Ink, 1)
			arrow := func(x int, glyph string, on bool) {
				ink := pixel.Faint
				if on {
					ink = pixel.Accent
				}
				g.Text(x, y, glyph, ink, 1)
			}
			arrow(ax, "◀", v > 0)
			arrow(bx, "▶", v < s.top())
			if s.Max > 0 {
				for j := range s.Max {
					if j < v {
						g.Rect(vx+j*4, y+5, 3, 7, pixel.Good)
					} else {
						g.Checker(vx+j*4, y+5, 3, 7, pixel.Shade)
					}
				}
				continue
			}
			ch := s.Choices[v]
			g.Text(vx+(value-pixel.Measure(ch))/2, y, ch, pixel.Ink, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		values.Get()
		at.Get()
	})
	return el
}
