package input

import (
	"fmt"
	"log/slog"
	"reflect"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ButtonOptions struct {
	// Variant follows; nil is Normal.
	Variant func() Variant
	// Size is read once.
	Size Size
	// Icon follows; nil shows none.
	Icon func() *pixel.Sprite
	// Loading follows: it shows a spinner and takes no clicks.
	Loading func() bool
	// Label names it for assistive technology; zero uses text.
	Label string
}

// room is what a button's content takes, in dots.
type room struct{ lead, pad, width int }

// Button is a beveled button whose face sinks when pressed.
func Button[T ui.StringValue](text T, onClick func(), o ButtonOptions) ui.Element {
	switch {
	case pixel.IsNil(text) && o.Label != "":
		panic(fmt.Sprintf("input: Button %q requires non-nil text", o.Label))
	case pixel.IsNil(text):
		panic("input: Button requires non-nil text")
	}
	read := pixel.Str(text)
	name := ui.NewMemo(func() string { return label(o.Label, read.Get()) })
	switch {
	// Only a fixed text is a zero value here.
	case o.Label == "" && reflect.ValueOf(text).IsZero():
		panic("input: Button requires non-empty text or Label")
	case onClick == nil:
		panic(fmt.Sprintf("input: Button %q requires non-nil onClick", name.Peek()))
	}
	return button(read, name, onClick, o)
}

// button is a button of checked parts; o.Label is unread.
func button(read, name *ui.Memo[string], onClick func(), o ButtonOptions) ui.Element {
	variant, icon, loading := pixel.Flag(o.Variant), pixel.Flag(o.Icon), pixel.Flag(o.Loading)
	h, pad, top, sc := o.Size.metrics()
	k := pixel.K()
	fit := ui.NewMemo(func() room {
		text, art, r := read.Get(), icon.Get(), room{pad: pad}
		switch {
		case art != nil:
			r.lead = art.W
		case loading.Get():
			r.lead = 3
		}
		switch {
		case text == "" && art != nil:
			r.pad = (h - art.W) / 2
		case text != "" && r.lead > 0:
			r.lead += 3
		}
		r.width = r.lead + pixel.Measure(text)*sc + 2*r.pad
		return r
	})
	el := pixel.Shell(ui.ButtonBase().Label(name).Busy(loading))
	el.Style(style.Width(func() float32 { return k.D(fit.Get().width) }), style.Height(k.D(h)))
	el.OnClick(func() {
		if loading.Peek() {
			return
		}
		slog.Debug("8bit: button", "label", name.Peek())
		onClick()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, in, art := g.State(el), fit.Peek(), icon.Peek()
		if loading.Peek() {
			// It looks off, yet keeps the focus.
			st.Hover, st.Press, st.Disabled = false, false, true
		}
		ink, dy := face(g, variant.Peek(), st, false)
		switch {
		case loading.Peek():
			cy := (h-3)/2 + dy
			for i, d := range [4][2]int{{1, 0}, {2, 1}, {1, 2}, {0, 1}} {
				if g.Step(8)%4 != i {
					g.Dot(in.pad+d[0], cy+d[1], ink)
				}
			}
		case art != nil:
			g.Sprite(in.pad, (h-art.H)/2+dy, art, 0, ink, 1)
		}
		g.Text(in.pad+in.lead, top+dy, read.Peek(), ink, sc)
		g.Finish(st)
	}, func() {
		variant.Get().check()
		icon.Get()
		loading.Get()
		read.Get()
		fit.Get()
	})
	return el
}
