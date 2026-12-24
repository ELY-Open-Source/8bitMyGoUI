package display

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type Side uint8

const (
	Bottom Side = iota
	Top
	Left
	Right
)

type BubbleOptions struct {
	// Tail follows: the side the tail leaves from.
	Tail func() Side
	// At follows, offsetting the tail; zero means 8.
	At func() int
	// Fill is the bubble's slot; zero means Lit.
	Fill pixel.Slot
}

const tailLen = 5

// Bubble is a speech bubble with a tail around children.
func Bubble(o BubbleOptions, children func()) ui.Element {
	k, fill := pixel.K(), slotOr("Bubble", o.Fill, pixel.Lit)
	side, offset := pixel.Flag(o.Tail), pixel.Flag(o.At)
	tail := ui.NewMemo(func() Side {
		s := side.Get()
		if s > Right {
			panic(fmt.Sprintf("display: unknown Side %d", s))
		}
		return s
	})
	at := ui.NewMemo(func() int { return pixel.Or("Bubble At", offset.Get(), 8) })
	el := ui.Column().Style(s.Padding(func() s.Edges {
		pad := [4]int{6, 8, 6, 8}
		pad[[...]int{Bottom: 2, Top: 0, Left: 3, Right: 1}[tail.Get()]] += tailLen
		return s.Pad(k.D(pad[0]), k.D(pad[1]), k.D(pad[2]), k.D(pad[3]))
	}))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		tail, at := tail.Peek(), at.Peek()
		x, y, w, h := 0, 0, g.W, g.H
		switch tail {
		case Bottom:
			h -= tailLen
		case Top:
			y, h = tailLen, h-tailLen
		case Left:
			x, w = tailLen, w-tailLen
		case Right:
			w -= tailLen
		}
		if w < 6 || h < 6 {
			return
		}
		g.Frame(x, y, w, h, pixel.Notched, fill)
		for i := range tailLen {
			n := tailLen - i
			switch tail {
			case Bottom:
				g.HLine(x+at-1, y+h-1+i, n+1, pixel.Edge)
				g.HLine(x+at, y+h-1+i, n-1, fill)
			case Top:
				g.HLine(x+at-1, y-i, n+1, pixel.Edge)
				g.HLine(x+at, y-i, n-1, fill)
			case Left:
				g.VLine(x-i, y+at-1, n+1, pixel.Edge)
				g.VLine(x-i, y+at, n-1, fill)
			case Right:
				g.VLine(x+w-1+i, y+at-1, n+1, pixel.Edge)
				g.VLine(x+w-1+i, y+at, n-1, fill)
			}
		}
	}, func() {
		tail.Get()
		at.Get()
	})
	if children != nil {
		el.Children(children)
	}
	return el
}
