package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CardOptions struct {
	// Title follows; nil or empty shows none.
	Title func() string
	Icon  *pixel.Sprite
	// Footer builds a strip under the body.
	Footer func()
}

// Card is a raised panel: header strip, body, footer.
func Card(o CardOptions, body func()) ui.Element {
	k, title := pixel.K(), pixel.Flag(o.Title)
	given("Card", title.Peek(), "body", body)
	el := ui.Column().Style(s.Padding(k.D(2)))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		box(k.Canvas(p, r), pixel.Raised, pixel.Face)
	})
	k.Follow(el, nil)
	if o.Title != nil {
		el.Role(ui.RoleGroup).Label(title)
	}
	return el.Children(func() {
		cardHeader(k, title, o.Icon)
		ui.Column().Style(s.Padding(k.D(6)), s.Gap(k.D(4))).Children(body)
		if o.Footer != nil {
			foot := ui.Row().Style(s.Padding(k.D(5), k.D(6), k.D(4), k.D(6)), s.Gap(k.D(4)))
			foot.Draw(func(p *ui.Painter, r ui.Rect) {
				g := k.Canvas(p, r)
				g.HLine(0, 0, g.W, pixel.Shade)
				g.HLine(0, 1, g.W, pixel.Lit)
			})
			k.Follow(foot, nil)
			foot.Children(o.Footer)
		}
	})
}

func cardHeader(k pixel.Kit, title *ui.Memo[string], icon *pixel.Sprite) {
	el := ui.Box().Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight+4)))
	el.Hidden(func() bool { return title.Get() == "" && icon == nil })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Accent)
		x := 4
		if icon != nil {
			g.Sprite(x, (g.H-icon.H)/2, icon, 0, pixel.AccentInk, 1)
			x += icon.W + 4
		}
		g.Clip(0, 0, g.W-2, g.H, func() { g.Text(x, 2, title.Peek(), pixel.AccentInk, 1) })
	}, func() { title.Get() })
}
