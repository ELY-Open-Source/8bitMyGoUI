package desk

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AppWindowOptions struct {
	// The body's Width and Height are dots; zeros mean 160×100.
	Width, Height int
	// Room is its area in dots; zero leaves it open.
	Room [2]int
	// OnClose hears the close box.
	OnClose func()
}

// AppWindow floats at x, y; drag or arrow its bar.
func AppWindow(title string, x, y *ui.Signal[int], o AppWindowOptions, content func()) ui.Element {
	k := pixel.K()
	need(x != nil && y != nil, "AppWindow", title, "non-nil x and y signals")
	need(content != nil, "AppWindow", title, "non-nil content")
	w, h := pixel.Or("AppWindow Width", o.Width, 160), pixel.Or("AppWindow Height", o.Height, 100)
	// The bar needs room for a grip and close box.
	if w < 40 {
		panic(fmt.Sprintf("desk: AppWindow Width %d is under 40", w))
	}
	// The window is its body, bar and frame.
	ww, wh := w+6, h+pixel.LineHeight+10
	if o.Room[0] > 0 && o.Room[0] < ww || o.Room[1] > 0 && o.Room[1] < wh {
		panic(fmt.Sprintf("desk: AppWindow %d×%d does not fit its Room %v", ww, wh, o.Room))
	}
	hold := func(px, py int) (int, int) {
		if o.Room[0] > 0 {
			px = min(px, o.Room[0]-ww)
		}
		if o.Room[1] > 0 {
			py = min(py, o.Room[1]-wh)
		}
		return max(0, px), max(0, py)
	}
	// The app's own places are held in the room too.
	ui.Watch(func() [2]int { return [2]int{x.Get(), y.Get()} }, func(at, _ [2]int) {
		px, py := hold(at[0], at[1])
		x.Set(px)
		y.Set(py)
	})
	win := ui.Column().Style(style.Position(style.Absolute), style.Width(k.D(ww)), style.Padding(k.D(3)), style.Gap(k.D(2)),
		style.Left(func() float32 { return k.D(x.Get()) }), style.Top(func() float32 { return k.D(y.Get()) })).Role(ui.RoleGroup).Label(title)
	move := func(dx, dy int) {
		px, py := hold(x.Peek()+dx, y.Peek()+dy)
		if px == x.Peek() && py == y.Peek() {
			return
		}
		x.Set(px)
		y.Set(py)
		slog.Debug("8bit: app window", "title", title, "x", px, "y", py, "closed", false)
		win.SetChanged()
	}
	pixel.Paint(k, win, func(g pixel.Canvas) {
		g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
	}, nil)
	return win.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
			bar := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(title).Description(k.Msg("arrows_move")))
			// rest keeps a drag's part-dot for the next move.
			var last ui.Point
			var rest [2]float32
			held := false
			bar.OnPointer(func(ev ui.PointerEvent) {
				switch {
				case ev.Kind == ui.PointerPress && ev.Button == 0:
					held, last = true, ev.Window
				case ev.Kind == ui.PointerMove && held:
					rest[0], rest[1] = rest[0]+(ev.Window.X-last.X)/k.Dot(), rest[1]+(ev.Window.Y-last.Y)/k.Dot()
					last = ev.Window
					dx, dy := int(rest[0]), int(rest[1])
					rest[0], rest[1] = rest[0]-float32(dx), rest[1]-float32(dy)
					move(dx, dy)
				case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
					held = false
				}
			})
			bar.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 {
					return false
				}
				switch ev.Key {
				case ui.KeyLeft:
					move(-4, 0)
				case ui.KeyRight:
					move(4, 0)
				case ui.KeyUp:
					move(0, -4)
				case ui.KeyDown:
					move(0, 4)
				default:
					return false
				}
				return true
			})
			bar.Style(style.Grow(1), style.Height(k.D(pixel.LineHeight+2)))
			pixel.Paint(k, bar, func(g pixel.Canvas) {
				barLook(g, title, win.FocusWithin())
				g.Finish(g.State(bar))
			}, func() { win.FocusWithin() })
			input.IconButton(pixel.Fixed(icon.Close), k.Msg("close"), func() {
				slog.Debug("8bit: app window", "title", title, "x", x.Peek(), "y", y.Peek(), "closed", true)
				if o.OnClose != nil {
					o.OnClose()
				}
			}, input.IconButtonOptions{Size: input.Small})
		})
		body := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(h)), style.Overflow(style.Clip))
		// Off, the body is veiled and its content rests inert.
		off := ui.NewSignal(false)
		body.DrawOver(func(p *ui.Painter, r ui.Rect) {
			g := k.Canvas(p, r)
			now := g.State(body).Disabled
			if now != off.Peek() {
				ui.Current().Post(func() { off.Set(now) })
			}
			if now {
				g.Checker(0, 0, g.W, g.H, pixel.Face)
			}
		})
		body.Children(func() { pixel.Scope(pixel.Settings{Inert: off.Get}, content) })
	})
}
