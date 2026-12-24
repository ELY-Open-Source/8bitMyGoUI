package gallery

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Dot is the gallery's DIPs per dot.
const Dot = 2

// App is the gallery that native and web share.
type App struct {
	router  *ui.Router
	palette *ui.Signal[int]
	locale  *ui.Signal[pixel.Locale]
	started *ui.Signal[bool]
	query   *ui.Signal[string]
	logs    map[string][]string
	// logged counts the events, for the log panel to follow.
	logged *ui.Signal[int]
	// relang gives the remade language button the focus back.
	relang bool
}

// New starts at path; the boot screen shows first.
func New(path string) *App {
	r := ui.NewRouter(path)
	r.Transition = ui.PageNone
	return &App{router: r, palette: ui.NewSignal(0), locale: ui.NewSignal(pixel.Locale(0)),
		started: ui.NewSignal(false), query: ui.NewSignal(""), logs: map[string][]string{}, logged: ui.NewSignal(0)}
}

// Path is the page shown, for the web address bar.
func (a *App) Path() string { return a.router.Location() }

// Go opens path, skipping boot and clearing search.
func (a *App) Go(path string) {
	a.started.Set(true)
	a.query.Set("")
	if path != a.router.Location() {
		slog.Debug("8bit: gallery go", "path", path)
		a.router.Push(path)
	}
}

// View is the window's content.
func (a *App) View() {
	pixel.Use(pixel.Settings{Palette: func() *pixel.Palette { return pixel.Palettes[a.palette.Get()] }, Dot: Dot})
	// Locale is read once, so a switch remakes the view.
	pixel.DynamicOn(a.locale.Get, func(l pixel.Locale) {
		pixel.Scope(pixel.Settings{Locale: l}, func() { pixel.Show(a.started.Get, a.frame, a.boot) })
	})
}

// frame is the gallery around its pages.
func (a *App) frame() {
	var search ui.Element
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		search = a.topBar()
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			a.sidebar()
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(a.content)
		})
		a.statusBar()
	})
	a.keys(search)
}

// keys are window shortcuts, which leave typing to a field.
func (a *App) keys(search ui.Element) {
	ui.Shortcut(0, ui.KeySlash, func() { search.Focus() })
	ui.Shortcut(0, ui.KeyP, func() { a.setPalette(a.palette.Peek() + 1) })
	ui.Shortcut(ui.Shift, ui.KeyP, func() { a.setPalette(a.palette.Peek() - 1) })
	ui.Shortcut(0, ui.KeyBracketLeft, func() { a.step(-1) })
	ui.Shortcut(0, ui.KeyBracketRight, func() { a.step(1) })
}

func (a *App) setPalette(i int) {
	n := len(pixel.Palettes)
	i = (i%n + n) % n
	a.palette.Set(i)
	slog.Debug("8bit: gallery palette", "name", pixel.Palettes[i].Name)
}

// step moves to the previous or next entry.
func (a *App) step(d int) {
	all := Entries()
	for i, e := range all {
		if e.Path() == a.router.Path() {
			a.Go(all[((i+d)%len(all)+len(all))%len(all)].Path())
			return
		}
	}
}

// logger records a demo's events for the log panel.
func (a *App) logger(e Entry) func(string) {
	return func(ev string) {
		// The panel shows what was typed; logs never do.
		slog.Debug("8bit: demo", "entry", e.Slug())
		l := append(a.logs[e.Slug()], ev)
		a.logs[e.Slug()] = l[max(0, len(l)-8):]
		a.logged.Set(a.logged.Peek() + 1)
	}
}

func find(slug string) (Entry, bool) {
	for _, e := range Entries() {
		if e.Slug() == slug {
			return e, true
		}
	}
	return Entry{}, false
}

func matches(q string) []Entry {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []Entry
	for _, e := range Entries() {
		if strings.Contains(strings.ToLower(e.Name+" "+e.Zh+" "+e.Slug()), q) {
			out = append(out, e)
		}
	}
	return out
}
