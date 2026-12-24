package data

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Matrix toggles cells under row and column headers.
func Matrix[R, C ui.ListValue[input.Option]](label string, rows R, cols C, on *ui.Signal[[][]bool]) ui.Element {
	need("Matrix", label, "rows", rows)
	need("Matrix", label, "cols", cols)
	need("Matrix", label, "on signal", on)
	k, down, across := pixel.K(), reader[input.Option](rows), reader[input.Option](cols)
	ch := pixel.LineHeight + 2
	check := func() {
		r, c, v := down(), across(), on.Get()
		if len(v) != len(r) {
			panic(fmt.Sprintf("data: Matrix has %d rows, %d of values", len(r), len(v)))
		}
		for i, l := range r {
			if len(v[i]) != len(c) {
				panic(fmt.Sprintf("data: Matrix row %q has %d values, not %d", l.Label, len(v[i]), len(c)))
			}
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
	cw := ui.NewMemo(func() int {
		w := 14
		for _, l := range across() {
			w = max(w, pixel.Measure(l.Label)+6)
		}
		return w
	})
	rw := ui.NewMemo(func() int {
		w := 0
		for _, l := range down() {
			w = max(w, pixel.Measure(l.Label)+6)
		}
		return w
	})
	box := ui.Column()
	cur := ui.NewSignal(0)
	id := func(o input.Option) string { return o.ID }
	head := func(l string, w func() float32, h int) {
		el := ui.Box().Style(s.Width(w), s.Height(k.D(h))).Role(ui.RoleText).Label(l)
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Text((g.W-pixel.Measure(l))/2, (g.H-pixel.LineHeight)/2, l, pixel.Faint, 1)
		}, nil)
	}
	box.Children(func() {
		ui.Row().Style(s.PaddingLeft(func() float32 { return k.D(rw.Get()) })).Children(func() {
			pixel.For(cols, id, func(l input.Option) {
				head(l.Label, func() float32 { return k.D(cw.Get()) }, pixel.LineHeight)
			})
		})
		ui.Row().Children(func() {
			ui.Column().Children(func() {
				pixel.For(rows, id, func(l input.Option) {
					head(l.Label, func() float32 { return k.D(rw.Get()) }, ch)
				})
			})
			cells := func() pixel.Cells {
				n := len(across())
				return pixel.Cells{Cols: max(1, n), N: len(down()) * n, W: cw.Get(), H: ch}
			}
			// The cursor stays inside shrunk data.
			ui.Effect(func() {
				if n := len(down()) * len(across()); cur.Get() >= n && n > 0 {
					ui.Current().Post(func() { cur.Set(min(cur.Peek(), n-1)) })
				}
			})
			el := pixel.Pad(label, cells, cur, func(i int) {
				n := len(ui.Untrack(across))
				v := slices.Clone(on.Peek())
				v[i/n] = slices.Clone(v[i/n])
				v[i/n][i%n] = !v[i/n][i%n]
				on.Set(v)
				slog.Debug("8bit: matrix", "label", label, "cell", i)
				box.SetChanged()
			})
			// Moving the cursor is no edit of the matrix.
			el.Description(func() string {
				r, c, v, i := down(), across(), on.Get(), cur.Get()
				n := len(c)
				if i < 0 || i >= len(r)*n || len(v) != len(r) || len(v[i/n]) != n {
					return ""
				}
				state := "off"
				if v[i/n][i%n] {
					state = "on"
				}
				return r[i/n].Label + " " + c[i%n].Label + " " + k.Msg(state)
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				st, w, v := g.State(el), cw.Peek(), on.Peek()
				for r, vals := range v {
					for c, set := range vals {
						x, y := c*w, r*ch
						if st.Focus && r*len(vals)+c == cur.Peek() {
							g.Cursor(x, y, w, ch)
						}
						g.Frame(x+(w-8)/2, y+(ch-8)/2, 8, 8, pixel.Sunken, pixel.Well)
						if set {
							g.Rect(x+(w-8)/2+2, y+(ch-8)/2+2, 4, 4, pixel.Accent)
						}
					}
				}
				g.Finish(st)
			}, func() {
				on.Get()
				cur.Get()
				cw.Get()
			})
		})
	})
	return box
}
