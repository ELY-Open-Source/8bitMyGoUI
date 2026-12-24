package game

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Bearing marks a direction on a compass, in degrees.
type Bearing struct {
	Degrees float64
	Slot    pixel.Slot
}

type CompassOptions struct {
	// Width is in dots; zero means 120. It shows 180°.
	Width int
}

// bearing fails on a direction that is no number.
func bearing(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		panic(fmt.Sprintf("game: Compass bearing %v", v))
	}
	return v
}

// Compass is a heading strip with letters and markers.
func Compass[H ui.FloatValue, V ui.ListValue[Bearing]](text string, heading H, marks V, o CompassOptions) ui.Element {
	k := pixel.K()
	need("Compass", text, "non-nil heading", heading)
	num := pixel.Num(heading)
	head := ui.NewMemo(func() float64 { return math.Mod(math.Mod(bearing(num.Get()), 360)+360, 360) })
	head.Peek()
	all := followed(reader[Bearing]("Compass", text, marks), func(list []Bearing) {
		for _, m := range list {
			bearing(m.Degrees)
		}
	})
	all.Peek()
	w := pixel.Or("Compass Width", o.Width, 120)
	letters := strings.Fields(k.Msg("compass"))
	top := tagH(letters[0]) + 3
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string { return strconv.Itoa(int(math.Round(head.Get()))) + "°" })
	sized(k, el, func() int { return w }, func() int { return top + 10 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		heading := head.Peek()
		// x places bearing b; false means off the strip.
		x := func(b float64) (int, bool) {
			d := math.Mod(math.Mod(b-heading, 360)+540, 360) - 180
			return w/2 + int(math.Round(d*float64(w)/180)), d >= -90 && d <= 90
		}
		g.Frame(0, top, w, 10, pixel.Sunken, pixel.Well)
		for b := 0; b < 360; b += 15 {
			at, ok := x(float64(b))
			if !ok || at < 1 || at > w-2 {
				continue
			}
			tall := 3
			if b%45 == 0 {
				tall = 6
			}
			g.VLine(at, top+10-1-tall, tall, pixel.Edge)
			if b%90 == 0 {
				l := letters[b/90]
				tag(g, max(0, min(w-tagW(l), at-tagW(l)/2)), 0, l, pixel.Ink)
			}
		}
		for _, m := range all.Peek() {
			if at, ok := x(m.Degrees); ok {
				g.Rect(max(1, min(w-4, at-1)), top+2, 3, 3, m.Slot)
			}
		}
		// The heading's own mark points down at the middle.
		g.Rect(w/2-2, top-1, 5, 1, pixel.Accent)
		g.Rect(w/2-1, top, 3, 1, pixel.Accent)
		g.Dot(w/2, top+1, pixel.Accent)
	}, func() {
		head.Get()
		all.Get()
	})
	return el
}
