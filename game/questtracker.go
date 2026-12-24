package game

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type QuestTrackerOptions struct{}

// QuestTracker lists a quest's objectives with counts, met ones ticked.
func QuestTracker(q func() Quest, o QuestTrackerOptions) ui.Element {
	k := pixel.K()
	need("QuestTracker", "", "non-nil q", q)
	read := ui.NewMemoFunc(func() Quest {
		now := q()
		now.check()
		now.Objectives = slices.Clone(now.Objectives)
		return now
	}, nil)
	read.Peek()
	width := func() int {
		q := read.Get()
		w := icon.Star.W + 2 + pixel.Measure(q.Title)
		for _, ob := range q.Objectives {
			w = max(w, 11+pixel.Measure(ob.Text)+6+pixel.MicroWidth(ratio(ob.Have, ob.Need)))
		}
		return w
	}
	el := ui.Box().Role(ui.RoleGroup).Label(func() string { return read.Get().Title }).Description(func() string {
		var parts []string
		for _, ob := range read.Get().Objectives {
			parts = append(parts, ob.Text+" "+ratio(ob.Have, ob.Need))
		}
		return strings.Join(parts, "; ")
	})
	sized(k, el, width, func() int { return (1 + len(read.Get().Objectives)) * pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		q := read.Peek()
		g.Sprite(0, 2, icon.Star, 0, pixel.Warn, 1)
		g.Text(icon.Star.W+2, 0, q.Title, pixel.Warn, 1)
		for i, ob := range q.Objectives {
			y, met := (i+1)*pixel.LineHeight, ob.Have == ob.Need
			tick(g, 1, y+5, met)
			ink := pixel.Ink
			if met {
				ink = pixel.Faint
			}
			g.Text(11, y, ob.Text, ink, 1)
			if ob.Need > 1 {
				n := ratio(ob.Have, ob.Need)
				g.Micro(g.W-pixel.MicroWidth(n), y+6, n, ink, 1)
			}
		}
	}, func() { read.Get() })
	return el
}
