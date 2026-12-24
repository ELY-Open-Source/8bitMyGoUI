package files

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type QuotaMeterOptions struct {
	// Gems stand for the whole quota, 1–40; zero means 10.
	Gems int
}

var (
	gemFull = pixel.MustSprite(`
		..eeee..
		.e#ll#e.
		e#l####e
		e######e
		.e####e.
		..e##e..
		...ee...`)
	gemEmpty = pixel.MustSprite(`
		..eeee..
		.ewwwwe.
		ewwwwwwe
		ewwwwwwe
		.ewwwwe.
		..ewwe..
		...ee...`)
)

// QuotaMeter shows storage used as gems filling up.
func QuotaMeter(text string, used, quota func() int64, o QuotaMeterOptions) ui.Element {
	need("QuotaMeter", text, "used", used)
	need("QuotaMeter", text, "quota", quota)
	k := pixel.K()
	n := pixel.Or("QuotaMeter Gems", o.Gems, 10)
	type room struct{ used, quota int64 }
	now := ui.NewMemo(func() room {
		r := room{used(), quota()}
		if n > 40 || r.used < 0 || r.quota <= 0 {
			panic(fmt.Sprintf("files: QuotaMeter %d gems, %d of %d bytes", n, r.used, r.quota))
		}
		return r
	})
	now.Peek()
	say := ui.NewMemo(func() string { return fmt.Sprintf(k.Msg("used_of"), size(now.Get().used), size(now.Get().quota)) })
	el := ui.Box().Style(s.Width(func() float32 { return k.D(max(n*9-1, pixel.Measure(say.Get()))) }), s.Height(k.D(8+pixel.LineHeight))).
		Role(ui.RoleMeter).Label(text).Description(say.Get)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		r := now.Peek()
		frac := float64(r.used) / float64(r.quota)
		// Half gems fill only when wholly used; over quota caps.
		halves := int(min(frac, 1) * float64(2*n))
		ink := pixel.Info
		switch {
		case frac >= 1:
			ink = pixel.Bad
		case frac >= 0.8:
			ink = pixel.Warn
		}
		for i := range n {
			x := i * 9
			g.Sprite(x, 0, gemEmpty, 0, ink, 1)
			switch {
			case halves >= 2*i+2:
				g.Sprite(x, 0, gemFull, 0, ink, 1)
			case halves == 2*i+1:
				g.Clip(x, 0, 4, 7, func() { g.Sprite(x, 0, gemFull, 0, ink, 1) })
			}
		}
		g.Text(0, 8, say.Peek(), pixel.Faint, 1)
	}, func() {
		now.Get()
		say.Get()
	})
	return el
}
