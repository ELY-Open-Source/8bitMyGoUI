package game

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Attribute is a stat raised at a level up.
type Attribute struct {
	ID   string
	Name string
	Base int
	// Added is the points put in it this time.
	Added int
}

func attributeID(a Attribute) string { return a.ID }

type LevelUpScreenOptions struct {
	// OnDone hears DONE.
	OnDone func()
}

// back is ◀, the triangle icon turned around.
var back = icon.TriangleRight.Mirror()

// LevelUpScreen spends points on attributes with ◀ ▶, then DONE.
func LevelUpScreen(title string, attrs *ui.Signal[[]Attribute], points *ui.Signal[int], o LevelUpScreenOptions) ui.Element {
	k := pixel.K()
	need("LevelUpScreen", title, "non-nil attrs signal", attrs)
	need("LevelUpScreen", title, "non-nil points signal", points)
	left := ui.NewMemo(func() int {
		p := points.Get()
		if p < 0 {
			panic(fmt.Sprintf("game: LevelUpScreen has %d points", p))
		}
		return p
	})
	left.Peek()
	all := followed(attrs.Get, func(list []Attribute) {
		unique("LevelUpScreen", title, list, attributeID)
		for _, a := range list {
			if a.Base < 0 || a.Added < 0 {
				panic(fmt.Sprintf("game: attribute %q is %d%+d", a.Name, a.Base, a.Added))
			}
		}
	})
	all.Peek()
	col := ui.Column().Style(style.Gap(k.D(4))).Role(ui.RoleGroup).Label(title)
	// spend moves d points into the attribute.
	spend := func(id string, d int) {
		list := slices.Clone(attrs.Peek())
		i := place(list, id, attributeID)
		if i < 0 || d > 0 && points.Peek() == 0 || d < 0 && list[i].Added == 0 {
			return
		}
		list[i].Added += d
		attrs.Set(list)
		points.Set(points.Peek() - d)
		slog.Debug("8bit: level up", "label", title, "points", points.Peek())
		col.SetChanged()
	}
	return col.Children(func() {
		ui.Row().Style(style.Gap(k.D(10)), style.Align(style.End)).Children(func() {
			text.ShadowText(k.Msg("level_up"), text.ShadowTextOptions{Scale: 2, Slot: pixel.Warn})
			pixel.Text(func() string { return fmt.Sprintf(k.Msg("points"), left.Get()) }, pixel.TextOptions{Slot: pixel.Accent})
		})
		name := func() float32 {
			w := 0
			for _, a := range all.Get() {
				w = max(w, pixel.Measure(a.Name))
			}
			return k.D(w + 6)
		}
		each(all, attributeID, func(id string, a *ui.Memo[Attribute]) {
			ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(name)).Children(func() {
					pixel.Text(func() string { return a.Get().Name }, pixel.TextOptions{})
				})
				step := func(sp *pixel.Sprite, word string, d int, off func() bool) {
					b := input.IconButton(pixel.Fixed(sp), func() string { return a.Get().Name + " " + k.Msg(word) },
						func() { spend(id, d) }, input.IconButtonOptions{Size: input.Small})
					b.Disabled(off)
					pixel.Park(b, off)
				}
				step(back, "down", -1, func() bool { return a.Get().Added == 0 })
				ui.Box().Style(style.Width(k.D(40))).Children(func() {
					ui.Row().Children(func() {
						pixel.Text(func() string { return strconv.Itoa(a.Get().Base + a.Get().Added) }, pixel.TextOptions{})
						pixel.Show(func() bool { return a.Get().Added > 0 }, func() {
							pixel.Text(func() string { return "+" + strconv.Itoa(a.Get().Added) }, pixel.TextOptions{Slot: pixel.Good})
						})
					})
				})
				step(icon.TriangleRight, "up", 1, func() bool { return left.Get() == 0 })
			})
		})
		input.Button(k.Msg("done"), func() {
			if o.OnDone != nil {
				o.OnDone()
			}
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
	})
}
