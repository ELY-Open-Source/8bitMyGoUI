package layout

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const barW = 10

var (
	upArrow = pixel.MustSprite(`
		..#..
		.###.
		#####
	`)
	downArrow = pixel.MustSprite(`
		#####
		.###.
		..#..
	`)
)

type ScrollAreaOptions struct {
	// Label names the region for assistive technology.
	Label string
	// Follow keeps the view at the end while there.
	Follow bool
}

// ScrollArea scrolls children vertically beside a pixel scrollbar.
func ScrollArea(state *ui.ScrollState, o ScrollAreaOptions, children func()) ui.Element {
	given("ScrollArea", o.Label, "state", state)
	given("ScrollArea", o.Label, "children", children)
	k, c := pixel.K(), ui.Current()
	// Keys under the pointer heed only view's own Disabled.
	off := ui.NewSignal(false)
	var view ui.Element
	root := ui.Row().Style(s.Align(s.Stretch)).Children(func() {
		view = pixel.Shell(ui.ScrollView().Focusable().Label(o.Label)).Style(s.Grow(1))
		view.TrackScroll(state).Scrollbars(false).Disabled(func() bool { return off.Get() || k.Inert().Get() })
		if o.Follow {
			view.FollowEnd()
		}
		view.Children(children)
		scrollBar(k, state, view)
	})
	// dim is off as last painted, before the signal tells.
	dim := false
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		now := k.Canvas(p, r).State(root).Disabled
		if dim = now; now != off.Peek() {
			c.Post(func() { off.Set(now) })
		}
	})
	freeze(state, o.Follow, func() bool { return off.Get() || k.Inert().Get() }, func() bool { return dim })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if view.FocusVisible() {
			g := k.Canvas(p, r)
			w := g.W - barW
			g.Checker(0, 0, w, 1, pixel.Accent)
			g.Checker(0, g.H-1, w, 1, pixel.Accent)
			g.Checker(0, 0, 1, g.H, pixel.Accent)
			g.Checker(w-1, 0, 1, g.H, pixel.Accent)
		}
	})
	k.Follow(root, func() { view.FocusVisible() })
	first := true
	ui.Watch(state.Y, func(y, _ float32) {
		if !first {
			slog.Debug("8bit: scrollarea scrolled", "y", y)
		}
		first = false
	})
	return root
}

// goal is where state goes, or is.
func goal(state *ui.ScrollState) float32 {
	if _, y, ok := state.Target(); ok {
		return y
	}
	return state.Y()
}

// freeze holds state while off; the end waits until waking.
func freeze(state *ui.ScrollState, follow bool, off, dim func() bool) {
	type place struct {
		y, goal, maxY float32
		off           bool
	}
	last, end, opened := ui.Untrack(func() float32 { return goal(state) }), float32(0), false
	ui.Watch(func() place { return place{state.Y(), goal(state), state.MaxY(), off()} }, func(v, _ place) {
		if v.off || dim() {
			if v.goal != last && v.goal != min(last, v.maxY) {
				state.ScrollTo(0, last)
			}
			return
		}
		if follow && v.y >= end && v.y < v.maxY {
			state.ScrollTo(0, v.maxY)
		}
		// Before the first layout, last is where the view opens.
		if end = v.maxY; opened {
			last = v.y
		}
		opened = true
	})
}

// scrollBar shows where view is and moves it.
func scrollBar(k pixel.Kit, state *ui.ScrollState, view ui.Element) {
	scroll := func(y float32) { state.ScrollTo(0, max(0, min(y, state.MaxY()))) }
	bar := ui.Column().Style(s.Width(k.D(barW)), s.NoShrink(true))
	bar.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if g := k.Canvas(p, r); g.State(bar).Disabled {
			g.Checker(0, 0, g.W, g.H, pixel.Face)
		}
	})
	k.Follow(bar, nil)
	bar.Children(func() {
		arrow(k, upArrow, k.Msg("scroll_up"), func() { scroll(state.Y() - k.D(16)) })
		track(k, state, view, scroll)
		arrow(k, downArrow, k.Msg("scroll_down"), func() { scroll(state.Y() + k.D(16)) })
	})
}

// track pages where it is clicked; its thumb drags.
func track(k pixel.Kit, state *ui.ScrollState, view ui.Element, scroll func(y float32)) {
	el := ui.Box().Style(s.Grow(1))
	held := false
	var last float32
	el.OnPointer(func(ev ui.PointerEvent) {
		in, page := el.LayoutBounds(), view.LayoutBounds().H
		size, at := thumb(in.H, page, state.Y(), state.MaxY(), k.Dot())
		switch {
		case ev.Kind == ui.PointerPress:
			held = ev.Button == 0 && ev.Y >= at && ev.Y < at+size
			last = ev.Y
		case ev.Kind == ui.PointerMove && held && in.H > size:
			// Moves outrun frames: go on from the last one's goal.
			scroll(min(goal(state), state.MaxY()) + (ev.Y-last)*state.MaxY()/(in.H-size))
			last = ev.Y
		case ev.Kind == ui.PointerRelease && !held && ev.Button == 0:
			switch over := ev.X >= 0 && ev.X < in.W && ev.Y >= 0 && ev.Y < in.H; {
			case over && ev.Y < at:
				scroll(state.Y() - page)
			case over && ev.Y > at+size:
				scroll(state.Y() + page)
			}
		}
	})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		box(k.Canvas(p, r), pixel.Sunken, pixel.Well)
		size, at := thumb(r.H, view.LayoutBounds().H, state.Y(), state.MaxY(), k.Dot())
		box(k.Canvas(p, ui.Rect{X: r.X, Y: r.Y + at, W: r.W, H: size}), pixel.Raised, pixel.Face)
	})
	room := view.Size()
	k.Follow(el, func() { state.Y(); state.MaxY(); room.Get() })
}

// thumb sizes and places the thumb in track h.
func thumb(h, view, y, maxY, dot float32) (size, at float32) {
	if maxY <= 0 || view <= 0 {
		return h, 0
	}
	size = min(h, max(8*dot, h*view/(view+maxY)))
	size = float32(int(size/dot)) * dot
	return size, float32(int((h-size)*y/maxY/dot)) * dot
}

// arrow is a scrollbar button; keys scroll the view instead.
func arrow(k pixel.Kit, sp *pixel.Sprite, label string, onClick func()) {
	el := ui.Box().Role(ui.RoleButton).Label(label).OnClick(onClick).Style(sized(k.D(barW), k.D(barW)), s.NoShrink(true))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		g := k.Canvas(p, r)
		style, y := pixel.Raised, 0
		if g.State(el).Press {
			style, y = pixel.Sunken, 1
		}
		box(g, style, pixel.Face)
		g.Sprite((g.W-sp.W)/2, (g.H-sp.H)/2+y, sp, 0, pixel.Ink, 1)
	})
	k.Follow(el, nil)
}
