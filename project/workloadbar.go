package project

import (
	"fmt"
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Load is a member's hours of work.
type Load struct {
	ID    string
	Name  string
	Hours float64
}

type WorkloadBarOptions struct {
	// Capacity is each member's hours; zero means 40.
	Capacity float64
	// Width is in dots; zero means 240.
	Width int
}

// cells are the widths every row shares.
type cells struct{ name, value, meter int }

// WorkloadBar shows each member's load against capacity.
func WorkloadBar[V ui.ListValue[Load]](text string, loads V, o WorkloadBarOptions) ui.Element {
	need("WorkloadBar", text, "loads", loads)
	k, read := pixel.K(), reader[Load](loads)
	cp := o.Capacity
	if cp == 0 {
		cp = 40
	}
	if !(cp > 0) || math.IsInf(cp, 0) || fixedEmpty[Load](loads) {
		panic(fmt.Sprintf("project: WorkloadBar of %d members, capacity %v", len(ui.Untrack(read)), cp))
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'g', 4, 64) }
	hours := func(l Load) string { return fmt.Sprintf(k.Msg("hours_of"), num(l.Hours), num(cp)) }
	w := pixel.Or("WorkloadBar Width", o.Width, 240)
	wide := ui.NewMemo(func() cells {
		var c cells
		seen := map[string]bool{}
		for _, l := range read() {
			if l.Name == "" || !(l.Hours >= 0) || math.IsInf(l.Hours, 0) {
				panic(fmt.Sprintf("project: WorkloadBar member %q at %v hours", l.Name, l.Hours))
			}
			unique("WorkloadBar", text, seen, l.ID)
			c.name, c.value = max(c.name, pixel.Measure(l.Name)), max(c.value, pixel.Measure(hours(l)))
		}
		// Face, name, meter and hours share a row, three gaps.
		c.meter = w - 16 - c.name - c.value - 12
		if c.meter < 12 {
			panic(fmt.Sprintf("project: WorkloadBar Width %d leaves a %d-dot meter", w, c.meter))
		}
		return c
	})
	wide.Peek()
	col := ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(3))).Role(ui.RoleGroup).Label(text)
	return col.Children(func() {
		pixel.DynamicOn(wide.Get, func(c cells) {
			pixel.For(loads, func(l Load) string { return l.ID }, func(l Load) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
					display.Avatar(l.Name, display.AvatarOptions{})
					show(k, l.Name, c.name)
					// Shares of capacity: past 0.8 warns, past 1 is Bad.
					feedback.Meter(l.Name, l.Hours/cp, feedback.MeterOptions{Max: 1.25, Warning: 0.8, Critical: 1, Width: c.meter})
					ui.Box().Style(s.Width(k.D(c.value))).Children(func() { pixel.Text(hours(l), pixel.TextOptions{Slot: pixel.Faint}) })
				})
			})
		})
	})
}

// show draws text unnamed, beside an element that names it.
func show(k pixel.Kit, text string, w int) {
	el := ui.Box().Style(s.Width(k.D(w)), s.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Text(0, 0, pixel.Wrap(text, w, 1)[0], pixel.Ink, 1) }, nil)
}
