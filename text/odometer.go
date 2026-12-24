package text

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type OdometerOptions struct {
	// Digits is zero for as many as value has.
	Digits int
	Slot   pixel.Slot
}

const odoCell = 10

// reel is the number the wheels show; last −1 rests.
type reel struct {
	shown float64
	last  int
}

// to rolls toward target as now steps, true at rest.
func (m *reel) to(target float64, still bool, now func() int) bool {
	if still || m.shown == target {
		m.shown, m.last = target, -1
		return true
	}
	// S5 caps steps at 15 fps; two rolls a step.
	step := now()
	if m.last >= 0 {
		for i := 0; i < 2*(step-m.last) && m.shown != target; i++ {
			m.shown = roll(m.shown, target)
		}
	}
	m.last = step
	return false
}

// Odometer rolls its digits toward value, step by step.
func Odometer(value func() int, o OdometerOptions) ui.Element {
	if value == nil {
		panic("text: Odometer requires non-nil value")
	}
	read := ui.NewMemo(value)
	// Counted as text, so the largest int needs no float.
	exact := words("Odometer", func() string { return strconv.Itoa(read.Get()) }, o.Slot)
	digits := ui.NewMemo(func() int {
		value := read.Get()
		if value < 0 {
			panic(fmt.Sprintf("text: Odometer value %d is negative", value))
		}
		digits := pixel.Or("Odometer Digits", o.Digits, len(exact.Get()))
		if len(exact.Get()) > digits {
			panic(fmt.Sprintf("text: Odometer value %d needs more than %d digits", value, digits))
		}
		return digits
	})
	k, h := pixel.K(), pixel.LineHeight+2
	m, c, landed := reel{last: -1}, ui.Current(), false
	type goal struct {
		value int
		still bool
	}
	// Out of view nothing paints, yet a roll keeps time.
	ui.Watch(func() goal { return goal{read.Get(), k.Reduce().Get()} }, func(v, was goal) {
		// The first value stands at once.
		if !landed {
			landed, m.shown = true, float64(v.value)
			return
		}
		now := func() int { return frame(c.Now(), 15) }
		m.to(float64(was.value), was.still, now)
		m.last = now()
	})
	width := func(string) int { return digits.Get() * odoCell }
	return block(k, exact, width, h, func(g pixel.Canvas, s string) {
		digits := digits.Peek()
		settled := m.to(float64(read.Peek()), g.Reduce(), func() int { return g.Step(15) })
		// At rest digits come from the int; floats would round.
		s = strings.Repeat("0", digits-len(s)) + s
		for i := range digits {
			x := (digits - 1 - i) * odoCell
			d, frac := int(s[digits-1-i]-'0'), 0.0
			if !settled {
				d, frac = wheel(m.shown, i)
			}
			g.Frame(x, 0, odoCell-1, h, pixel.Sunken, pixel.Well)
			g.Clip(x+2, 2, odoCell-5, h-4, func() {
				y := 1 - int(frac*float64(h))
				g.Text(x+2, y, strconv.Itoa(d), o.Slot, 1)
				g.Text(x+2, y+h, strconv.Itoa((d+1)%10), o.Slot, 1)
			})
		}
	})
}

// roll moves shown a step toward target, faster when far.
func roll(shown, target float64) float64 {
	diff := target - shown
	stride := max(0.25, math.Abs(diff)/6)
	// Near 2^53 a step may not move; then land.
	next := shown + math.Copysign(stride, diff)
	if math.Abs(diff) <= stride || next == shown {
		return target
	}
	return next
}

// wheel is digit i of shown and its roll.
func wheel(shown float64, i int) (d int, frac float64) {
	place := math.Pow10(i)
	v := shown / place
	d = int(math.Floor(v)) % 10
	if lower := math.Mod(shown, place); lower > place-1 {
		frac = lower - (place - 1)
	}
	return d, frac
}
