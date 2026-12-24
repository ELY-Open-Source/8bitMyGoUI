package game

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ResultScreenOptions struct{}

// result is what a result screen counts to.
type result struct {
	took  time.Duration
	score int
	rank  string
}

// ResultScreen counts time and score up, then shows the rank.
func ResultScreen[S ui.StringValue](text string, took func() time.Duration, score func() int, rank S, o ResultScreenOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	need("ResultScreen", text, "non-nil took", took)
	need("ResultScreen", text, "non-nil score", score)
	need("ResultScreen", text, "non-nil rank", rank)
	mark := pixel.Str(rank)
	read := ui.NewMemo(func() result {
		r := result{took(), score(), mark.Get()}
		if r.took < 0 || r.score < 0 || r.rank == "" {
			panic(fmt.Sprintf("game: ResultScreen %v, %d, rank %q", r.took, r.score, r.rank))
		}
		return r
	})
	read.Peek()
	names := [3]string{k.Msg("time"), k.Msg("score"), k.Msg("rank")}
	el := ui.Box().Role(ui.RoleGroup).Label(text).Description(func() string {
		r := read.Get()
		return names[0] + " " + lap(r.took) + ", " + names[1] + " " + fmt.Sprint(r.score) + ", " + names[2] + " " + r.rank
	})
	// Counts run 1.5 s from showing; reduced, they end.
	shown := c.Now()
	name := 0
	for _, n := range names {
		name = max(name, pixel.Measure(n))
	}
	sized(k, el, func() int {
		r := read.Get()
		return name + 12 + max(pixel.Measure(lap(r.took)), pixel.Measure(fmt.Sprint(r.score)), 3*pixel.Measure(r.rank))
	}, func() int { return 5 * pixel.LineHeight })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		r, step := read.Peek(), 15
		if !g.Reduce() {
			step = since(g, shown, 10, 15)
		}
		for i, v := range []string{lap(upTo(r.took, step, 15)), fmt.Sprint(upTo(r.score, step, 15))} {
			g.Text(0, i*pixel.LineHeight, names[i], pixel.Faint, 1)
			g.Text(g.W-pixel.Measure(v), i*pixel.LineHeight, v, pixel.Ink, 1)
		}
		g.Text(0, 3*pixel.LineHeight, names[2], pixel.Faint, 1)
		if step == 15 {
			g.Text(g.W-3*pixel.Measure(r.rank), 2*pixel.LineHeight, r.rank, pixel.Warn, 3)
		}
	}, func() { read.Get() })
	return el
}

// lap prints a duration as M:SS.CC.
func lap(d time.Duration) string {
	cs := int(d / (10 * time.Millisecond))
	return fmt.Sprintf("%d:%02d.%02d", cs/6000, cs/100%60, cs%100)
}

// upTo is step/of of v, never forming the full product.
func upTo[T ~int | ~int64](v T, step, of int) T {
	return v/T(of)*T(step) + v%T(of)*T(step)/T(of)
}
