package media

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PlaylistOptions struct {
	// Width and Height are dots; zeros mean 200 by 120.
	Width, Height int
	// OnSubmit hears Enter or a double click on a row.
	OnSubmit func(t Track)
}

// Playlist lists tracks; ♪ marks the one playing.
func Playlist[V ui.ListValue[Track]](text string, tracks V, playing func() string, selected *ui.Signal[string], o PlaylistOptions) ui.Element {
	need("Playlist", text, "tracks", tracks)
	need("Playlist", text, "playing", playing)
	need("Playlist", text, "selected", selected)
	k, list, on := pixel.K(), reader[Track](tracks), ui.NewMemo(playing)
	check(func() {
		all, now, sel := list(), on.Get(), selected.Get()
		has := func(id string) bool {
			return id == "" || slices.ContainsFunc(all, func(t Track) bool { return t.ID == id })
		}
		// A list that empties is data, not a fault.
		if len(all) > 0 && (!has(now) || !has(sel)) {
			panic(fmt.Sprintf("media: Playlist %q playing %q or chosen %q not found in tracks", text, now, sel))
		}
		for _, t := range all {
			if t.Length < 0 {
				panic(fmt.Sprintf("media: Playlist track %q lasts %v", t.Title, t.Length))
			}
		}
	})
	name := func(t Track) string {
		s := t.Title + ", " + t.Artist
		if t.ID == on.Get() {
			s += ", " + k.Msg("playing")
		}
		return s
	}
	log := func(submitted bool) {
		slog.Debug("8bit: playlist", "label", text, "selected", selected.Peek(), "submitted", submitted)
	}
	box := ui.Box().Style(style.Width(k.D(pixel.Or("Playlist Width", o.Width, 200))))
	return box.Children(func() {
		submit := func(t Track) {
			log(true)
			if o.OnSubmit != nil {
				o.OnSubmit(t)
			}
		}
		rows := data.List(text, tracks, func(t Track) string { return t.ID }, selected, data.ListOptions[Track]{Height: o.Height, OnSubmit: submit}, name, func(t Track) {
			line := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(pixel.LineHeight)))
			pixel.Paint(k, line, func(g pixel.Canvas) {
				ink, length, x := pixel.Ink, mmss(t.Length), pixel.Measure("♪")+2
				if t.ID == on.Peek() {
					g.Text(0, 0, "♪", pixel.Accent, 1)
					ink = pixel.Accent
				}
				lw := pixel.MicroWidth(length)
				g.Text(x, 0, pixel.Wrap(t.Title+" · "+t.Artist, g.W-x-6-lw, 1)[0], ink, 1)
				g.Micro(g.W-lw-2, 5, length, pixel.Faint, 1)
			}, func() { on.Get() })
		})
		rows.OnChange(func() {
			log(false)
			box.SetChanged()
		})
	})
}
