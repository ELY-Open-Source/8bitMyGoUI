package layout

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HandheldOptions struct {
	// ScreenW×ScreenH is the screen in dots; zero means 160×144.
	ScreenW, ScreenH int
	// Brand is micro text on the body.
	Brand string
	Label string
	// OnPress hears up, down, left, right, a or b.
	OnPress func(button string)
}

const bezel = 8

// Handheld is a pocket console around screen; buttons report presses.
func Handheld(o HandheldOptions, screen func()) ui.Element {
	given("Handheld", o.Label, "screen", screen)
	k := pixel.K()
	sw, sh := pixel.Or("Handheld ScreenW", o.ScreenW, 160), pixel.Or("Handheld ScreenH", o.ScreenH, 144)
	press := func(button string) func() {
		return func() {
			slog.Debug("8bit: handheld press", "button", button)
			if o.OnPress != nil {
				o.OnPress(button)
			}
		}
	}
	root := ui.Column().Role(ui.RoleGroup).Label(o.Label)
	root.Style(s.Width(k.D(sw+2*bezel+40)), s.Padding(k.D(10)), s.Gap(k.D(6)), s.Align(s.Center))
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		box(g, pixel.Raised, pixel.Face)
		g.Micro(10, g.H-9, o.Brand, pixel.Shade, 1)
	})
	k.Follow(root, nil)
	return root.Children(func() {
		rim := ui.Box().Style(s.Padding(k.D(bezel), k.D(bezel+10), k.D(bezel), k.D(bezel+10)))
		rim.Draw(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			box(g, pixel.Sunken, pixel.Shade)
			led := pixel.Good
			if g.State(rim).Disabled {
				led = pixel.Faint
			}
			g.Rect(5, g.H/2-1, 3, 3, led)
		})
		k.Follow(rim, nil)
		rim.Children(func() {
			ui.Box().Style(sized(k.D(sw), k.D(sh))).Children(screen)
		})
		right := sw + 2*bezel + 20
		pad := ui.Box().Style(sized(k.D(right), k.D(44)))
		pad.Draw(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			g.Rect(15, 18, 9, 9, pixel.Edge)
		})
		k.Follow(pad, nil)
		pad.Children(func() {
			consoleKey(k, k.Msg("up"), 15, 7, 9, 11, false, press("up"))
			consoleKey(k, k.Msg("left"), 4, 18, 11, 9, false, press("left"))
			consoleKey(k, k.Msg("right"), 24, 18, 11, 9, false, press("right"))
			consoleKey(k, k.Msg("down"), 15, 27, 9, 11, false, press("down"))
			consoleKey(k, "B", right-44, 18, 15, 15, true, press("b"))
			consoleKey(k, "A", right-24, 10, 15, 15, true, press("a"))
		})
	})
}

// consoleKey is a d-pad arm, or a round button.
func consoleKey(k pixel.Kit, name string, x, y, w, h int, round bool, press func()) {
	el := pixel.Shell(ui.ButtonBase().Label(name)).OnClick(press)
	el.Style(s.Position(s.Absolute), s.Left(k.D(x)), s.Top(k.D(y)), sized(k.D(w), k.D(h)))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		st, dy := g.State(el), 0
		if st.Press {
			dy = 1
		}
		if round {
			g.Disc(w/2, h/2, w/2, pixel.Edge)
			g.Disc(w/2, h/2-1+dy, w/2-1, pixel.Accent)
			g.Micro(w/2-1, h/2-3+dy, name, pixel.AccentInk, 1)
		} else {
			g.Rect(0, dy, g.W, g.H-dy, pixel.Edge)
			g.Rect(1, 1+dy, g.W-2, 1, pixel.Faint)
		}
		g.Finish(st)
	})
	k.Follow(el, nil)
}
