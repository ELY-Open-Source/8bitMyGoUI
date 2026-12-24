package chart

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ProgressRingOptions struct {
	// Size is the ring's width in dots; zero means 40.
	Size int
	Slot pixel.Slot
}

// ProgressRing fills a ring clockwise from twelve, in pixel arcs.
func ProgressRing[V ui.FloatValue](text string, value V, o ProgressRingOptions) ui.Element {
	given("ProgressRing", text, "value", value)
	checkSlot("ProgressRing", text, o.Slot)
	read := pixel.Num(value)
	at := ui.NewMemo(func() float64 {
		v := read.Get()
		if !(v >= 0 && v <= 1) {
			panic(fmt.Sprintf("chart: ProgressRing value %v outside 0–1", v))
		}
		return v
	})
	n := pixel.Or("ProgressRing Size", o.Size, 40)
	pct := ui.NewMemo(func() string { return strconv.Itoa(int(at.Get()*100)) + "%" })
	ink := pick(o.Slot, 0)
	return picture(text, n, n, pct, func(g pixel.Canvas) {
		c, rad := n/2, n/2-1
		sector(g, c, c, rad-4, rad, 0, 1, pixel.Well)
		sector(g, c, c, rad-4, rad, 0, at.Peek(), ink)
		tiny(g, c-tinyW(pct.Peek())/2+1, c-2, pct.Peek(), pixel.Ink)
	}, func() { at.Get() }).Role(ui.RoleProgress)
}
