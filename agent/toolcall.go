package agent

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Outcome is how a cast went.
type Outcome int

const (
	Casting Outcome = iota
	OK
	Failed
)

type ToolCallOptions struct {
	// Args show under the spell, cut to a line.
	Args string
	// Width is in dots; zero means 200.
	Width int
}

var glow = []pixel.Slot{pixel.Magic, pixel.Info, pixel.Accent}

// ToolCall is a spell card: CAST, then OK or FAILED.
func ToolCall(tool string, out func() Outcome, o ToolCallOptions) ui.Element {
	need("ToolCall", tool, "out", out)
	k := pixel.K()
	if tool == "" {
		panic(fmt.Sprintf("agent: ToolCall %q with outcome %d", tool, ui.Untrack(out)))
	}
	w := pixel.Or("ToolCall Width", o.Width, 200)
	spell := fmt.Sprintf(k.Msg("cast_tool"), tool)
	type card struct {
		word string
		ink  pixel.Slot
		mark *pixel.Sprite
		side int
	}
	now := ui.NewMemo(func() card {
		out := out()
		if out < Casting || out > Failed {
			panic(fmt.Sprintf("agent: ToolCall %q with outcome %d", tool, out))
		}
		// The outcome takes the right; the spell keeps some room.
		v := card{word: k.Msg("casting"), ink: pixel.Info, side: 13}
		switch out {
		case OK:
			v.word, v.ink, v.mark = k.Msg("ok"), pixel.Good, icon.Check
		case Failed:
			v.word, v.ink, v.mark = k.Msg("failed"), pixel.Bad, icon.Close
		}
		if v.mark != nil {
			v.side = 16 + pixel.Measure(v.word)
		}
		if w < v.side+60 {
			panic(fmt.Sprintf("agent: ToolCall Width %d is under %d", w, v.side+60))
		}
		return v
	})
	h := pixel.LineHeight + 6
	if o.Args != "" {
		h += pixel.LineHeight
	}
	el := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(h))).Role(ui.RoleImage).Label(spell).Description(func() string {
		if o.Args != "" {
			return o.Args + ", " + now.Get().word
		}
		return now.Get().word
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := now.Peek()
		word, ink, mark := v.word, v.ink, v.mark
		g.Frame(0, 0, w, h, pixel.Raised, pixel.Face)
		g.Rect(2, 2, 2, h-4, ink)
		x, rune := w-4-v.side, pixel.Magic
		if mark == nil {
			// The rune and dots glow in turn while it casts.
			step := g.Busy(8)
			rune = pixel.Cycle(glow, step)[0]
			for i := range 3 {
				dot := pixel.Faint
				if i == step%3 {
					dot = pixel.Info
				}
				g.Rect(x+i*5, 10, 3, 3, dot)
			}
		} else {
			g.Sprite(x, 5, mark, 0, ink, 1)
			g.Text(x+16, 3, word, ink, 1)
		}
		g.Sprite(7, 5, icon.Sparkle, 0, rune, 1)
		g.Text(22, 3, pixel.Wrap(spell, x-26, 1)[0], pixel.Ink, 1)
		if o.Args != "" {
			g.Text(22, 3+pixel.LineHeight, pixel.Wrap(o.Args, w-26, 1)[0], pixel.Faint, 1)
		}
	}, func() { now.Get() })
	return el
}
