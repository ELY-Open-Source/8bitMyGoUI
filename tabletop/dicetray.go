package tabletop

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DiceTrayOptions struct {
	// Cue rolls them all, as Dice's Cue does.
	Cue func() int
}

// DiceTray holds several dice on felt, and their total.
func DiceTray[V ui.ListValue[int]](text string, values V, o DiceTrayOptions) ui.Element {
	need("DiceTray", text, "values", values)
	k, read := pixel.K(), items[int](values)
	// Pending values are not yet empty.
	if _, pending := any(values).(*ui.Async[[]int]); !pending && len(ui.Untrack(read)) == 0 {
		panic("tabletop: DiceTray has no dice")
	}
	sum := ui.NewMemo(func() string {
		total := 0
		for _, v := range read() {
			total += v
		}
		return fmt.Sprintf("%s %d", k.Msg("total"), total)
	})
	// A die's place in the tray is its ID.
	places := ui.NewMemoFunc(func() []int {
		at := make([]int, len(read()))
		for i := range at {
			at[i] = i
		}
		return at
	}, nil)
	root := ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center), s.AlignSelf(s.Start)).Role(ui.RoleGroup).Label(text).Description(sum)
	return root.Children(func() {
		felt := ui.Row().Style(s.Gap(k.D(2)), s.Padding(k.D(6)))
		pixel.Paint(k, felt, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Good)
			g.Veil(2, 2, g.W-4, g.H-4, pixel.Shade, 4)
		}, nil)
		felt.Children(func() {
			pixel.For(places, func(i int) int { return i }, func(i int) {
				// A die on its way out keeps its last face.
				last := 1
				Dice(fmt.Sprintf("%s %d", text, i+1), func() int {
					if v := read(); i < len(v) {
						last = v[i]
					}
					return last
				}, DiceOptions{Cue: o.Cue})
			})
		})
		pixel.Text(sum, pixel.TextOptions{})
	})
}
