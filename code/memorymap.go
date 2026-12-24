package code

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Bank is memory and its use; ID stays put.
type Bank struct {
	ID, Name   string
	Used, Size int
}

type MemoryMapOptions struct {
	// Columns of blocks; zero means 4.
	Columns int
}

// MemoryMap draws each bank as a block filled by use.
func MemoryMap[V ui.ListValue[Bank]](text string, banks V, o MemoryMapOptions) ui.Element {
	need("MemoryMap", text, "banks", banks)
	k, read := pixel.K(), list[Bank](banks)
	cols := pixel.Or("MemoryMap Columns", o.Columns, 4)
	checked := ui.NewMemoFunc(func() []Bank {
		all := read()
		for _, b := range all {
			name := strings.ToUpper(b.Name)
			if b.Size <= 0 || b.Used < 0 || b.Used > b.Size || !pixel.MicroOK(name) || pixel.MicroWidth(name) > 36 {
				panic(fmt.Sprintf("code: MemoryMap bank %+v", b))
			}
		}
		return all
	}, nil)
	checked.Peek()
	grid := ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.Width(k.D(cols*44)), style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	return grid.Children(func() {
		pixel.For(checked, func(b Bank) string { return b.ID }, func(b Bank) { block(k, b) })
	})
}

// block is one bank, its name and share below.
func block(k pixel.Kit, b Bank) {
	pct := b.Used * 100 / b.Size
	label := fmt.Sprintf("%s, %d of %d KB, %d%%", b.Name, b.Used/1024, b.Size/1024, pct)
	el := ui.Box().Style(style.Size(k.D(40), style.Length(k.D(45)))).Role(ui.RoleImage).Label(label)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Frame(0, 0, 40, 32, pixel.Raised, pixel.Face)
		g.Frame(3, 3, 34, 26, pixel.Sunken, pixel.Well)
		fill := pixel.Good
		switch {
		case pct >= 80:
			fill = pixel.Bad
		case pct >= 50:
			fill = pixel.Warn
		}
		// The fill rises from the floor, dithered on top.
		if n := b.Used * 22 / b.Size; n > 0 {
			g.Rect(5, 27-n, 30, n, fill)
			g.Dither(5, 27-n, 30, 1, fill, pixel.Well, 8)
		}
		g.Micro(20-pixel.MicroWidth(strings.ToUpper(b.Name))/2, 34, strings.ToUpper(b.Name), pixel.Ink, 1)
		s := fmt.Sprintf("%d%%", pct)
		g.Micro(20-pixel.MicroWidth(s)/2, 40, s, pixel.Faint, 1)
	}, nil)
}
