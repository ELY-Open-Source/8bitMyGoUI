package game

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ATBGaugeOptions struct {
	// Width is in dots; zero means 64.
	Width int
}

// gauge follows a 0–1 value, checked.
func gauge[V ui.FloatValue](name, label string, value V) *ui.Memo[float64] {
	need(name, label, "non-nil value", value)
	read := pixel.Num(value)
	m := ui.NewMemo(func() float64 {
		v := read.Get()
		if !(v >= 0 && v <= 1) {
			panic(fmt.Sprintf("game: %s value %v outside 0–1", name, v))
		}
		return v
	})
	m.Peek()
	return m
}

// ATBGauge fills as a turn nears; full, it flashes READY.
func ATBGauge[V ui.FloatValue](text string, value V, o ATBGaugeOptions) ui.Element {
	k := pixel.K()
	read := gauge("ATBGauge", text, value)
	w := pixel.Or("ATBGauge Width", o.Width, 64)
	ready := k.Msg("ready")
	fits("ATBGauge", w, text, ready)
	// Both labels sit on one line, tall enough for either.
	top := max(headH(text), headH(ready))
	el := ui.Box().Role(ui.RoleMeter).Label(text).Description(func() string {
		if v := read.Get(); v != 1 {
			return strconv.Itoa(int(v*100)) + "%"
		}
		return ready
	})
	sized(k, el, func() int { return w }, func() int { return top + 8 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		value := read.Peek()
		tag(g, 0, top-2-tagH(text), text, pixel.Ink)
		if value < 1 {
			meter(g, 0, top, w, 8, value, pixel.Info)
			return
		}
		// Full, READY flashes at 4 Hz; reduced, it holds.
		lit := g.Step(8)%2 == 0
		fill := pixel.Warn
		if !lit {
			fill = pixel.Lit
		}
		meter(g, 0, top, w, 8, 1, fill)
		if lit {
			tag(g, w-tagW(ready), top-2-tagH(ready), ready, pixel.Warn)
		}
	}, func() { read.Get() })
	return el
}
