package text

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LinkOptions struct {
	// OnClick runs after the page was asked for.
	OnClick func()
}

// Link is underlined text opening url on click or Enter.
func Link[L, U ui.StringValue](label L, url U, o LinkOptions) ui.Element {
	k, c, name := pixel.K(), ui.Current(), words("Link", label)
	to := words(fmt.Sprintf("Link %q url", name.Peek()), url)
	width := func() float32 { return k.D(pixel.Measure(name.Get()) + 2) }
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleLink).Label(name).Description(to))
	el.Style(style.Width(width), style.Height(k.D(pixel.LineHeight)), style.Cursor(style.CursorPointer))
	el.OnClick(func() {
		slog.Debug("8bit: link open", "url", to.Peek())
		c.OpenURL(to.Peek())
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, ink := g.State(el), pixel.Info
		switch {
		case st.Disabled:
			ink = pixel.Faint
		case st.Press:
			g.Rect(0, 0, g.W, g.H, pixel.Shade)
		case st.Hover:
			g.Rect(0, 0, g.W, g.H, pixel.Lit)
		}
		g.Text(1, 0, name.Peek(), ink, 1)
		if !st.Disabled {
			g.HLine(1, pixel.LineHeight-2, pixel.Measure(name.Peek()), ink)
		}
		if st.Focus {
			g.FocusMark(0, 0, g.W, g.H)
		}
	}, func() { name.Get() })
	return el
}
