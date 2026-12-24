package code

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CodeBlockOptions struct {
	// OnCopy hears that the source went to the clipboard.
	OnCopy func()
}

// CodeBlock colors Go-like source by slot, numbers lines, copies.
func CodeBlock[V ui.StringValue](text string, src V, o CodeBlockOptions) ui.Element {
	need("CodeBlock", text, "source", src)
	k, c, read := pixel.K(), ui.Current(), pixel.Str(src)
	tidied := ui.NewMemo(func() string { return tidy(read.Get()) })
	// The button says COPIED! for two seconds.
	at := ui.NewSignal(time.Time{})
	now := pixel.At(func(time.Time) time.Time { return at.Get().Add(2 * time.Second) })
	label := func() string {
		if t := at.Get(); !t.IsZero() && now.Get().Sub(t) < 2*time.Second {
			return k.Msg("copied")
		}
		return k.Msg("copy")
	}
	return layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 3}, func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			pixel.Text(text, pixel.TextOptions{Slot: pixel.Faint}).Style(style.Grow(1))
			input.Button(label, func() {
				s := tidied.Peek()
				c.WriteClipboard(s)
				at.Set(c.Now())
				slog.Debug("8bit: code block copied", "label", text, "lines", strings.Count(s, "\n")+1)
				if o.OnCopy != nil {
					o.OnCopy()
				}
			}, input.ButtonOptions{Size: input.Small})
		})
		pixel.Dynamic(func() { sourceLines(k, tidied.Get()) })
	})
}

// sourceLines draws each line with its number.
func sourceLines(k pixel.Kit, src string) {
	lines, slots := strings.Split(src, "\n"), paint(src)
	gutter := pixel.Measure(strconv.Itoa(len(lines))) + 6
	off := 0
	for i, l := range lines {
		from := off
		off += len(l) + 1
		el := ui.Box().Style(style.Size(k.D(gutter+pixel.Measure(l)), style.Length(k.D(pixel.LineHeight)))).Role(ui.RoleText).Label(l)
		pixel.Paint(k, el, func(g pixel.Canvas) {
			n := strconv.Itoa(i + 1)
			g.Text(gutter-6-pixel.Measure(n), 0, n, pixel.Faint, 1)
			colored(g, gutter, 0, l, slots[from:from+len(l)])
		}, nil)
	}
}
