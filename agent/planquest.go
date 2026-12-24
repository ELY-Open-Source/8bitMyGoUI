package agent

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// PlanStep is an objective; the first undone is under way.
type PlanStep struct {
	Text string
	Done bool
}

type PlanQuestOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// PlanQuest shows a plan's steps as quest objectives.
func PlanQuest[V ui.ListValue[PlanStep]](title string, steps V, o PlanQuestOptions) ui.Element {
	need("PlanQuest", title, "steps", steps)
	k := pixel.K()
	read, fixed := listed[PlanStep](steps)
	if title == "" {
		panic(fmt.Sprintf("agent: PlanQuest %q has %d steps", title, len(ui.Untrack(read))))
	}
	w := pixel.Or("PlanQuest Width", o.Width, 200)
	if need := max(64, pixel.Measure(k.Msg("quest_complete"))); w < need {
		panic(fmt.Sprintf("agent: PlanQuest Width %d is under %d", w, need))
	}
	type quest struct {
		steps       []PlanStep
		lines       [][]string
		cur, h      int
		count, said string
		complete    bool
	}
	now := ui.NewMemoFunc(func() quest {
		steps := read()
		if fixed && len(steps) == 0 {
			panic(fmt.Sprintf("agent: PlanQuest %q has %d steps", title, len(steps)))
		}
		v := quest{steps: steps, cur: len(steps), h: pixel.LineHeight + 4, lines: make([][]string, len(steps))}
		done, said := 0, make([]string, len(steps))
		for i, s := range steps {
			if s.Text == "" {
				panic(fmt.Sprintf("agent: PlanQuest step %d has no text", i))
			}
			v.lines[i] = pixel.Wrap(s.Text, w-16, 0)
			v.h += len(v.lines[i]) * pixel.LineHeight
			said[i] = s.Text
			switch {
			case s.Done:
				done++
				said[i] += ", " + k.Msg("done")
			case v.cur == len(steps):
				v.cur = i
				said[i] += ", " + k.Msg("doing")
			}
		}
		// A list that emptied has nothing completed.
		if v.complete = len(steps) > 0 && v.cur == len(steps); v.complete {
			v.h += pixel.LineHeight + 2
		}
		v.count = fmt.Sprintf("%d/%d", done, len(steps))
		v.said = v.count + "; " + strings.Join(said, "; ")
		return v
	}, nil)
	el := sized(k, ui.Box(), func() int { return w }, func() int { return now.Get().h }).Role(ui.RoleImage).Label(title).
		Description(func() string { return now.Get().said })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := now.Peek()
		cw := pixel.MicroWidth(v.count)
		g.Sprite(0, 2, icon.Scroll, 0, pixel.Warn, 1)
		g.Text(16, 0, pixel.Wrap(title, w-20-cw, 1)[0], pixel.Ink, 1)
		g.Micro(w-cw, 6, v.count, pixel.Ink, 1)
		g.Checker(0, pixel.LineHeight+1, w, 1, pixel.Edge)
		y := pixel.LineHeight + 4
		for i, s := range v.steps {
			ink := pixel.Ink
			switch {
			case s.Done:
				ink = pixel.Faint
				g.Sprite(0, y+2, icon.Check, 0, pixel.Good, 1)
			case i == v.cur:
				g.Sprite(0, y+2, icon.TriangleRight, 0, pixel.Accent, 1)
			default:
				g.Rect(2, y+5, 8, 8, pixel.Edge)
				g.Rect(3, y+6, 6, 6, pixel.Well)
			}
			for j, l := range v.lines[i] {
				g.Text(16, y+j*pixel.LineHeight, l, ink, 1)
			}
			y += len(v.lines[i]) * pixel.LineHeight
		}
		if v.complete {
			q := k.Msg("quest_complete")
			g.Text((w-pixel.Measure(q))/2, y+2, q, pixel.Good, 1)
		}
	}, func() { now.Get() })
	return el
}
