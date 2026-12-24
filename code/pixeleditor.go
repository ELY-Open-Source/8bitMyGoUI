package code

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Tool is what a press on the canvas does.
type Tool int

const (
	Pen Tool = iota
	Fill
	Erase
	Pick
)

type PixelEditorOptions struct {
	// Zoom is dots per sprite dot, 2–16; zero means 8.
	Zoom int
	// OnCopy hears that the art went to the clipboard.
	OnCopy func()
}

// easel is the parsed art and the brush on it.
type easel struct {
	text      string
	art       *ui.Signal[string]
	root      ui.Element
	w, h, z   int
	cells     []int // a slot, or -1 where clear
	tool      *ui.Signal[string]
	slot, cur *ui.Signal[int]
	grid      *ui.Signal[bool]
	last      int // the last dab of a drag, or -1
	held      bool
}

var toolIDs = []string{Pen: "pen", Fill: "fill", Erase: "erase", Pick: "pick"}

// PixelEditor paints art, one frame of string art.
func PixelEditor(text string, art *ui.Signal[string], o PixelEditorOptions) ui.Element {
	need("PixelEditor", text, "art signal", art)
	k := pixel.K()
	z := pixel.Or("PixelEditor Zoom", o.Zoom, 8)
	sprite := ui.NewMemo(func() *pixel.Sprite {
		sp := pixel.MustSprite(art.Get())
		if z < 2 || z > 16 || sp.Frames() != 1 {
			panic(fmt.Sprintf("code: PixelEditor of %d frames at zoom %d", sp.Frames(), z))
		}
		return sp
	})
	e := &easel{text: text, art: art, z: z, last: -1,
		tool: ui.NewSignal(toolIDs[Pen]), slot: ui.NewSignal(int(pixel.Ink)), cur: ui.NewSignal(0), grid: ui.NewSignal(true)}
	e.load(sprite.Peek())
	ui.Watch(sprite.Get, func(sp, _ *pixel.Sprite) { e.load(sp) })
	e.root = ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Start))
	return e.root.Children(func() {
		el := pixel.Pad(text, func() pixel.Cells {
			sp := sprite.Get()
			return pixel.Cells{Cols: sp.W, N: sp.W * sp.H, W: z, H: z}
		}, e.cur, func(i int) {
			if e.apply(i, e.chosen(), e.slot.Peek()) {
				e.commit()
			}
		})
		// Pen and eraser lay dots along a drag.
		el.OnPointer(func(ev ui.PointerEvent) { e.drag(k, ev) })
		el.Description(func() string {
			sprite.Get()
			at := e.cur.Get()
			say := "clear"
			if at < len(e.cells) && e.cells[at] >= 0 {
				say = pixel.Slot(e.cells[at]).String()
			}
			return fmt.Sprintf("%d, %d: %s", at%e.w, at/e.w, say)
		})
		e.canvas(k, el, sprite)
		e.tools(k, o.OnCopy)
	})
}

// load takes new art; a resize drops the dab.
func (e *easel) load(sp *pixel.Sprite) {
	if e.w != sp.W || e.h != sp.H {
		e.w, e.h, e.last = sp.W, sp.H, -1
		if last := sp.W*sp.H - 1; e.cur.Peek() > last {
			e.cur.Set(last)
		}
		e.cells = make([]int, sp.W*sp.H)
	}
	for i := range e.cells {
		e.cells[i] = -1
		if s, ok := sp.At(0, i%e.w, i/e.w, pixel.Ink); ok {
			e.cells[i] = int(s)
		}
	}
}

// chosen is the tool the switch holds.
func (e *easel) chosen() Tool { return Tool(slices.Index(toolIDs, e.tool.Peek())) }

// apply uses the tool on cell i; true: changed.
func (e *easel) apply(i int, tool Tool, slot int) bool {
	switch tool {
	case Pen, Erase:
		v := slot
		if tool == Erase {
			v = -1
		}
		if e.cells[i] == v {
			return false
		}
		e.cells[i] = v
		return true
	case Fill:
		return flood(e.cells, e.w, e.h, i, slot)
	}
	// The picker takes a slot, then hands back the pen.
	if e.cells[i] >= 0 {
		e.slot.Set(e.cells[i])
		e.tool.Set(toolIDs[Pen])
		slog.Debug("8bit: pixel editor picked", "label", e.text, "slot", pixel.Slot(e.cells[i]))
	}
	return false
}

// drag dabs from press to release, leaving no gaps.
func (e *easel) drag(k pixel.Kit, ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		e.held = ev.Button == 0
	case ui.PointerMove:
	default:
		e.held, e.last = false, -1
		return
	}
	tool, slot := e.chosen(), e.slot.Peek()
	if !e.held || tool != Pen && tool != Erase {
		e.last = -1
		return
	}
	cx, cy := int(ev.X/k.Dot())/e.z, int(ev.Y/k.Dot())/e.z
	i := cy*e.w + cx
	if cx < 0 || cy < 0 || cx >= e.w || cy >= e.h || i == e.last {
		return
	}
	// A fast drag still lays every dot between.
	from := i
	if e.last >= 0 {
		from = e.last
	}
	changed := false
	steps(from%e.w, from/e.w, cx, cy, func(j int) { changed = e.apply(j, tool, slot) || changed }, e.w)
	e.last = i
	if changed {
		e.commit()
	}
}

// commit writes the cells back as the user's edit.
func (e *easel) commit() {
	e.art.Set(pixel.SpriteOf(e.w, e.h, func(x, y int) (pixel.Slot, bool) {
		v := e.cells[y*e.w+x]
		return pixel.Slot(max(v, 0)), v >= 0
	}).Art())
	slog.Debug("8bit: pixel editor painted", "label", e.text, "tool", e.tool.Peek(), "slot", pixel.Slot(e.slot.Peek()))
	e.root.SetChanged()
}

// canvas paints cells, checkers where clear, grid and cursor.
func (e *easel) canvas(k pixel.Kit, el ui.Element, sprite *ui.Memo[*pixel.Sprite]) {
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, z, cur := g.State(el), e.z, e.cur.Peek()
		for i, v := range e.cells {
			x, y := i%e.w*z, i/e.w*z
			if v < 0 {
				g.Rect(x, y, z, z, pixel.Lit)
				g.Rect(x, y, z/2, z/2, pixel.Face)
				g.Rect(x+z/2, y+z/2, z-z/2, z-z/2, pixel.Face)
				continue
			}
			g.Rect(x, y, z, z, pixel.Slot(v))
		}
		if e.grid.Peek() {
			for x := z; x < g.W; x += z {
				g.VLine(x, 0, g.H, pixel.Shade)
			}
			for y := z; y < g.H; y += z {
				g.HLine(0, y, g.W, pixel.Shade)
			}
		}
		if st.Focus {
			x, y := cur%e.w*z, cur/e.w*z
			g.Rect(x, y, z, 1, pixel.Accent)
			g.Rect(x, y+z-1, z, 1, pixel.Accent)
			g.Rect(x, y, 1, z, pixel.Accent)
			g.Rect(x+z-1, y, 1, z, pixel.Accent)
		}
		g.Finish(st)
	}, func() {
		sprite.Get()
		e.cur.Get()
		e.grid.Get()
	})
}

// tools are the tool switch, slot pad, GRID and COPY.
func (e *easel) tools(k pixel.Kit, onCopy func()) {
	c := ui.Current()
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		options := make([]input.Option, len(toolIDs))
		for i, id := range toolIDs {
			options[i] = input.Option{ID: id, Label: k.Msg(id)}
		}
		input.Segmented(k.Msg("tool"), options, e.tool).OnChange(func() {
			slog.Debug("8bit: pixel editor tool", "label", e.text, "tool", e.tool.Peek())
		})
		// The pad's cursor is the slot laid down.
		pad := pixel.Pad(k.Msg("color"), pixel.Fixed(pixel.Cells{Cols: 8, N: int(pixel.Slots), W: 10, H: 10}), e.slot, nil)
		pad.Description(func() string { return pixel.Slot(e.slot.Get()).String() })
		pad.OnChange(func() { slog.Debug("8bit: pixel editor slot", "label", e.text, "slot", pixel.Slot(e.slot.Peek())) })
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			at := e.slot.Peek()
			for s := range int(pixel.Slots) {
				x, y := s%8*10, s/8*10
				if s == at {
					g.Rect(x, y, 10, 10, pixel.Accent)
				}
				g.Frame(x+1, y+1, 8, 8, pixel.Flat, pixel.Slot(s))
			}
			g.Finish(g.State(pad))
		}, func() { e.slot.Get() })
		input.Toggle(k.Msg("grid"), e.grid, input.ToggleOptions{}).OnChange(func() {
			slog.Debug("8bit: pixel editor grid", "label", e.text, "on", e.grid.Peek())
		})
		input.Button(k.Msg("copy"), func() {
			c.WriteClipboard(e.art.Peek())
			slog.Debug("8bit: pixel editor copied", "label", e.text)
			if onCopy != nil {
				onCopy()
			}
		}, input.ButtonOptions{})
	})
}

// flood lays slot over the like cells around i.
func flood(cells []int, w, h, i, slot int) bool {
	from := cells[i]
	if from == slot {
		return false
	}
	stack := []int{i}
	for len(stack) > 0 {
		j := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cells[j] != from {
			continue
		}
		cells[j] = slot
		x, y := j%w, j/w
		for _, n := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
			if n[0] >= 0 && n[1] >= 0 && n[0] < w && n[1] < h {
				stack = append(stack, n[1]*w+n[0])
			}
		}
	}
	return true
}

// steps calls at for each cell on a line.
func steps(x0, y0, x1, y1 int, at func(i int), w int) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	for e := dx + dy; ; {
		at(y0*w + x0)
		if x0 == x1 && y0 == y1 {
			return
		}
		if e2 := 2 * e; e2 >= dy {
			e, x0 = e+dy, x0+sx
		} else {
			e, y0 = e+dx, y0+sy
		}
	}
}

func abs(v int) int { return max(v, -v) }

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}
