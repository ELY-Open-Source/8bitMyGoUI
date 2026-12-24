package feedback

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CountUpOptions struct {
	// Scale is 1–4; zero means 1.
	Scale int
	Slot  pixel.Slot
}

// counting runs from one value to the next.
type counting struct {
	from, to int
	at       time.Time
}

// CountUp counts to a new value in eight steps.
func CountUp(value func() int, o CountUpOptions) ui.Element {
	need("CountUp", "value", value)
	k, c := pixel.K(), ui.Current()
	sc := pixel.Or("CountUp Scale", o.Scale, 1)
	within("CountUp", "Scale", sc, 4)
	within("CountUp", "Slot", int(o.Slot), int(pixel.Slots)-1)
	v := ui.NewMemo(value)
	s := ui.NewSignal(counting{})
	shown := func(s counting, now time.Time) int {
		step := 8
		if !k.Reduce().Peek() {
			step = stepAt(s.at, now, 15, 8)
		}
		return lerp(s.from, s.to, step)
	}
	first := true
	ui.Watch(v.Get, func(to, _ int) {
		if first {
			first = false
			s.Set(counting{from: to, to: to})
			return
		}
		s.Set(counting{from: shown(s.Peek(), c.Now()), to: to, at: c.Now()})
	})
	step := run(func() time.Time { return s.Get().at }, 15, 8)
	n := ui.NewMemo(func() int {
		now := s.Get()
		if k.Reduce().Get() {
			return now.to
		}
		return lerp(now.from, now.to, step.Get())
	})
	width := func() float32 {
		now := s.Get()
		return k.D(max(pixel.Measure(strconv.Itoa(now.from)), pixel.Measure(strconv.Itoa(now.to))) * sc)
	}
	el := ui.Box().Role(ui.RoleText).Label(func() string { return strconv.Itoa(v.Get()) }).
		Style(style.Width(width), style.Height(k.D(pixel.LineHeight*sc)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Text(0, 0, strconv.Itoa(n.Peek()), o.Slot, sc)
	}, func() { n.Get() })
	return el
}

// lerp moves step eighths from a toward b, overflow-free.
func lerp(a, b, step int) int {
	if b >= a {
		d := uint64(b) - uint64(a)
		return int(uint64(a) + d/8*uint64(step) + d%8*uint64(step)/8)
	}
	d := uint64(a) - uint64(b)
	return int(uint64(a) - (d/8*uint64(step) + d%8*uint64(step)/8))
}
