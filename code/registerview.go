package code

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// CPU is a 6502's registers; P holds the flags.
type CPU struct {
	A, X, Y, SP, P uint8
	PC             uint16
}

type RegisterViewOptions struct{}

const flags = "NV-BDIZC"

// register is one named row's value.
type register struct {
	name string
	wide bool
	of   func(CPU) uint16
}

var registers = []register{
	{"A", false, func(c CPU) uint16 { return uint16(c.A) }},
	{"X", false, func(c CPU) uint16 { return uint16(c.X) }},
	{"Y", false, func(c CPU) uint16 { return uint16(c.Y) }},
	{"SP", false, func(c CPU) uint16 { return uint16(c.SP) }},
	{"PC", true, func(c CPU) uint16 { return c.PC }},
}

// RegisterView shows registers and flags; the last change lights.
func RegisterView(text string, cpu func() CPU, o RegisterViewOptions) ui.Element {
	need("RegisterView", text, "cpu", cpu)
	k, now := pixel.K(), ui.NewMemo(cpu)
	last, flipped := now.Peek(), ui.NewSignal(CPU{})
	ui.Watch(now.Get, func(c, _ CPU) {
		if c != last {
			flipped.Set(CPU{A: last.A ^ c.A, X: last.X ^ c.X, Y: last.Y ^ c.Y, SP: last.SP ^ c.SP, P: last.P ^ c.P, PC: last.PC ^ c.PC})
			last = c
		}
	})
	reads := func() {
		now.Get()
		flipped.Get()
	}
	col := ui.Column().Style(style.Gap(k.D(1))).Role(ui.RoleGroup).Label(text)
	return col.Children(func() {
		for _, r := range registers {
			digits := 2
			if r.wide {
				digits = 4
			}
			hexed := func(c CPU) string { return fmt.Sprintf("$%0*X", digits, r.of(c)) }
			el := ui.Box().Style(style.Size(k.D(120), style.Length(k.D(pixel.LineHeight)))).Role(ui.RoleText).
				Label(func() string { return r.name + " " + hexed(now.Get()) })
			pixel.Paint(k, el, func(g pixel.Canvas) {
				c, fl := now.Peek(), flipped.Peek()
				g.Micro(0, 4, r.name, pixel.Faint, 1)
				ink := pixel.Ink
				if r.of(fl) != 0 {
					ink = pixel.Accent
				}
				g.Text(12, 0, hexed(c), ink, 1)
				if !r.wide {
					bits(g, 52, uint8(r.of(c)), uint8(r.of(fl)))
				}
			}, reads)
		}
		flagRow(k, now, flipped, reads)
	})
}

// flagRow boxes the P bits; set ones fill, flipped ring.
func flagRow(k pixel.Kit, now *ui.Memo[CPU], flipped *ui.Signal[CPU], reads func()) {
	el := ui.Box().Style(style.Size(k.D(8*9), style.Length(k.D(14)))).Role(ui.RoleText).
		Label(func() string { return fmt.Sprintf("P $%02X", now.Get().P) }).
		Description(func() string {
			set := []string{}
			for i := range 8 {
				if now.Get().P&(0x80>>i) != 0 && flags[i] != '-' {
					set = append(set, string(flags[i]))
				}
			}
			return strings.Join(set, " ")
		})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		p, fl := now.Peek().P, flipped.Peek().P
		for i := range 8 {
			x, on, flip := i*9, p&(0x80>>i) != 0, fl&(0x80>>i) != 0
			fill, ink := pixel.Well, pixel.Faint
			if on {
				fill, ink = pixel.Good, pixel.AccentInk
			}
			edge := pixel.Shade
			if flip {
				edge = pixel.Accent
			}
			g.Rect(x, 0, 8, 14, edge)
			g.Rect(x+1, 1, 6, 12, fill)
			g.Micro(x+3-1, 5, string(flags[i]), ink, 1)
		}
	}, reads)
}

// bits draws v's eight bits; flipped ones light.
func bits(g pixel.Canvas, x int, v, flipped uint8) {
	for i := range 8 {
		b, ink := "0", pixel.Faint
		if v&(0x80>>i) != 0 {
			b, ink = "1", pixel.Ink
		}
		if flipped&(0x80>>i) != 0 {
			ink = pixel.Accent
		}
		g.Micro(x+i*4+i/4*2, 4, b, ink, 1)
	}
}
