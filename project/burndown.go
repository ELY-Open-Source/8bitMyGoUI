package project

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type BurndownOptions struct {
	// Width and Height are dots; zeros mean 200 by 100.
	Width, Height int
}

type burn struct {
	left          []float64
	top           float64
	verdict, desc string
	ink           pixel.Slot
}

// Burndown draws the ideal line and the work left.
func Burndown[V ui.ListValue[float64]](text string, total float64, days int, left V, o BurndownOptions) ui.Element {
	need("Burndown", text, "work left", left)
	k, read := pixel.K(), reader[float64](left)
	// The share comes first, so huge totals stay finite.
	ideal := func(d int) float64 { return total * (float64(days-d) / float64(days)) }
	view := ui.NewMemoFunc(func() burn {
		left := read()
		if !(total > 0) || math.IsInf(total, 0) || days < 1 || len(left) > days+1 {
			panic(fmt.Sprintf("project: Burndown of %v over %d days, %d points", total, days, len(left)))
		}
		b := burn{left: left, top: total, ink: pixel.Good}
		vals := make([]string, len(left))
		for i, v := range left {
			if !(v >= 0) || math.IsInf(v, 0) {
				panic(fmt.Sprintf("project: Burndown work left %v", v))
			}
			b.top = max(b.top, v)
			vals[i] = strconv.FormatFloat(v, 'g', 4, 64)
		}
		if n := len(left); n > 0 {
			b.verdict = k.Msg("ahead")
			if left[n-1] > ideal(n-1) {
				b.verdict, b.ink = k.Msg("behind"), pixel.Bad
			}
		}
		b.desc = fmt.Sprintf("%s %g → 0, %d; %s %s", k.Msg("ideal"), total, days, k.Msg("work_left"), strings.Join(vals, ", "))
		if b.verdict != "" {
			b.desc += "; " + b.verdict
		}
		return b
	}, nil)
	view.Peek()
	w, h := pixel.Or("Burndown Width", o.Width, 200), pixel.Or("Burndown Height", o.Height, 100)
	el := ui.Box().Style(s.Width(k.D(w)), s.Height(k.D(h))).Role(ui.RoleImage).Label(text).
		Description(func() string { return view.Get().desc })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		b := view.Peek()
		// Plot inside a frame; day numbers sit under it.
		pw, ph := w-8, h-14
		// Floats, so huge day counts cannot overflow.
		px := func(d int) int { return 4 + int(float64(d)*float64(pw)/float64(days)) }
		py := func(v float64) int { return 4 + ph - int(v/b.top*float64(ph)) }
		g.Frame(0, 0, w, h-8, pixel.Sunken, pixel.Well)
		g.Line(px(0), py(total), px(days), py(0), pixel.Faint)
		for d := 1; d < len(b.left); d++ {
			g.Line(px(d-1), py(b.left[d-1]), px(d), py(b.left[d]), pixel.Accent)
		}
		for d, v := range b.left {
			g.Rect(px(d)-1, py(v)-1, 3, 3, pixel.Accent)
		}
		for _, d := range []int{0, days / 2, days} {
			s := strconv.Itoa(d)
			g.Micro(max(0, min(w-pixel.MicroWidth(s), px(d)-pixel.MicroWidth(s)/2)), h-6, s, pixel.Faint, 1)
		}
		if b.verdict != "" {
			g.Text(w-4-pixel.Measure(b.verdict), 3, b.verdict, b.ink, 1)
		}
	}, func() { view.Get() })
	return el
}
