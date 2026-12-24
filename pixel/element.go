package pixel

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type TextOptions struct {
	Slot Slot
	// Pick follows and replaces Slot, choosing by palette or state.
	Pick func(p *Palette) Slot
	// Scale is 1–4; zero means 1.
	Scale int
	// Wrap breaks lines at the width the layout gives.
	Wrap     bool
	MaxLines int
}

// Text is a pixel-font label that screen readers read.
func Text[V ui.StringValue](text V, o TextOptions) ui.Element {
	if IsNil(text) {
		panic("pixel: Text requires non-nil text")
	}
	k, read, scale := K(), Str(text), max(o.Scale, 1)
	if o.MaxLines < 0 {
		panic(fmt.Sprintf("pixel: Text %q invalid MaxLines %d (>=0; 0 means unlimited)", read.Peek(), o.MaxLines))
	}
	if o.Scale < 0 || o.Scale > 4 {
		panic(fmt.Sprintf("pixel: Text %q invalid Scale %d (must be 1..4)", read.Peek(), o.Scale))
	}
	if o.Slot >= Slots {
		panic(fmt.Sprintf("pixel: Text %q invalid Slot %d (0 to 15)", read.Peek(), o.Slot))
	}
	ink := ui.NewMemo(func() Slot {
		if o.Pick == nil {
			return o.Slot
		}
		s := o.Pick(k.Palette().Get())
		if s >= Slots {
			panic(fmt.Sprintf("pixel: Text %q Pick returned invalid slot %d (0 to 15)", read.Peek(), s))
		}
		return s
	})
	// lines fit room DIPs, or keep their own breaks.
	lines := func(room float32) []string {
		if !o.Wrap {
			return Wrap(read.Peek(), 0, o.MaxLines)
		}
		// Unbounded room overflows an int; no text is this wide.
		return Wrap(read.Peek(), int(min(room, 1e6)/k.Dot())/scale, o.MaxLines)
	}
	// wide is the longest line in DIPs, before any wrapping.
	wide := ui.NewMemo(func() (w float32) {
		for _, l := range Wrap(read.Get(), 0, o.MaxLines) {
			w = max(w, k.D(Measure(l)*scale))
		}
		return w
	})
	el := ui.Box().Label(read).Role(ui.RoleText)
	if !o.Wrap {
		// By Measure alone, a tight row squeezes it to nothing.
		el.Style(style.Width(wide))
	}
	el.Measure(func(maxW, _ float32) (w, h float32) {
		w = wide.Peek()
		if o.Wrap {
			w = min(w, maxW)
		}
		return w, k.D(len(lines(w)) * LineHeight * scale)
	})
	Paint(k, el, func(g Canvas) {
		for i, l := range lines(k.D(g.W)) {
			g.Text(0, i*LineHeight*scale, l, ink.Peek(), scale)
		}
	}, func() {
		read.Get()
		ink.Get()
	})
	ui.Effect(func() {
		read.Get()
		el.Relayout()
	})
	return el
}

// Wrap wraps s to width; past maxLines, an ellipsis.
func Wrap(s string, width, maxLines int) []string {
	if maxLines < 0 {
		panic(fmt.Sprintf("pixel: MaxLines %d", maxLines))
	}
	lines := Lines(s, width)
	if maxLines == 0 || len(lines) <= maxLines {
		return lines
	}
	lines = lines[:maxLines]
	last := []rune(strings.TrimRight(lines[maxLines-1], " "))
	for width > 0 && len(last) > 0 && Measure(string(last)+"…") > width {
		last = last[:len(last)-1]
	}
	lines[maxLines-1] = string(last) + "…"
	return lines
}

// State is how a control looks as it paints.
type State struct{ Hover, Press, Focus, Disabled bool }

// State reads el, whose Draw this is; changes repaint it.
func (g Canvas) State(el ui.Element) State {
	if !el.Valid() {
		panic("pixel: State requires live el element")
	}
	return State{Hover: g.p.Hovered(), Press: g.p.Pressed(), Focus: el.FocusVisible(),
		// Under a veil a control keeps its look.
		Disabled: g.p.Disabled() && !g.k.e.inert.Peek()}
}

// Shell readies a base to draw itself and rest inert.
func Shell(el ui.Element) ui.Element {
	if !el.Valid() {
		panic("pixel: Shell requires live el element")
	}
	Park(el, K().e.inert.Get)
	gather(el)
	return el.FocusRing(false)
}

// Park gives el back the focus it lost to off.
func Park(el ui.Element, off func() bool) {
	switch {
	case !el.Valid():
		panic("pixel: Park requires live el element")
	case off == nil:
		panic("pixel: Park requires non-nil off")
	}
	c := ui.Current()
	held := false
	type state struct{ focus, off bool }
	ui.Watch(func() state { return state{el.Focused(), off()} }, func(now, was state) {
		switch {
		case now.focus:
			held = false
		case was.focus && now.off:
			held = true
		case held && !now.off:
			// Posted, for el's own Disabled may still be on.
			c.Post(func() {
				if !held || off() {
					return
				}
				held = false
				// Focus comes back unless something else took it.
				if !c.Root().FocusWithin() && !c.FocusInOverlay() {
					el.Focus()
				}
			})
		}
	})
}

// Hand is the pointing cursor of focus and menus.
var Hand = MustSprite(`
	.eee......
	elllleeee.
	elllllllle
	elllleeee.
	elllle....
	.eeee.....
`)

// Finish dithers out a disabled control and marks its focus.
func (g Canvas) Finish(st State) {
	if st.Disabled {
		g.Checker(0, 0, g.W, g.H, Face)
	}
	if st.Focus {
		g.FocusMark(0, 0, g.W, g.H)
	}
}

// FocusMark rings a box with dots and points a hand.
func (g Canvas) FocusMark(x, y, w, h int) {
	rx, ry, rw, rh := x-2, y-2, w+4, h+4
	for i := range rw {
		g.ant(rx+i, ry)
		g.ant(rx+i, ry+rh-1)
	}
	for j := 1; j < rh-1; j++ {
		g.ant(rx, ry+j)
		g.ant(rx+rw-1, ry+j)
	}
	g.Sprite(rx-Hand.W-1+g.Step(4)%2, y+(h-Hand.H)/2, Hand, 0, Edge, 1)
}

func (g Canvas) ant(x, y int) {
	if (g.gx+x+g.gy+y)&1 == 0 {
		g.Dot(x, y, Accent)
	}
}
