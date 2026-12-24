package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Save is a game's save: a title and its icon.
type Save struct {
	// ID is unique on the card.
	ID    string
	Title string
	// Icon is at most 16 dots square.
	Icon *pixel.Sprite
	// Slot inks the icon's # dots; zero means Ink.
	Slot pixel.Slot
}

type MemoryCardOptions struct {
	// OnDelete hears the ID of the save to delete.
	OnDelete func(id string)
}

const blocks, block = 15, 24

// MemoryCard lays fifteen blocks; saves fill them in order.
func MemoryCard[V ui.ListValue[Save]](text string, saves V, chosen *ui.Signal[int], o MemoryCardOptions) ui.Element {
	need("MemoryCard", text, "saves", saves)
	need("MemoryCard", text, "chosen signal", chosen)
	k, read := pixel.K(), reader[Save](saves)
	list := ui.NewMemoFunc(func() []Save {
		all, at := read(), chosen.Get()
		if len(all) > blocks || at < 0 || at >= blocks {
			panic(fmt.Sprintf("files: MemoryCard has %d saves, block %d chosen", len(all), at))
		}
		ids := map[string]bool{}
		for _, sv := range all {
			if ids[sv.ID] {
				who := fmt.Sprintf("files: MemoryCard %q", text)
				panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", who, sv.ID))
			}
			ids[sv.ID] = true
			if sv.Title == "" || sv.Icon == nil || sv.Icon.W > 16 || sv.Icon.H > 16 {
				panic(fmt.Sprintf("files: MemoryCard save %q needs an icon of 16 dots at most", sv.Title))
			}
		}
		return all
	}, nil)
	ui.Effect(func() { list.Get() })
	list.Peek()
	say := ui.NewMemo(func() string {
		if all, at := list.Get(), chosen.Get(); at < len(all) {
			return all[at].Title
		}
		return k.Msg("free")
	})
	free := ui.NewMemo(func() bool { return chosen.Get() >= len(list.Get()) })
	col := ui.Column().Style(s.Width(k.D(5*(block+2))), s.Gap(k.D(4)))
	col.Children(func() {
		pixel.Text(func() string { return fmt.Sprintf(k.Msg("blocks_used"), len(list.Get())) }, pixel.TextOptions{Slot: pixel.Faint})
		// Arrows choose at once; the cursor is the block.
		cells := func() pixel.Cells { return pixel.Cells{Cols: 5, N: blocks, W: block + 2, H: block + 2} }
		pad := pixel.Pad(text, cells, chosen, nil)
		pad.Description(func() string { return fmt.Sprintf("%d, %s", chosen.Get()+1, say.Get()) })
		pad.OnChange(func() {
			slog.Debug("8bit: memory card", "label", text, "block", chosen.Peek(), "deleted", -1)
			col.SetChanged()
		})
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			all, at := list.Peek(), chosen.Peek()
			for i := range blocks {
				x, y := i%5*(block+2)+1, i/5*(block+2)+1
				g.Frame(x, y, block, block, pixel.Sunken, pixel.Well)
				if i < len(all) {
					sv := all[i]
					g.Sprite(x+(block-sv.Icon.W)/2, y+(block-sv.Icon.H)/2, sv.Icon, 0, sv.Slot, 1)
				} else {
					g.Checker(x+2, y+2, block-4, block-4, pixel.Shade)
				}
				if i == at {
					ring(g, x-1, y-1, block+2, block+2)
				}
			}
			g.Finish(g.State(pad))
		}, func() {
			list.Get()
			chosen.Get()
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			pixel.Text(say, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(s.Grow(1))
			del := input.Button(k.Msg("delete"), func() {
				all, at := list.Peek(), chosen.Peek()
				if at >= len(all) {
					return
				}
				slog.Debug("8bit: memory card", "label", text, "block", at, "deleted", at)
				if o.OnDelete != nil {
					o.OnDelete(all[at].ID)
				}
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Danger)})
			del.Label(func() string { return k.Msg("delete") + " " + say.Get() }).Disabled(free)
			pixel.Park(del, free.Get)
		})
	})
	return col
}

// ring draws a two-dot Accent ring inside the box.
func ring(g pixel.Canvas, x, y, w, h int) {
	for d := range 2 {
		g.Rect(x+d, y+d, w-2*d, 1, pixel.Accent)
		g.Rect(x+d, y+h-1-d, w-2*d, 1, pixel.Accent)
		g.Rect(x+d, y+d, 1, h-2*d, pixel.Accent)
		g.Rect(x+w-1-d, y+d, 1, h-2*d, pixel.Accent)
	}
}
