package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/fx"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// content hides the pages, not drops them, while searching.
func (a *App) content() {
	searching := func() bool { return strings.TrimSpace(a.query.Get()) != "" }
	in := pixel.Keep()
	a.router.View(func(r *ui.Route) {
		// The gallery only pushes: a left page never returns.
		r.KeepAlive(false)
		in(func() { page(func() { a.route(r) }) })
	}).Style(s.Grow(1)).Hidden(searching)
	pixel.Show(searching, func() {
		pixel.DynamicOn(a.query.Get, func(q string) { page(func() { a.results(q) }) })
	})
}

func (a *App) route(r *ui.Route) {
	switch {
	case r.Match("/"):
		r.Title("8bitMyGoUI")
		a.home()
	case r.Match("/cat/{key}"):
		a.category(r.Param("key"))
	case r.Match("/c/{slug}"), r.Match("/f/{slug}"):
		if e, ok := find(r.Param("slug")); ok && e.Path() == r.Path() {
			r.Title(e.Name)
			a.entry(e)
			return
		}
		a.lost(r.Path())
	default:
		a.lost(r.Path())
	}
}

// page scrolls a page; a router's column would squeeze it.
func page(fn func()) {
	k := pixel.K()
	ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(k.D(8)), s.Gap(k.D(6))).Children(fn)
}

// columns is an equal-column grid that arrows move in.
func columns(n int) ui.Element {
	k := pixel.K()
	return ui.Box().Style(s.Columns(s.Repeat(n, s.Fr(1))), s.Gap(k.D(4)), s.NoShrink(true)).
		FocusGroup(ui.Horizontal | ui.Vertical)
}

func (a *App) home() {
	k := pixel.K()
	// The banner lives in the palette's own season and hour.
	layout.Layers(layout.LayersOptions{}, func() {
		fx.SeasonScene(
			func() pixel.Season { return k.Palette().Get().Season },
			func() int { return hourOf(k.Palette().Get()) },
			fx.SeasonSceneOptions{Height: 96, Label: func() string { return k.Palette().Get().Name + " scene" }},
		).Style(s.Width(s.Fill))
	}, func() {
		ui.Column().Style(s.Padding(k.D(10))).Children(func() {
			text.OutlineText(logo, text.OutlineTextOptions{Slot: pixel.Accent, Scale: 3})
		})
	})
	pixel.Text("Pixel components for MyGo. Every dot sits on the grid; every color comes from sixteen.", pixel.TextOptions{Wrap: true})
	pixel.Text("为 MyGo 打造的像素组件。每个点落在点阵上，每种颜色来自十六格调色板。", pixel.TextOptions{Wrap: true, Slot: pixel.Faint})
	comps := len(Entries()) - count("foundations")
	stats := fmt.Sprintf("%d COMPONENTS  %d CATEGORIES  %d PALETTES", comps, len(Categories)-1, len(pixel.Palettes))
	text.MicroText(stats, text.MicroTextOptions{Slot: pixel.Accent})
	a.palettes()
	// Each grid is one Tab stop; arrows move inside it.
	columns(3).Children(func() {
		for _, cat := range Categories {
			n := count(cat.Key)
			press(40, cat.Name, func() { a.Go("/cat/" + cat.Key) }, func(g pixel.Canvas, st pixel.State) {
				fill := pixel.Face
				if st.Hover {
					fill = pixel.Lit
				}
				g.Frame(0, 0, g.W, g.H, pixel.Window, fill)
				g.Sprite(6, 6, cat.Icon, 0, pixel.Accent, 2)
				g.Text(34, 4, cat.Name, pixel.Ink, 1)
				g.Text(34, 20, cat.Zh, pixel.Faint, 1)
				num := fmt.Sprint(n)
				g.Micro(g.W-pixel.MicroWidth(num)-6, g.H-10, num, pixel.Faint, 1)
			}, nil)
		}
	})
}

// palettes shows each palette in its colors; press to pick.
func (a *App) palettes() {
	k := pixel.K()
	columns(4).Children(func() {
		for i, pal := range pixel.Palettes {
			name := ui.NewMemo(func() string {
				if i == a.palette.Get() {
					return pal.Name + ", " + strings.ToLower(k.Msg("in_use"))
				}
				return pal.Name
			})
			pixel.Scope(pixel.Settings{Palette: pixel.Fixed(pal)}, func() {
				press(30, name, func() { a.setPalette(i) }, func(g pixel.Canvas, st pixel.State) {
					used := i == a.palette.Peek()
					fill := pixel.Face
					if used || st.Hover {
						fill = pixel.Lit
					}
					g.Frame(0, 0, g.W, g.H, pixel.Window, fill)
					for c := range pixel.Slots {
						g.Rect(5+3*c, 4, 3, 8, pixel.Slot(c))
					}
					g.Text(5, 14, pal.Name+" "+pal.Zh, pixel.Ink, 1)
					if used {
						g.Rect(g.W-9, 5, 4, 4, pixel.Accent)
					}
				}, func() { a.palette.Get() })
			})
		}
	})
}

func (a *App) category(key string) {
	var cat Category
	for _, x := range Categories {
		if x.Key == key {
			cat = x
		}
	}
	if cat.Key == "" {
		a.lost("/cat/" + key)
		return
	}
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		display.Icon(cat.Icon, display.IconOptions{Slot: pixel.Accent, Scale: 2})
		text.ShadowText(cat.Name, text.ShadowTextOptions{Scale: 2})
		pixel.Text(cat.Zh, pixel.TextOptions{Slot: pixel.Faint})
	})
	columns(3).Children(func() {
		for _, e := range Entries() {
			if e.Category == key {
				a.card(e)
			}
		}
	})
}

func (a *App) card(e Entry) {
	press(36, e.Name, func() { a.Go(e.Path()) }, func(g pixel.Canvas, st pixel.State) {
		fill := pixel.Face
		if st.Hover {
			fill = pixel.Lit
		}
		g.Frame(0, 0, g.W, g.H, pixel.Raised, fill)
		if e.ID > 0 {
			g.Micro(5, 4, fmt.Sprintf("%03d", e.ID), pixel.Accent, 1)
		}
		g.Text(5, 10, e.Name, pixel.Ink, 1)
		g.Text(g.W-pixel.Measure(e.Zh)-5, 10, e.Zh, pixel.Faint, 1)
	}, nil)
}

func (a *App) entry(e Entry) {
	k, c := pixel.K(), ui.Current()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		if e.ID > 0 {
			text.MicroText(fmt.Sprintf("%03d", e.ID), text.MicroTextOptions{Slot: pixel.Accent, Scale: 2})
		}
		text.ShadowText(e.Name, text.ShadowTextOptions{Scale: 2})
		pixel.Text(e.Zh, pixel.TextOptions{Slot: pixel.Faint})
	})
	pixel.Text(e.Summary, pixel.TextOptions{Wrap: true})
	layout.Panel(layout.PanelOptions{Style: pixel.Window, Padding: 8}, func() { e.Demo(a.logger(e)) }).
		Style(s.MinHeight(k.D(80)), s.NoShrink(true))
	code := strings.ReplaceAll(e.Code(), "\t", "  ")
	ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Start), s.NoShrink(true)).Children(func() {
		layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 2}, func() {
			codeView(e.Name, code)
		}).Style(s.Grow(1), s.MinWidth(0))
		ui.Column().Style(s.Width(k.D(140)), s.Gap(k.D(4))).Children(func() {
			input.Button("COPY CODE", func() {
				c.WriteClipboard(code)
				a.logger(e)("code copied")
			}, input.ButtonOptions{})
			layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 2}, func() {
				pixel.DynamicOn(a.logged.Get, func(int) {
					for _, l := range a.logs[e.Slug()] {
						pixel.Text("> "+l, pixel.TextOptions{Slot: pixel.Faint, MaxLines: 1})
					}
				})
			}).Style(s.Height(k.D(140)))
		})
	})
	ui.Row().Style(s.Gap(k.D(4)), s.NoShrink(true)).Children(func() {
		input.Button("◀ PREV", func() { a.step(-1) }, input.ButtonOptions{})
		input.Button("NEXT ▶", func() { a.step(1) }, input.ButtonOptions{})
	})
}

// codeView scrolls a demo's source both ways, also by keys.
func codeView(name, code string) {
	k := pixel.K()
	view := pixel.Shell(ui.ScrollView().Focusable().Label(name)).
		Style(s.Height(k.D(160)), s.NoShrink(true), s.Overflow(s.ScrollBoth))
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if view.FocusVisible() {
			g := k.Canvas(p, r)
			g.Checker(0, 0, g.W, 1, pixel.Accent)
			g.Checker(0, g.H-1, g.W, 1, pixel.Accent)
			g.Checker(0, 0, 1, g.H, pixel.Accent)
			g.Checker(g.W-1, 0, 1, g.H, pixel.Accent)
		}
	})
	view.Children(func() { codeBlock(code) })
}

func codeBlock(code string) {
	k := pixel.K()
	lines := strings.Split(strings.TrimRight(code, "\n"), "\n")
	w := 0
	for _, l := range lines {
		w = max(w, pixel.Measure(l))
	}
	box := ui.Box().Style(s.Size(k.D(w), s.Length(k.D(len(lines)*pixel.LineHeight))), s.NoShrink(true), s.AlignSelf(s.Start)).Label(code)
	pixel.Paint(k, box, func(g pixel.Canvas) {
		for i, l := range lines {
			ink := pixel.Ink
			if strings.HasPrefix(strings.TrimSpace(l), "//") {
				ink = pixel.Faint
			}
			g.Text(0, i*pixel.LineHeight, l, ink, 1)
		}
	}, nil)
}

func (a *App) results(q string) {
	found := matches(q)
	pixel.Text(fmt.Sprintf("%d results for %q", len(found), strings.TrimSpace(q)), pixel.TextOptions{Slot: pixel.Faint})
	columns(3).Children(func() {
		for _, e := range found {
			a.card(e)
		}
	})
}

// lost answers unknown paths with GAME OVER.
func (a *App) lost(path string) {
	feedback.ErrorState("No page at "+path, feedback.ErrorStateOptions{OnContinue: func() { a.Go("/") }})
}
