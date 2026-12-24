package tabletop

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CoinFlipOptions struct {
	// Cue tosses it: a new cue flips, then it lands.
	Cue func() int
}

// The coin's width and lift, a toss's frame by frame.
var (
	turns = [...]int{24, 16, 6, 2, 6, 16, 24, 16, 6, 2, 6, 16}
	toss  = [...]int{0, 6, 11, 14, 16, 16, 14, 11, 7, 4, 2, 0}
)

const coinUp = 18

// CoinFlip tosses a coin on a new Cue.
func CoinFlip[V ui.BoolValue](text string, heads V, o CoinFlipOptions) ui.Element {
	need("CoinFlip", text, "heads", heads)
	k, up := pixel.K(), pixel.Bool(heads)
	word := ui.NewMemo(func() string {
		if up.Get() {
			return k.Msg("heads")
		}
		return k.Msg("tails")
	})
	root := ui.Column().Style(s.Gap(k.D(2)), s.Align(s.Center), s.AlignSelf(s.Start)).Role(ui.RoleGroup).Label(text).Description(word)
	// A toss turns twelve frames; reduced, it lands at once.
	f := spin(k, o.Cue, 15, len(turns))
	return root.Children(func() {
		coin := ui.Box().Style(s.Width(k.D(26)), s.Height(k.D(26+coinUp))).Role(ui.RoleNone)
		pixel.Paint(k, coin, func(g pixel.Canvas) {
			w, y, crown := 24, coinUp, up.Peek()
			if at := f.Peek(); at < len(turns) {
				// Each half turn shows the other face.
				w, y, crown = turns[at], coinUp-toss[at], crown == (at/3%2 == 0)
			}
			for dy := -12; dy <= 12; dy++ {
				half := int(math.Round(float64(w) / 2 * math.Sqrt(1-float64(dy*dy)/144)))
				g.HLine(13-half, y+12+dy, 2*half, pixel.Edge)
				if half > 1 {
					g.HLine(14-half, y+12+dy, 2*half-2, pixel.Warn)
				}
			}
			if w == 24 {
				face := icon.Star
				if crown {
					face = icon.Crown
				}
				g.Sprite(7, y+6, face, 0, pixel.Ink, 1)
			}
		}, func() {
			up.Get()
			f.Get()
		})
		pixel.Show(func() bool { return f.Get() >= len(turns) }, func() {
			pixel.Text(word, pixel.TextOptions{})
		}, func() {
			ui.Box().Style(s.Height(k.D(pixel.LineHeight)))
		})
	})
}
