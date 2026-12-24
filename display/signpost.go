package display

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Board is one arrow of a Signpost.
type Board struct{ ID, Label string }

type SignpostOptions struct {
	// OnClick hears the board clicked.
	OnClick func(id string)
}

// Signpost is a post with one to three arrow boards.
func Signpost(boards []Board, o SignpostOptions) ui.Element {
	if len(boards) < 1 || len(boards) > 3 {
		panic(fmt.Sprintf("display: Signpost needs 1–3 boards, got %d", len(boards)))
	}
	w := 0
	for _, b := range boards {
		w = max(w, pixel.Measure(b.Label))
	}
	w += 18
	k := pixel.K()
	el := ui.Column().Role(ui.RoleGroup).FocusGroup(ui.Vertical)
	el.Style(s.Width(k.D(w+8)), s.Gap(k.D(3)), s.Align(s.Center), s.Padding(0, 0, k.D(20), 0))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Rect(g.W/2-2, 2, 4, g.H-2, pixel.Shade)
		g.VLine(g.W/2-2, 2, g.H-2, pixel.Edge)
		g.VLine(g.W/2+1, 2, g.H-2, pixel.Edge)
	}, nil)
	return el.Children(func() {
		left := false
		pixel.For(boards, func(b Board) string { return b.ID }, func(b Board) {
			board(b.Label, w, left, func() {
				slog.Debug("8bit: signpost", "board", b.Label)
				if o.OnClick != nil {
					o.OnClick(b.ID)
				}
			})
			left = !left
		})
	})
}

// board is one wooden arrow, pointing left if asked.
func board(label string, w int, left bool, onClick func()) {
	k, h := pixel.K(), pixel.LineHeight+2
	el := pixel.Shell(ui.ButtonBase().Label(label)).OnClick(onClick)
	el.Style(s.Width(k.D(w)), s.Height(k.D(h)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, dy := g.State(el), 0
		if st.Press {
			dy = 1
		}
		for j := range h - dy {
			cut := abs(j - (h-1)/2)
			x0, x1 := 0, w-cut
			if left {
				x0, x1 = cut, w
			}
			fill := pixel.Warn
			if j == 0 || j == h-1-dy {
				fill = pixel.Edge
			}
			g.HLine(x0, j+dy, x1-x0, fill)
			g.Dot(x0, j+dy, pixel.Edge)
			g.Dot(x1-1, j+dy, pixel.Edge)
		}
		g.Veil(1, 1+dy, w-2, h-3, pixel.Shade, 4)
		tx := 6
		if left {
			tx = w - 6 - pixel.Measure(label)
		}
		g.Text(tx, 1+dy, label, pixel.Ink, 1)
		if st.Hover {
			g.Veil(1, 1+dy, w-2, h-3, pixel.Lit, 4)
		}
		g.Finish(st)
	}, nil)
}
