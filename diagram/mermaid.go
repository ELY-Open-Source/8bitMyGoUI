package diagram

import (
	"errors"
	"fmt"
	"log/slog"

	pele "github.com/Broderick-Westrope/pele-go"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MermaidOptions struct {
	// Label names the diagram; empty takes the source's title.
	Label string
}

// inputs are what a scene is rendered from.
type inputs struct {
	source string
	colors [pixel.Slots]s.Color
}

// drawn is a scene, or its error, and their inputs.
type drawn struct {
	inputs
	sc  *scene
	err error
	// fit holds the scene's cells by shrink factor.
	fit map[int][]cell
}

// Mermaid draws Mermaid source on dots, shrunk to fit.
func Mermaid[S ui.StringValue](source S, o MermaidOptions) ui.Element {
	if pixel.IsNil(source) {
		panic("diagram: Mermaid requires non-nil source")
	}
	k, src := pixel.K(), pixel.Str(source)
	in := ui.NewMemo(func() inputs { return inputs{src.Get(), k.Palette().Get().Colors} })
	d := ui.NewMemoFunc(func() *drawn {
		d := &drawn{inputs: in.Get(), fit: map[int][]cell{}}
		d.sc, d.err = render(d.source, tokens(&pixel.Palette{Colors: d.colors}), &d.colors)
		return d
	}, nil)
	ui.Watch(d.Get, func(d, _ *drawn) { d.report() })
	root := ui.Column().Style(s.Width(s.Fill))
	return root.Children(func() {
		pixel.Show(func() bool { return d.Get().err == nil },
			func() { picture(k, d, o.Label) },
			func() { failed(k, d) })
	})
}

// failed tells why the source drew nothing.
func failed(k pixel.Kit, d *ui.Memo[*drawn]) {
	feedback.Alert(k.Msg("diagram_failed"), func() string {
		err := d.Get().err
		if err == nil {
			return ""
		}
		var pe *pele.Error
		if errors.As(err, &pe) && pe.Line > 0 {
			return fmt.Sprintf("%d:%d %s", pe.Line, pe.Column, err.Error())
		}
		return err.Error()
	}, feedback.AlertOptions{Kind: feedback.Danger})
}

// picture is the scene's image, no wider than its dots.
func picture(k pixel.Kit, d *ui.Memo[*drawn], label string) {
	name := func() string {
		if label != "" {
			return label
		}
		if sc := d.Get().sc; sc != nil && sc.title != "" {
			return sc.title
		}
		return k.Msg("diagram")
	}
	// A failed scene is nil while its branch goes.
	wide := func() float32 {
		if sc := d.Get().sc; sc != nil {
			return k.D(sc.w)
		}
		return 0
	}
	ratio := func() float32 {
		if sc := d.Get().sc; sc != nil {
			return float32(sc.w) / float32(sc.h)
		}
		return 0
	}
	el := ui.Box().Role(ui.RoleImage).Label(name).
		Style(s.Width(s.Fill), s.MaxWidth(wide), s.AspectRatio(ratio))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now, r := d.Peek(), el.LayoutBounds()
		// A hair of float error must not cost a dot.
		w, h := int(r.W/k.Dot()+0.01), int(r.H/k.Dot()+0.01)
		if now.sc == nil || w < 1 || h < 1 {
			return
		}
		for _, cl := range now.cells(max(ceil(now.sc.w, w), ceil(now.sc.h, h))) {
			g.Rect(cl.x, cl.y, cl.w, cl.h, cl.slot)
		}
	}, func() { d.Get() })
}

func ceil(a, b int) int { return (a + b - 1) / b }

// cells are the scene's rectangles, shrunk n times.
func (d *drawn) cells(n int) []cell {
	if cells, ok := d.fit[n]; ok {
		return cells
	}
	// Ink far from the background outlasts ink near it.
	var rank [pixel.Slots + 1]int
	back := d.colors[pixel.Back]
	for s, c := range d.colors {
		dr, dg, db := int(c.R)-int(back.R), int(c.G)-int(back.G), int(c.B)-int(back.B)
		rank[s+1] = 1 + dr*dr + dg*dg + db*db
	}
	d.fit[n] = d.sc.shrink(n, &rank).cells()
	slog.Debug("8bit: mermaid fit", "factor", n, "cells", len(d.fit[n]))
	return d.fit[n]
}

// report logs one render, never the source.
func (d *drawn) report() {
	var pe *pele.Error
	switch {
	case d.err == nil:
		slog.Debug("8bit: mermaid drew", "bytes", len(d.source), "width", d.sc.w, "height", d.sc.h)
	case errors.As(d.err, &pe):
		slog.Debug("8bit: mermaid failed", "bytes", len(d.source), "code", pe.Code, "line", pe.Line, "column", pe.Column)
	default:
		slog.Debug("8bit: mermaid failed", "bytes", len(d.source), "code", "walk")
	}
}
