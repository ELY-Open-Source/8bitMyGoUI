package tabletop

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type DiceOptions struct {
	// Cue rolls it: a new cue tumbles, then lands it.
	Cue func() int
}

// hop is how high a tumbling die flies, each frame.
var hop = [...]int{0, 3, 5, 6, 6, 5, 3, 1}

// Dice is a d6 showing value; new Cues tumble it.
func Dice(text string, value func() int, o DiceOptions) ui.Element {
	need("Dice", text, "value", value)
	k := pixel.K()
	v := follow(func() int {
		n := value()
		if n < 1 || n > 6 {
			panic(fmt.Sprintf("tabletop: Dice value %d", n))
		}
		return n
	})
	e := ui.Box().Style(s.Width(k.D(20)), s.Height(k.D(26))).Role(ui.RoleImage).Label(text).
		Description(func() string { return strconv.Itoa(v.Get()) })
	// A roll tumbles eight frames; reduced, it lands at once.
	roll := pixel.Cued(e, pixel.Flag(o.Cue).Get, 12, len(hop))
	pixel.Paint(k, e, func(g pixel.Canvas) {
		f := g.Shot(roll)
		face, y, h := v.Peek(), 8, 16
		if f < len(hop) {
			// Turning, it shows other faces, squashed every other frame.
			face, y = (face+f*5)%6+1, 8-hop[f]
			if f%2 == 1 {
				y, h = y+2, 12
			}
		}
		g.Frame(2, y, 16, h, pixel.Raised, pixel.Lit)
		ink := pixel.Ink
		if face == 1 {
			ink = pixel.Bad
		}
		if h == 16 {
			pips(g, 2, y, 16, face, ink)
		}
	}, func() { v.Get() })
	return e
}
