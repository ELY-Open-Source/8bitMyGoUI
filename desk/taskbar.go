package desk

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// TaskWindow is an open window's button.
type TaskWindow struct{ ID, Title string }

type TaskbarOptions struct {
	// Programs fill the START menu; none leaves START out.
	Programs func() []Program
	// Tray icons sit by the clock.
	Tray func() []TrayIcon
	// Width is in dots; zero means 320.
	Width int
	// OnLaunch hears a program run; OnTray a tray icon pressed.
	OnLaunch func(path string)
	OnTray   func(id string)
}

const taskW = 72

// Taskbar: START, a button per window, tray and clock.
func Taskbar[V ui.ListValue[TaskWindow]](text string, windows V, active *ui.Signal[string], o TaskbarOptions) ui.Element {
	k := pixel.K()
	need(active != nil, "Taskbar", text, "non-nil active signal")
	all := listed("Taskbar", text, windows, func(w TaskWindow) string { return w.ID }, func([]TaskWindow) {})
	index := func(id string) int {
		for i, w := range all.Peek() {
			if w.ID == id {
				return i
			}
		}
		return -1
	}
	w := pixel.Or("Taskbar Width", o.Width, 320)
	row := ui.Row().Style(style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight+10)), style.Padding(k.D(3)), style.Gap(k.D(3)), style.Align(style.Center)).
		Role(ui.RoleToolbar).Label(text)
	cur := ui.NewSignal(max(0, index(active.Peek())))
	programs := func() bool { return o.Programs != nil && len(o.Programs()) > 0 }
	tray := func() bool { return o.Tray != nil && len(o.Tray()) > 0 }
	// Closed windows leave the cursor on the last one.
	ui.Watch(func() int { return len(all.Get()) }, func(n, _ int) {
		if n > 0 {
			cur.Set(min(cur.Peek(), n-1))
		}
	})
	now := minute(func() bool { return true })
	pixel.Paint(k, row, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, 0, g.W, pixel.Lit)
	}, nil)
	return row.Children(func() {
		pixel.Show(programs, func() {
			StartMenu(k.Msg("start"), o.Programs, func(path string) {
				if o.OnLaunch != nil {
					o.OnLaunch(path)
				}
			})
		})
		// Window buttons share the room; arrows reach any past it.
		room := ui.Box().Style(style.Grow(1), style.Height(k.D(pixel.LineHeight+4)), style.Overflow(style.Clip))
		room.Children(func() {
			pixel.Show(func() bool { return len(all.Get()) > 0 }, func() {
				free := func() int {
					width := room.Size().Get().Width
					return int(width / k.Dot())
				}
				bw := func() int { return max(24, min(taskW, free()/max(1, len(all.Get())))) }
				// Past the room, the buttons slide so the cursor shows.
				first := 0
				slid := ui.NewMemo(func() int {
					at, fit := max(0, min(cur.Get(), len(all.Get())-1)), max(1, free()/bw())
					first = max(0, min(first, at, len(all.Get())-fit))
					if at >= first+fit {
						first = at - fit + 1
					}
					return first
				})
				el := pixel.Pad(k.Msg("open_windows"), func() pixel.Cells {
					n := max(1, len(all.Get()))
					return pixel.Cells{Cols: n, N: len(all.Get()), W: bw(), H: pixel.LineHeight + 4}
				}, cur, func(i int) {
					// Pressing the active window's button minimizes it.
					id := all.Peek()[i].ID
					if id == active.Peek() {
						id = ""
					}
					active.Set(id)
					slog.Debug("8bit: taskbar window", "label", text, "active", id)
					row.SetChanged()
				})
				el.Style(style.Position(style.Absolute), style.Left(func() float32 { return -k.D(slid.Get() * bw()) }), style.Top(0))
				el.Description(ui.NewMemo(func() string {
					list := all.Get()
					if len(list) == 0 {
						return ""
					}
					return list[max(0, min(cur.Get(), len(list)-1))].Title
				}))
				pixel.Paint(k, el, func(g pixel.Canvas) {
					st := g.State(el)
					list := all.Peek()
					each := bw()
					for i, win := range list {
						x, look := i*each, pixel.Raised
						on := win.ID == active.Peek()
						if on {
							look = pixel.Sunken
						}
						g.Frame(x+1, 0, each-2, g.H, look, pixel.Face)
						if on {
							g.Checker(x+3, 2, each-6, g.H-4, pixel.Lit)
						}
						if i == max(0, min(cur.Peek(), len(list)-1)) && st.Focus {
							g.Cursor(x+3, 3, each-6, g.H-6)
						}
						g.Text(x+5, 2, pixel.Wrap(win.Title, each-10, 1)[0], pixel.Ink, 1)
					}
					g.Finish(st)
				}, func() {
					all.Get()
					cur.Get()
					active.Get()
				})
			})
		})
		box := ui.Row().Style(style.Gap(k.D(4)), style.Padding(k.D(2), k.D(4)), style.Align(style.Center))
		pixel.Paint(k, box, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Face)
		}, nil)
		box.Children(func() {
			pixel.Show(tray, func() {
				TrayIcons(k.Msg("tray"), o.Tray, func(id string) {
					if o.OnTray != nil {
						o.OnTray(id)
					}
				})
			})
			pixel.Text(ui.NewMemo(func() string { return now.Get().Format("15:04") }), pixel.TextOptions{})
		})
	})
}
