package data

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Hit is one search result.
type Hit struct {
	ID, Title, Text string
}

type SearchResultsOptions struct {
	// Height is the list's in dots; zero means 120.
	Height int
	// OnSubmit hears Enter, or a double click on a hit.
	OnSubmit func(hit Hit)
}

// SearchResults counts hits and lists them with query matches marked.
func SearchResults[Q ui.StringValue, V ui.ListValue[Hit]](label string, query Q, hits V, selected *ui.Signal[string], o SearchResultsOptions) ui.Element {
	need("SearchResults", label, "query", query)
	need("SearchResults", label, "hits", hits)
	need("SearchResults", label, "selected signal", selected)
	k, all, q := pixel.K(), reader[Hit](hits), pixel.Str(query)
	col := ui.Column().Style(s.Gap(k.D(4)))
	col.Children(func() {
		pixel.Text(func() string { return fmt.Sprintf(k.Msg("found"), len(all())) }, pixel.TextOptions{Slot: pixel.Faint})
		submit := func(h Hit) {
			slog.Debug("8bit: search result opened", "label", label)
			if o.OnSubmit != nil {
				o.OnSubmit(h)
			}
		}
		l := List(label, hits, func(h Hit) string { return h.ID }, selected, ListOptions[Hit]{Height: o.Height, OnSubmit: submit},
			func(h Hit) string { return h.Title + ", " + h.Text }, func(h Hit) {
				ui.Column().Children(func() {
					text.Highlight(h.Title, q, text.HighlightOptions{})
					text.Highlight(h.Text, q, text.HighlightOptions{Slot: pixel.Faint})
				})
			})
		l.OnChange(func() { col.SetChanged() })
	})
	return col
}
