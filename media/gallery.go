package media

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Picture is a Gallery's sprite and its name.
type Picture struct {
	ID, Name string
	Sprite   *pixel.Sprite
}

type GalleryOptions struct {
	// Scale is the large picture's, 1–4; zero means 3.
	Scale int
}

// Gallery shows the chosen picture large over its thumbnails.
func Gallery[V ui.ListValue[Picture]](text string, pics V, chosen *ui.Signal[string], o GalleryOptions) ui.Element {
	need("Gallery", text, "pics", pics)
	need("Gallery", text, "chosen", chosen)
	k, list := pixel.K(), reader[Picture](pics)
	at := func() int {
		return slices.IndexFunc(list(), func(p Picture) bool { return p.ID == chosen.Get() })
	}
	sizes := func(all []Picture) {
		var sps []*pixel.Sprite
		for _, p := range all {
			need("Gallery", text, "Sprite", p.Sprite)
			sps = append(sps, p.Sprite)
		}
		sameSize("Gallery", sps)
	}
	sizes(ui.Untrack(list))
	check(func() {
		all := list()
		// A list that empties later is data, not a fault.
		if len(all) == 0 {
			return
		}
		sizes(all)
		seen := map[string]bool{}
		for _, p := range all {
			if seen[p.ID] {
				panic(fmt.Sprintf("media: Gallery %q duplicate key %v (keys must be unique)", text, p.ID))
			}
			seen[p.ID] = true
		}
		if at() < 0 {
			panic(fmt.Sprintf("media: Gallery %q chosen ID %q not found in images", text, chosen.Get()))
		}
	})
	s := scale("Gallery", o.Scale, 3)
	// shown is the chosen picture, zero while there is none.
	shown := func() Picture {
		if i := at(); i >= 0 {
			return list()[i]
		}
		return Picture{}
	}
	dims := ui.NewMemo(func() [2]int {
		if all := list(); len(all) > 0 {
			return [2]int{all[0].Sprite.W, all[0].Sprite.H}
		}
		return [2]int{}
	})
	name := ui.NewMemo(func() string { return shown().Name })
	cur := ui.NewSignal(0)
	ui.Watch(at, func(i, _ int) { cur.Set(max(0, i)) })
	col := ui.Column().Style(style.Gap(k.D(4)))
	return col.Children(func() {
		big := art(name).Style(
			style.Width(func() float32 { return k.D(dims.Get()[0]*s + 4) }),
			style.Height(func() float32 { return k.D(dims.Get()[1]*s + 4) }),
		)
		pixel.Paint(k, big, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			if p := ui.Untrack(shown); p.Sprite != nil {
				g.Sprite(2, 2, p.Sprite, 0, pixel.Ink, s)
			}
		}, func() { shown() })
		// Arrows choose at once; the cursor is the choice.
		pad := pixel.Pad(text, func() pixel.Cells {
			n, d := len(list()), dims.Get()
			return pixel.Cells{Cols: max(1, n), N: n, W: d[0] + 6, H: d[1] + 6}
		}, cur, nil)
		pad.Description(name)
		pad.OnChange(func() {
			all, i := ui.Untrack(list), cur.Peek()
			if i < 0 || i >= len(all) || all[i].ID == chosen.Peek() {
				return
			}
			chosen.Set(all[i].ID)
			slog.Debug("8bit: gallery", "label", text, "chosen", all[i].Name)
			col.SetChanged()
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			d, on := dims.Peek(), cur.Peek()
			pw, ph := d[0], d[1]
			for i, p := range ui.Untrack(list) {
				x := i * (pw + 6)
				if i == on {
					g.Cursor(x, 0, pw+6, ph+6)
				}
				g.Sprite(x+3, 3, p.Sprite, 0, pixel.Ink, 1)
			}
			g.Finish(g.State(pad))
		}, func() {
			list()
			cur.Get()
			dims.Get()
		})
	})
}
