package gallery

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const logo = "8BIT·MYGO·UI"

// topBar returns the search field, for / to focus.
func (a *App) topBar() (search ui.Element) {
	k := pixel.K()
	bar := ui.Row().Style(s.Height(k.D(24)), s.Padding(0, k.D(6)), s.Gap(k.D(8)), s.NoShrink(true))
	pixel.Paint(k, bar, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.HLine(0, g.H-2, g.W, pixel.Shade)
		g.HLine(0, g.H-1, g.W, pixel.Edge)
	}, nil)
	bar.Children(func() {
		press(18, "home", func() { a.Go("/") }, func(g pixel.Canvas, st pixel.State) {
			ink := pixel.Accent
			if st.Hover {
				ink = pixel.AccentLit
			}
			shadow(g, 0, 1, logo, ink, 1)
		}, nil).Style(s.Width(k.D(pixel.Measure(logo) + 2)))
		_, search = input.SearchField("Search components", a.query, input.SearchFieldOptions{Placeholder: "/ search 搜索", Width: 150,
			OnSubmit: func(string) {
				if m := matches(a.query.Peek()); len(m) > 0 {
					a.Go(m[0].Path())
				}
			}})
		ui.Spacer()
		a.paletteControl()
		other, mark := pixel.Zh, "中"
		if k.Locale() == pixel.Zh {
			other, mark = pixel.En, "EN"
		}
		lang := input.Button(mark, func() {
			a.relang = true
			a.locale.Set(other)
		}, input.ButtonOptions{Size: input.Small, Label: "language"})
		if a.relang {
			a.relang = false
			lang.AutoFocus()
		}
	})
	return search
}

func (a *App) paletteControl() {
	k := pixel.K()
	arrows := input.IconButtonOptions{Variant: pixel.Fixed(input.Ghost), Size: input.Small}
	input.IconButton(pixel.Fixed(icon.ChevronLeft), "previous palette", func() { a.setPalette(a.palette.Peek() - 1) }, arrows)
	name := func(p *pixel.Palette) string { return strings.ToUpper(p.Name) + " " + p.Zh }
	label := ui.NewMemo(func() string { return "palette " + pixel.Palettes[a.palette.Get()].Name })
	wide := ui.NewMemo(func() float32 {
		return k.D(4*pixel.Slots + 6 + pixel.Measure(name(pixel.Palettes[a.palette.Get()])))
	})
	press(16, label, func() {}, func(g pixel.Canvas, st pixel.State) {
		g.Rect(0, 2, 4*pixel.Slots+2, 12, pixel.Edge)
		for i := range pixel.Slots {
			g.Rect(1+i*4, 3, 4, 10, pixel.Slot(i))
		}
		g.Text(4*pixel.Slots+6, 0, name(pixel.Palettes[a.palette.Peek()]), pixel.Ink, 1)
	}, func() { a.palette.Get() }).Style(s.Width(wide))
	input.IconButton(pixel.Fixed(icon.ChevronRight), "next palette", func() { a.setPalette(a.palette.Peek() + 1) }, arrows)
}

func (a *App) sidebar() {
	k := pixel.K()
	side := ui.ScrollView().Style(s.Width(k.D(120)), s.NoShrink(true))
	pixel.Paint(k, side, func(g pixel.Canvas) {
		g.Rect(0, 0, g.W, g.H, pixel.Face)
		g.VLine(g.W-2, 0, g.H, pixel.Shade)
		g.VLine(g.W-1, 0, g.H, pixel.Edge)
	}, nil)
	side.Children(func() {
		ui.Column().Style(s.Padding(k.D(4)), s.Gap(k.D(1))).FocusGroup(ui.Vertical).Children(func() {
			for _, cat := range Categories {
				n := count(cat.Key)
				path := "/cat/" + cat.Key
				on := ui.NewMemo(func() bool { return a.router.Path() == path })
				press(16, cat.Name, func() { a.Go(path) }, func(g pixel.Canvas, st pixel.State) {
					ink := pixel.Ink
					if on.Peek() {
						g.Rect(0, 0, g.W, g.H, pixel.Accent)
						ink = pixel.AccentInk
					} else if st.Hover {
						g.Rect(0, 0, g.W, g.H, pixel.Lit)
					}
					if n == 0 {
						ink = pixel.Faint
					}
					g.Sprite(2, 2, cat.Icon, 0, ink, 1)
					g.Text(17, 0, cat.Name, ink, 1)
					num := fmt.Sprint(n)
					g.Micro(g.W-pixel.MicroWidth(num)-3, 6, num, ink, 1)
				}, func() { on.Get() })
			}
		})
	})
}

func (a *App) statusBar() {
	layout.StatusBar([]layout.Segment{
		{ID: "keys", Text: "/ search · P palette · [ ] prev next"},
		{ID: "entries", Text: fmt.Sprintf("%d entries", len(Entries()))},
	}, layout.StatusBarOptions{})
}

// press is a custom-drawn chrome tile, h dots high.
func press[L ui.StringValue](h int, name L, onClick func(), draw func(g pixel.Canvas, st pixel.State), reads func()) ui.Element {
	k := pixel.K()
	tile := pixel.Shell(ui.ButtonBase().Label(name)).OnClick(onClick).Style(s.Height(k.D(h)), s.NoShrink(true))
	pixel.Paint(k, tile, func(g pixel.Canvas) {
		st := g.State(tile)
		draw(g, st)
		if st.Focus {
			g.FocusMark(0, 0, g.W, g.H)
		}
	}, reads)
	return tile
}

// shadow draws s with a shadow one scaled dot down-right.
func shadow(g pixel.Canvas, x, y int, s string, ink pixel.Slot, scale int) {
	g.Text(x+scale, y+scale, s, pixel.Shade, scale)
	g.Text(x, y, s, ink, scale)
}

func count(cat string) int {
	n := 0
	for _, e := range Entries() {
		if e.Category == cat {
			n++
		}
	}
	return n
}
