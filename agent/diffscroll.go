package agent

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// FileDiff is a changed file: lines added and removed.
type FileDiff struct {
	Path           string
	Added, Removed int
}

type DiffScrollOptions struct {
	// Width is in dots; zero means 220.
	Width int
}

// DiffScroll unrolls a parchment of changed files, lines counted.
func DiffScroll[V ui.ListValue[FileDiff]](text string, files V, o DiffScrollOptions) ui.Element {
	need("DiffScroll", text, "files", files)
	k := pixel.K()
	read, fixed := listed[FileDiff](files)
	w := pixel.Or("DiffScroll Width", o.Width, 220)
	bx := w - 8 - 24
	type sheet struct {
		files            []FileDiff
		add, del, aw, dw int
		ax, dx, h        int
		total, said      string
	}
	now := ui.NewMemoFunc(func() sheet {
		v := sheet{files: read()}
		if fixed && len(v.files) == 0 {
			panic("agent: DiffScroll has no files")
		}
		said := make([]string, 0, len(v.files)+1)
		for _, f := range v.files {
			if f.Path == "" || f.Added < 0 || f.Removed < 0 || f.Added > math.MaxInt-v.add || f.Removed > math.MaxInt-v.del {
				panic(fmt.Sprintf("agent: DiffScroll file %q +%d -%d", f.Path, f.Added, f.Removed))
			}
			v.add, v.del = v.add+f.Added, v.del+f.Removed
			said = append(said, f.Path+" +"+strconv.Itoa(f.Added)+" -"+strconv.Itoa(f.Removed))
		}
		v.total = fmt.Sprintf(k.Msg("files_changed"), len(v.files))
		v.said = strings.Join(append(said, v.total+" +"+strconv.Itoa(v.add)+" -"+strconv.Itoa(v.del)), "; ")
		// Count columns fit the totals, the widest of them.
		v.aw, v.dw = pixel.MicroWidth("+"+strconv.Itoa(v.add)), pixel.MicroWidth("-"+strconv.Itoa(v.del))
		v.dx = bx - 6 - v.dw
		v.ax = v.dx - 4 - v.aw
		if v.ax-12 < 24 || pixel.Measure(v.total) > v.ax-12 {
			panic(fmt.Sprintf("agent: DiffScroll Width %d is too narrow", w))
		}
		v.h = 6 + 4 + (len(v.files)+1)*pixel.LineHeight + 4 + 6
		return v
	}, nil)
	el := sized(k, ui.Box(), func() int { return w }, func() int { return now.Get().h }).Role(ui.RoleImage).Label(text).
		Description(func() string { return now.Get().said })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := now.Peek()
		h := v.h
		g.Rect(4, 6, w-8, h-12, pixel.Lit)
		g.VLine(4, 6, h-12, pixel.Shade)
		g.VLine(w-5, 6, h-12, pixel.Shade)
		rod(g, 0, w)
		rod(g, h-6, w)
		row := func(y int, name string, a, d int) {
			g.Text(8, y, name, pixel.Ink, 1)
			plus, minus := "+"+strconv.Itoa(a), "-"+strconv.Itoa(d)
			g.Micro(v.ax+v.aw-pixel.MicroWidth(plus), y+6, plus, ink(a, pixel.Good), 1)
			g.Micro(v.dx+v.dw-pixel.MicroWidth(minus), y+6, minus, ink(d, pixel.Bad), 1)
			blocks(g, bx, y+6, a, d)
		}
		y := 10
		for _, f := range v.files {
			row(y, tail(f.Path, v.ax-12), f.Added, f.Removed)
			y += pixel.LineHeight
		}
		g.Checker(8, y+1, w-16, 1, pixel.Shade)
		row(y+4, v.total, v.add, v.del)
	}, func() { now.Get() })
	return el
}

// ink is s for a count, Faint for none.
func ink(n int, s pixel.Slot) pixel.Slot {
	if n == 0 {
		return pixel.Faint
	}
	return s
}

// rod is a scroll's wooden roller, capped past the paper.
func rod(g pixel.Canvas, y, w int) {
	g.Rect(1, y+1, w-2, 4, pixel.Shade)
	g.HLine(1, y, w-2, pixel.Edge)
	g.HLine(1, y+5, w-2, pixel.Edge)
	g.Rect(0, y, 3, 6, pixel.Edge)
	g.Rect(w-3, y, 3, 6, pixel.Edge)
}

// blocks shares five squares between added and removed.
func blocks(g pixel.Canvas, x, y, a, d int) {
	good := 0
	if a > 0 || d > 0 {
		good = int(math.Round(5 * float64(a) / (float64(a) + float64(d))))
	}
	for i := range 5 {
		ink := pixel.Bad
		switch {
		case a == 0 && d == 0:
			ink = pixel.Shade
		case i < good:
			ink = pixel.Good
		}
		g.Rect(x+i*5, y, 4, 4, ink)
	}
}

// tail cuts s from the left, so the name shows.
func tail(s string, width int) string {
	if pixel.Measure(s) <= width {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 && pixel.Measure("…"+string(rs)) > width {
		rs = rs[1:]
	}
	return "…" + string(rs)
}
