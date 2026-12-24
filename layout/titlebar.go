package layout

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	closeGlyph = pixel.MustSprite(`
		#...#
		.#.#.
		..#..
		.#.#.
		#...#
	`)
	minimizeGlyph = pixel.MustSprite(`
		.....
		.....
		.....
		.....
		#####
	`)
)

type TitleBarOptions struct {
	// NoMinimize leaves out the minimize box.
	NoMinimize bool
	OnClose    func()
	OnMinimize func()
}

// TitleBar is a striped bar: title, close box, minimize box.
func TitleBar[L ui.StringValue](title L, o TitleBarOptions) ui.Element {
	given("TitleBar", "", "title", title)
	k, name := pixel.K(), pixel.Str(title)
	root := ui.Row().Role(ui.RoleGroup).Label(name)
	root.Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight+2)), s.Padding(0, k.D(4)))
	pixel.Paint(k, root, func(g pixel.Canvas) {
		title := name.Peek()
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, g.H-1, g.W, pixel.Edge)
		for y := 4; y < g.H-4; y += 2 {
			g.HLine(2, y, g.W-4, pixel.Shade)
		}
		tw := pixel.Measure(title)
		x := (g.W - tw) / 2
		g.Rect(x-6, 0, tw+12, g.H-1, pixel.Face)
		g.Text(x, 1, title, pixel.Ink, 1)
	}, func() { name.Get() })
	act := func(event string, on func()) func() {
		return func() {
			slog.Debug("8bit: titlebar", "title", name.Peek(), "event", event)
			if on != nil {
				on()
			}
		}
	}
	return root.Children(func() {
		windowBox(k, closeGlyph, k.Msg("close"), act("close", o.OnClose))
		ui.Spacer()
		if !o.NoMinimize {
			windowBox(k, minimizeGlyph, k.Msg("minimize"), act("minimize", o.OnMinimize))
		}
	})
}

// windowBox is a framed button showing its glyph on hover.
func windowBox(k pixel.Kit, glyph *pixel.Sprite, name string, onClick func()) {
	el := pixel.Shell(ui.ButtonBase().Label(name)).OnClick(onClick)
	el.Style(sized(k.D(11), k.D(11)))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		st, fill := g.State(el), pixel.Face
		if st.Press {
			fill = pixel.Shade
		}
		box(g, pixel.Flat, fill)
		if st.Hover || st.Press || st.Focus {
			g.Sprite(3, 3, glyph, 0, pixel.Ink, 1)
		}
		g.Finish(st)
	})
	k.Follow(el, nil)
}
