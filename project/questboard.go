package project

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type QuestBoardOptions struct {
	// Width is each column's in dots; zero means 96.
	Width int
}

// board is the cursor, a column and a place.
type board struct{ col, row int }

// fit holds the cursor to the cards there are.
func (b board) fit(cols [3][]input.Option) board {
	b.col = max(0, min(2, b.col))
	b.row = max(0, min(len(cols[b.col])-1, b.row))
	return b
}

// Cards hold two lines of title.
const headH, cardH, colGap = pixel.LineHeight + 4, 2*pixel.LineHeight + 6, 4

var stages = [3]string{"todo", "doing", "done"}

// QuestBoard keeps cards in TODO, DOING and DONE.
func QuestBoard(text string, cols *ui.Signal[[3][]input.Option], o QuestBoardOptions) ui.Element {
	need("QuestBoard", text, "cols signal", cols)
	k := pixel.K()
	cw := pixel.Or("QuestBoard Width", o.Width, 96)
	ui.Effect(func() {
		seen := map[string]bool{}
		for _, col := range cols.Get() {
			for _, card := range col {
				if card.Label == "" {
					panic("project: QuestBoard has a card with no title")
				}
				unique("QuestBoard", text, seen, card.ID)
			}
		}
	})
	// The cursor's card is held while a press carries it.
	cur, held := ui.NewSignal(board{}), ui.NewSignal(false)
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	at := func() board { return cur.Peek().fit(cols.Peek()) }
	// move carries the cursor's card to a column and place.
	move := func(col, row int) {
		now, b := cols.Peek(), at()
		if col < 0 || col > 2 || len(now[b.col]) == 0 {
			return
		}
		limit := len(now[col])
		if col == b.col {
			limit--
		}
		if row = max(0, min(limit, row)); col == b.col && row == b.row {
			return
		}
		card := now[b.col][b.row]
		now[b.col] = slices.Delete(slices.Clone(now[b.col]), b.row, b.row+1)
		now[col] = slices.Insert(slices.Clone(now[col]), row, card)
		cur.Set(board{col, row})
		cols.Set(now)
		slog.Debug("8bit: quest board", "label", text, "column", col, "row", row)
		el.SetChanged()
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		d, ok := map[ui.Key]board{ui.KeyUp: {0, -1}, ui.KeyDown: {0, 1}, ui.KeyLeft: {-1, 0}, ui.KeyRight: {1, 0}}[ev.Key]
		if !ok || ev.Mods != 0 && ev.Mods != ui.Alt {
			return false
		}
		b := at()
		if ev.Mods == ui.Alt {
			move(b.col+d.col, b.row+d.row)
		} else {
			cur.Set(board{b.col + d.col, b.row + d.row}.fit(cols.Peek()))
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		col, dy := int(ev.X/k.Dot())/(cw+colGap), int(ev.Y/k.Dot())-headH
		row := dy / cardH
		switch {
		case ev.Kind == ui.PointerPress && ev.Button == 0:
			// A press takes the card under it, if any.
			on := col >= 0 && col < 3 && dy >= 0 && row < len(cols.Peek()[col])
			held.Set(on)
			if on {
				cur.Set(board{col, row})
			}
		case ev.Kind == ui.PointerMove && held.Peek():
			move(col, max(0, dy)/cardH)
		case ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel:
			held.Set(false)
		}
	})
	names := [3]string{k.Msg(stages[0]), k.Msg(stages[1]), k.Msg(stages[2])}
	el.Description(func() string {
		now := cols.Get()
		b := cur.Get().fit(now)
		if n := len(now[b.col]); n > 0 {
			return fmt.Sprintf("%s %d/%d, %s", names[b.col], b.row+1, n, now[b.col][b.row].Label)
		}
		return names[b.col] + ", " + k.Msg("empty")
	})
	high := func() int {
		now := cols.Get()
		return headH + max(1, len(now[0]), len(now[1]), len(now[2]))*cardH + 4
	}
	el.Style(s.Width(k.D(3*cw+2*colGap)), s.Height(func() float32 { return k.D(high()) }))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, b, carried := g.State(el), at(), held.Peek()
		for ci, col := range cols.Peek() {
			x := ci * (cw + colGap)
			g.Frame(x, 0, cw, g.H, pixel.Sunken, pixel.Well)
			g.Text(x+4, 2, names[ci]+" "+strconv.Itoa(len(col)), pixel.Faint, 1)
			g.HLine(x+2, headH-1, cw-4, pixel.Shade)
			for ri, card := range col {
				cx, cy := x+3, headH+ri*cardH+1
				on := ci == b.col && ri == b.row
				fill := pixel.Face
				// A carried card lifts off its shadow.
				if on && carried {
					g.Rect(cx+1, cy+1, cw-6, cardH-2, pixel.Shade)
					cx, cy, fill = cx-1, cy-1, pixel.Lit
				}
				g.Frame(cx, cy, cw-6, cardH-2, pixel.Raised, fill)
				ink, room := pixel.Ink, cw-14
				if ci == 2 {
					ink, room = pixel.Faint, room-14
					g.Sprite(cx+cw-20, cy+3, icon.Check, 0, pixel.Good, 1)
				}
				for i, l := range pixel.Wrap(card.Label, room, 2) {
					g.Text(cx+4, cy+2+i*pixel.LineHeight, l, ink, 1)
				}
				if on && (st.Focus || carried) {
					g.Rect(cx-1, cy-1, cw-4, 1, pixel.Accent)
					g.Rect(cx-1, cy+cardH-2, cw-4, 1, pixel.Accent)
					g.Rect(cx-1, cy-1, 1, cardH, pixel.Accent)
					g.Rect(cx+cw-6, cy-1, 1, cardH, pixel.Accent)
				}
			}
		}
		g.Finish(st)
	}, func() {
		cols.Get()
		cur.Get()
		held.Get()
	})
	return el
}
