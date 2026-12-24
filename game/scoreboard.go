package game

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ScoreBoardOptions struct {
	// Digits pads both scores; zero means 6.
	Digits int
}

// ScoreBoard shows SCORE and HI-SCORE in big digits.
func ScoreBoard(score, hi func() int, o ScoreBoardOptions) ui.Element {
	k := pixel.K()
	need("ScoreBoard", "", "non-nil score", score)
	need("ScoreBoard", "", "non-nil hi", hi)
	read := ui.NewMemo(func() [2]int {
		score, hi := score(), hi()
		if score < 0 || hi < 0 {
			panic(fmt.Sprintf("game: ScoreBoard %d and %d", score, hi))
		}
		return [2]int{score, hi}
	})
	read.Peek()
	digits := pixel.Or("ScoreBoard Digits", o.Digits, 6)
	names := [2]string{k.Msg("score"), k.Msg("hi_score")}
	// A score past the best becomes the best, lit.
	num := func(s [2]int, i int) string {
		return fmt.Sprintf("%0*d", digits, []int{s[0], max(s[0], s[1])}[i])
	}
	width := func(s [2]int) (w int) {
		for i, name := range names {
			w = max(w, tagW(name), 2*pixel.Measure(num(s, i)))
		}
		return w
	}
	top := max(tagH(names[0]), tagH(names[1])) + 2
	el := ui.Box().Role(ui.RoleText).Label(func() string {
		s := read.Get()
		return fmt.Sprintf("%s %d, %s %d", names[0], s[0], names[1], max(s[0], s[1]))
	})
	sized(k, el, func() int { return 2*width(read.Get()) + 16 }, func() int { return top + 2*pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		s := read.Peek()
		w := width(s)
		for i, name := range names {
			x, ink := i*(w+16), pixel.Faint
			if i == 1 && s[0] > s[1] {
				ink = pixel.Warn
			}
			tag(g, x, 0, name, ink)
			g.Text(x, top-2, num(s, i), pixel.Ink, 2)
		}
	}, func() { read.Get() })
	return el
}
