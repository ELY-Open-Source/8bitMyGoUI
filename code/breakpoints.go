package code

import (
	"fmt"
	"log/slog"
	"maps"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// listing is painted source and its widths in dots.
type listing struct {
	lines     []string
	slots     []pixel.Slot
	gutter, w int
}

// Breakpoints shows code; a click or Enter toggles a dot.
func Breakpoints[V ui.StringValue](text string, src V, marks *ui.Signal[map[int]bool]) ui.Element {
	if marks == nil || marks.Peek() == nil {
		panic("code: Breakpoints needs a map of marks")
	}
	need("Breakpoints", text, "source", src)
	k, read := pixel.K(), pixel.Str(src)
	doc := ui.NewMemoFunc(func() listing {
		s := tidy(read.Get())
		l := listing{lines: strings.Split(s, "\n"), slots: paint(s)}
		l.gutter = 10 + pixel.Measure(strconv.Itoa(len(l.lines))) + 6
		for _, line := range l.lines {
			l.w = max(l.w, l.gutter+pixel.Measure(line)+4)
		}
		return l
	}, nil)
	cur := ui.NewSignal(0)
	// Fewer lines keep the cursor on the code.
	ui.Watch(func() int { return len(doc.Get().lines) }, func(n, _ int) { cur.Set(min(cur.Peek(), n-1)) })
	root := ui.Box()
	return root.Children(func() {
		el := pixel.Pad(text, func() pixel.Cells {
			d := doc.Get()
			return pixel.Cells{Cols: 1, N: len(d.lines), W: d.w, H: pixel.LineHeight}
		}, cur, func(i int) {
			n := i + 1
			next := maps.Clone(marks.Peek())
			if next == nil {
				next = map[int]bool{}
			}
			if next[n] = !next[n]; !next[n] {
				delete(next, n)
			}
			marks.Set(next)
			slog.Debug("8bit: breakpoints", "label", text, "line", n, "on", next[n])
			root.SetChanged()
		})
		el.Description(func() string {
			d := doc.Get()
			at := max(0, min(cur.Get(), len(d.lines)-1))
			say := strconv.Itoa(at + 1)
			if marks.Get()[at+1] {
				say += ", " + k.Msg("breakpoint")
			}
			return fmt.Sprintf("%s: %s", say, d.lines[at])
		})
		el.Style(style.NoShrink(true))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			d, at, set, st := doc.Peek(), cur.Peek(), marks.Peek(), g.State(el)
			off := 0
			for i, l := range d.lines {
				y, from := i*pixel.LineHeight, off
				off += len(l) + 1
				if i == at && st.Focus {
					g.Cursor(0, y, d.w, pixel.LineHeight)
				}
				if set[i+1] {
					g.Disc(5, y+6, 3, pixel.Bad)
				}
				n := strconv.Itoa(i + 1)
				g.Text(d.gutter-6-pixel.Measure(n), y, n, pixel.Faint, 1)
				colored(g, d.gutter, y, l, d.slots[from:from+len(l)])
			}
			g.Finish(st)
		}, func() {
			doc.Get()
			cur.Get()
			marks.Get()
		})
	})
}
