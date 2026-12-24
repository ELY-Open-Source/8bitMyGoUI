package navigation

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// waving is a flag in two frames of wind.
var waving = pixel.MustSprite(`
	.#..........
	.#######....
	.########...
	.#########..
	.########...
	.#######....
	.#..........
	.#..........
	.#..........
	.#..........

	.#..........
	.##.#####...
	.#########..
	.#########..
	.##########.
	.##.#####...
	.#..........
	.#..........
	.#..........
	.#..........
`)

type StepsOptions struct{}

// Steps are flags on a path: done, waving, then locked.
func Steps(labels []string, current func() int, o StepsOptions) ui.Element {
	k := pixel.K()
	name := strings.Join(labels, ", ")
	needs("Steps", name, current != nil, "non-nil current")
	at := ui.NewMemo(func() int {
		i := current()
		if i < 0 || i >= len(labels) {
			panic(fmt.Sprintf("navigation: step %d of %d", i, len(labels)))
		}
		return i
	})
	ws, total := make([]int, len(labels)), 0
	for i, l := range labels {
		ws[i] = max(pixel.Measure(l), 12) + 16
		total += ws[i]
	}
	el := ui.Box().Role(ui.RoleList).Label(name).Style(style.Width(k.D(total)), style.Height(k.D(14+pixel.LineHeight)))
	ui.Effect(func() { el.Description(fmt.Sprintf("%d/%d", at.Get()+1, len(labels))) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		x, now := 0, at.Peek()
		for i, l := range labels {
			mid := x + ws[i]/2
			if i > 0 {
				for d := x - ws[i-1]/2 + 10; d < mid-8; d += 3 {
					g.Dot(d, 6, pixel.Faint)
				}
			}
			switch {
			case i < now:
				g.Sprite(mid-6, 0, waving, 0, pixel.Good, 1)
			case i == now:
				g.Sprite(mid-6, 0, waving, g.Step(4)%2, pixel.Accent, 1)
			default:
				g.Sprite(mid-6, 0, icon.Lock, 0, pixel.Faint, 1)
			}
			ink := pixel.Faint
			if i <= now {
				ink = pixel.Ink
			}
			g.Text(mid-pixel.Measure(l)/2, 14, l, ink, 1)
			x += ws[i]
		}
	}, func() { at.Get() })
	return el
}
