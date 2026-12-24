package display

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var cup = pixel.MustSprite(`
	..eeeeeeeeeee..
	eeeyyyyyyyyyeee
	e.eyllyyyyyye.e
	e.eylyyyyyyye.e
	.eeyyyyyyyyyee.
	...eyyyyyyye...
	....eyyyyye....
	.....eyyye.....
	......eye......
	......eye......
	.....eyyye.....
	...eesssssee...
	...esssssssse..
`)

type TrophyOptions struct {
	Scale int
}

// plate is an engraved plaque and its sizes in dots.
type plate struct {
	text  string
	micro bool
	w, h  int
}

func engrave(plaque string) plate {
	if up := strings.ToUpper(plaque); pixel.MicroOK(up) {
		return plate{up, true, pixel.MicroWidth(up) + 6, pixel.MicroHeight + 4}
	}
	return plate{plaque, false, pixel.Measure(plaque) + 6, pixel.LineHeight + 4}
}

// Trophy is a gold cup over an engraved plaque.
func Trophy[P ui.StringValue](plaque P, o TrophyOptions) ui.Element {
	k, sc, text := pixel.K(), scale(o.Scale), words("Trophy", "plaque", plaque)
	under := ui.NewMemo(func() plate { return engrave(text.Get()) })
	width := func() float32 { return k.D(max(cup.W*sc, under.Get().w)) }
	height := func() float32 { return k.D(cup.H*sc + 1 + under.Get().h) }
	return art(k, text, width, height, func(g pixel.Canvas) {
		pl := under.Peek()
		w := max(cup.W*sc, pl.w)
		g.Sprite((w-cup.W*sc)/2, 0, cup, 0, pixel.Ink, sc)
		x, y := (w-pl.w)/2, cup.H*sc+1
		g.Frame(x, y, pl.w, pl.h, pixel.Raised, pixel.Shade)
		if pl.micro {
			g.Micro(x+3, y+2, pl.text, pixel.Ink, 1)
		} else {
			g.Text(x+3, y+2, pl.text, pixel.Ink, 1)
		}
	}, nil)
}
