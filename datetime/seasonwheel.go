package datetime

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// wheel is the season wheel's width in dots.
const wheel = 64

// seasonArt draws each season, clockwise from the top right.
var seasonArt = [4]*pixel.Sprite{icon.Flower, icon.Sun, icon.Leaf, icon.Snowflake}

// SeasonWheel chooses one of four seasons on a wheel.
func SeasonWheel(text string, season *ui.Signal[pixel.Season]) ui.Element {
	needs("SeasonWheel", text, "season signal", season)
	k := pixel.K()
	valid := ui.NewMemo(func() pixel.Season {
		s := season.Get()
		if s > pixel.Winter {
			panic(fmt.Sprintf("datetime: unknown Season %d", s))
		}
		return s
	})
	valid.Peek()
	names := []string{k.Msg("spring"), k.Msg("summer"), k.Msg("autumn"), k.Msg("winter")}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleRadioGroup).Label(text))
	set := func(s pixel.Season) {
		if s == season.Peek() {
			return
		}
		season.Set(s)
		slog.Debug("8bit: season wheel", "label", text, "season", names[s])
		el.SetChanged()
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyRight, ui.KeyDown:
			set((season.Peek() + 1) % 4)
		case ui.KeyLeft, ui.KeyUp:
			set((season.Peek() + 3) % 4)
		case ui.KeyEnter, ui.KeySpace:
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= k.D(wheel) || ev.Y >= k.D(wheel) {
			return
		}
		set(pixel.Season(quarter(int(ev.X/k.Dot())-wheel/2, int(ev.Y/k.Dot())-wheel/2)))
	})
	el.Description(func() string { return names[valid.Get()] })
	el.Style(style.Width(k.D(wheel)), style.Height(k.D(wheel)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, at := g.State(el), int(valid.Peek())
		mid, rad := wheel/2, wheel/2-1
		g.Disc(mid, mid, rad, pixel.Face)
		// The chosen quarter lights dot by dot inside the rim.
		for y := range wheel {
			for x := range wheel {
				dx, dy := x-mid, y-mid
				if quarter(dx, dy) == at && dx*dx+dy*dy <= (rad-1)*(rad-1) {
					g.Dot(x, y, pixel.AccentLit)
				}
			}
		}
		g.Circle(mid, mid, rad, pixel.Edge)
		g.VLine(mid, 1, wheel-2, pixel.Edge)
		g.HLine(1, mid, wheel-2, pixel.Edge)
		for i, sp := range seasonArt {
			x, y := mid+6, mid-6-sp.H
			if i == 1 || i == 2 {
				y = mid + 6
			}
			if i >= 2 {
				x = mid - 6 - sp.W
			}
			ink := pixel.Faint
			if i == at {
				ink = pixel.Accent
			}
			g.Sprite(x, y, sp, 0, ink, 1)
		}
		g.Finish(st)
	}, func() { valid.Get() })
	return el
}

// quarter is an offset's quarter, clockwise from the top right.
func quarter(dx, dy int) int {
	switch {
	case dx >= 0 && dy < 0:
		return 0
	case dx >= 0:
		return 1
	case dy >= 0:
		return 2
	}
	return 3
}
