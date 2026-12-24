package fx

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SeasonSceneOptions struct {
	// Width and Height are dots; zeros mean 160 by 96.
	Width, Height int
	// Label follows; nil leaves the picture out for screen readers.
	Label func() string
}

type moment struct {
	season pixel.Season
	hour   int
}

// SeasonScene paints a season at an hour, in its palette.
func SeasonScene(season func() pixel.Season, hour func() int, o SeasonSceneOptions) ui.Element {
	switch {
	case season == nil:
		panic(fmt.Sprintf("fx: %s requires non-nil season", who("SeasonScene", pixel.Flag(o.Label).Peek())))
	case hour == nil:
		panic(fmt.Sprintf("fx: %s requires non-nil hour", who("SeasonScene", pixel.Flag(o.Label).Peek())))
	}
	at := ui.NewMemo(func() moment {
		m := moment{season(), hour()}
		checkHour("SeasonScene", m.hour)
		if m.season > pixel.Winter {
			panic(fmt.Sprintf("fx: SeasonScene season %d", m.season))
		}
		return m
	})
	var e ui.Element
	pixel.Scope(pixel.Settings{Palette: func() *pixel.Palette {
		m := at.Get()
		return pixel.Find(m.season, m.hour < 6 || m.hour >= 18)
	}}, func() {
		k := pixel.K()
		w, h := size("SeasonScene", o.Width, o.Height, 160, 96)
		e = paint(k, box(k, o.Label, w, h), func() { at.Get() }, func(g pixel.Canvas) {
			m := at.Peek()
			scene(g, k.Palette().Peek(), m.season, m.hour, g.Step(8))
		})
	})
	return e
}

// scene layers sky, sun or moon, ridges, trees and weather.
func scene(g pixel.Canvas, pal *pixel.Palette, season pixel.Season, hour, step int) {
	night := pal.Night
	sky(g, pal, step/2)
	sunMoon(g, pal, hour, step/2)
	if !night {
		clouds(g, step)
	}
	mountains(g, pal, step, 2)
	top := g.H - g.H/6
	g.Rect(0, top, g.W, g.H-top, [4]pixel.Slot{pixel.Good, pixel.Good, pixel.Warn, light(pal)}[season])
	if night {
		g.Veil(0, top, g.W, g.H-top, dark(pal), 8)
	}
	tree := trees[season]
	for x := 4 + rnd(int(season), 190)%12; x < g.W-tree.W; x += 30 + rnd(x, 191)%30 {
		y := top - tree.H + 3
		if !night {
			g.Sprite(x, y, tree, 0, pixel.Ink, 1)
			continue
		}
		// By night trees stand dark; only snow catches the light.
		g.Silhouette(x, y, tree, 0, dark(pal), 1)
		for ty := range tree.H {
			for tx := range tree.W {
				if s, ok := tree.At(0, tx, ty, pixel.Ink); ok && s == pixel.Lit {
					g.Dot(x+tx, y+ty, light(pal))
				}
			}
		}
	}
	switch season {
	case pixel.Spring:
		petals(g, step)
	case pixel.Summer:
		if night {
			fireflies(g, step)
		}
	case pixel.Autumn:
		leaves(g, step)
	case pixel.Winter:
		snow(g, pal, step)
	}
}
