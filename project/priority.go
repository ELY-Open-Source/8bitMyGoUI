package project

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PriorityOptions struct {
	// Scale is 1–4; zero means 1.
	Scale int
}

// Bars rise with the level; # dots take its ink.
var bars = [3]*pixel.Sprite{pixel.MustSprite(`
		............
		............
		.........nnn
		.........nnn
		.........nnn
		.....nnn.nnn
		.....nnn.nnn
		.....nnn.nnn
		.###.nnn.nnn
		.###.nnn.nnn
		.###.nnn.nnn
		.###.nnn.nnn`), pixel.MustSprite(`
		............
		............
		.........nnn
		.........nnn
		.........nnn
		.....###.nnn
		.....###.nnn
		.....###.nnn
		.###.###.nnn
		.###.###.nnn
		.###.###.nnn
		.###.###.nnn`), pixel.MustSprite(`
		............
		............
		.........###
		.........###
		.........###
		.....###.###
		.....###.###
		.....###.###
		.###.###.###
		.###.###.###
		.###.###.###
		.###.###.###`)}

var levelInks = [...]pixel.Slot{pixel.Good, pixel.Warn, pixel.Bad, pixel.Bad}

// Priority is a level's icon; critical is on fire.
func Priority(l func() Level, o PriorityOptions) ui.Element {
	need("Priority", "", "level", l)
	k := pixel.K()
	read := ui.NewMemo(l)
	say := ui.NewMemo(func() string { return read.Get().word(k) })
	s := pixel.Or("Priority Scale", o.Scale, 1)
	if s > 4 {
		panic(fmt.Sprintf("project: Priority Scale %d is past 4", s))
	}
	el := ui.Box().Style(style.Width(k.D(12*s)), style.Height(k.D(12*s))).Role(ui.RoleImage).Label(say)
	pixel.Paint(k, el, func(g pixel.Canvas) { mark(g, 0, 0, read.Peek(), s) }, func() { say.Get() })
	return el
}

// mark draws a level's icon at x, y.
func mark(g pixel.Canvas, x, y int, l Level, s int) {
	art := icon.Flame
	if l < Critical {
		art = bars[l]
	}
	g.Sprite(x, y, art, 0, levelInks[l], s)
}
