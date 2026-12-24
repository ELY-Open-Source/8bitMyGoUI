package layout_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

const (
	missing = "layout: %s requires non-nil %s"
	badSlot = "layout: %s invalid slot %d (0 to 15)"
)

func TestBadCallsPanic(t *testing.T) {
	list, n, st := []string{"a"}, ui.NewSignal(1), ui.NewScrollState()
	var noList func() []string
	var noKey func(string) string
	var noItem func(string)
	var noText func() string
	high := func(string) int { return 8 }
	title := pixel.Fixed("T")
	for _, c := range []struct {
		want string
		view func()
	}{
		{"layout: unknown divider style 9", func() { layout.Divider(layout.DividerOptions{Style: 9}) }},
		{"layout: unknown frame style", func() { layout.Panel(layout.PanelOptions{Style: 9}, none) }},
		{"layout: Layers needs a layer", func() { layout.Layers(layout.LayersOptions{}) }},
		{"layout: Resizable max 10×0 under min 24×24", func() { layout.Resizable(n, n, layout.ResizableOptions{MaxW: 10}, none) }},
		{"pixel: Split Min -1 is negative", func() { layout.Split(n, layout.SplitOptions{Min: -1}, none, none) }},
		{fmt.Sprintf(badSlot, "Divider Slot", 16), func() { layout.Divider(layout.DividerOptions{Slot: pixel.Slots}) }},
		{fmt.Sprintf(badSlot, "Panel Fill", 16), func() { layout.Panel(layout.PanelOptions{Fill: pixel.Slots}, none) }},
		{fmt.Sprintf(missing, "AspectBox", "children"), func() { layout.AspectBox(layout.AspectBoxOptions{}, nil) }},
		{fmt.Sprintf(missing, `Card "T"`, "body"), func() { layout.Card(layout.CardOptions{Title: title}, nil) }},
		{fmt.Sprintf(missing, "CRTFrame", "children"), func() { layout.CRTFrame(layout.CRTFrameOptions{}, nil) }},
		{fmt.Sprintf(missing, "Grid", "items"), func() { layout.Grid(noList, noKey, layout.GridOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Grid", "key"), func() { layout.Grid(list, noKey, layout.GridOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Grid", "cell"), func() { layout.Grid(list, self, layout.GridOptions{}, noItem) }},
		{fmt.Sprintf(missing, `Handheld "T"`, "screen"), func() { layout.Handheld(layout.HandheldOptions{Label: "T"}, nil) }},
		{fmt.Sprintf(missing, "Layers", "layer 1"), func() { layout.Layers(layout.LayersOptions{}, none, nil) }},
		{fmt.Sprintf(missing, "Masonry", "items"), func() { layout.Masonry(noList, noKey, nil, layout.MasonryOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Masonry", "key"), func() { layout.Masonry(list, noKey, nil, layout.MasonryOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Masonry", "height"), func() { layout.Masonry(list, self, nil, layout.MasonryOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Masonry", "item"), func() { layout.Masonry(list, self, high, layout.MasonryOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Panel", "children"), func() { layout.Panel(layout.PanelOptions{}, nil) }},
		{fmt.Sprintf(missing, `Resizable "T"`, "w"), func() { layout.Resizable(nil, n, layout.ResizableOptions{Label: "T"}, none) }},
		{fmt.Sprintf(missing, "Resizable", "h"), func() { layout.Resizable(n, nil, layout.ResizableOptions{}, none) }},
		{fmt.Sprintf(missing, "Resizable", "children"), func() { layout.Resizable(n, n, layout.ResizableOptions{}, nil) }},
		{fmt.Sprintf(missing, "Screen", "children"), func() { layout.Screen(layout.ScreenOptions{}, nil) }},
		{fmt.Sprintf(missing, `ScrollArea "T"`, "state"), func() { layout.ScrollArea(nil, layout.ScrollAreaOptions{Label: "T"}, none) }},
		{fmt.Sprintf(missing, "ScrollArea", "children"), func() { layout.ScrollArea(st, layout.ScrollAreaOptions{}, nil) }},
		{fmt.Sprintf(missing, "Section", "title"), func() { layout.Section(noText, layout.SectionOptions{}, none) }},
		{fmt.Sprintf(missing, `Section "T"`, "children"), func() { layout.Section("T", layout.SectionOptions{}, nil) }},
		{fmt.Sprintf(missing, `Split "T"`, "size"), func() { layout.Split(nil, layout.SplitOptions{Label: "T"}, none, none) }},
		{fmt.Sprintf(missing, "Split", "first"), func() { layout.Split(n, layout.SplitOptions{}, nil, none) }},
		{fmt.Sprintf(missing, "Split", "second"), func() { layout.Split(n, layout.SplitOptions{}, none, nil) }},
		{fmt.Sprintf(missing, "StatusBar", "segments"), func() { layout.StatusBar((func() []layout.Segment)(nil), layout.StatusBarOptions{}) }},
		{fmt.Sprintf(missing, "Tiles", "items"), func() { layout.Tiles(noList, noKey, layout.TilesOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Tiles", "key"), func() { layout.Tiles(list, noKey, layout.TilesOptions{}, noItem) }},
		{fmt.Sprintf(missing, "Tiles", "tile"), func() { layout.Tiles(list, self, layout.TilesOptions{}, noItem) }},
		{fmt.Sprintf(missing, "TitleBar", "title"), func() { layout.TitleBar(noText, layout.TitleBarOptions{}) }},
		{fmt.Sprintf(missing, "Viewport", "children"), func() { layout.Viewport(layout.ViewportOptions{}, nil) }},
		{fmt.Sprintf(missing, `Window "T"`, "children"), func() { layout.Window(layout.WindowOptions{Title: title}, nil) }},
	} {
		uitest.MustPanic(t, c.want, func() { uitest.Open(t, 100, 100, uitest.Options{}, c.view) })
	}
}
