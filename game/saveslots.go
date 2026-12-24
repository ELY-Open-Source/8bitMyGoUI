package game

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Save is a slot; an empty Place reads NEW GAME.
type Save struct {
	ID       string
	Place    string
	Played   time.Duration
	Portrait *pixel.Sprite
}

func saveID(s Save) string { return s.ID }

type SaveSlotsOptions struct {
	// OnChoose hears Enter or a click on a slot.
	OnChoose func(id string)
}

// card is a save slot's size in dots.
const cardW, cardH = 180, 32

// SaveSlots stacks save cards: portrait, place and play time.
func SaveSlots[V ui.ListValue[Save]](text string, saves V, selected *ui.Signal[string], o SaveSlotsOptions) ui.Element {
	k := pixel.K()
	need("SaveSlots", text, "non-nil selected signal", selected)
	all := followed(reader[Save]("SaveSlots", text, saves), func(list []Save) {
		unique("SaveSlots", text, list, saveID)
		for i, s := range list {
			if s.Played < 0 || s.Place == "" && (s.Played != 0 || s.Portrait != nil) {
				panic(fmt.Sprintf("game: save %d is empty but played %v", i, s.Played))
			}
		}
	})
	bad := func(at, n int) { panic(fmt.Sprintf("game: SaveSlots slot %d of %d", at, n)) }
	if x, ok := any(saves).([]Save); ok && len(x) == 0 {
		bad(-1, 0)
	}
	at, cur := cursor(all, saveID, selected, bad)
	newGame := k.Msg("new_game")
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 1, N: len(all.Get()), W: cardW, H: cardH + 3} }, cur, func(i int) {
		id := all.Peek()[i].ID
		slog.Debug("8bit: save slots", "label", text, "slot", i, "chosen", i)
		if o.OnChoose != nil {
			o.OnChoose(id)
		}
	})
	// Added first, it sets selected before the caller's OnChange.
	el.OnChange(func() {
		selected.Set(all.Peek()[cur.Peek()].ID)
		slog.Debug("8bit: save slots", "label", text, "slot", cur.Peek(), "chosen", -1)
	})
	el.Description(func() string {
		i := at()
		if i < 0 {
			return ""
		}
		s := all.Get()[i]
		if s.Place == "" {
			return fmt.Sprintf(k.Msg("file"), i+1) + " " + newGame
		}
		return fmt.Sprintf(k.Msg("file"), i+1) + " " + s.Place + " " + clockTime(s.Played)
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		sel := cur.Peek()
		for i, s := range all.Peek() {
			y, fill := i*(cardH+3), pixel.Face
			if i == sel {
				fill = pixel.Lit
			}
			g.Frame(0, y, cardW, cardH, pixel.Raised, fill)
			g.Micro(4, y+3, fmt.Sprintf("%d", i+1), pixel.Faint, 1)
			if s.Place == "" {
				g.Text((cardW-pixel.Measure(newGame))/2, y+(cardH-pixel.LineHeight)/2, newGame, pixel.Faint, 1)
				continue
			}
			g.Frame(12, y+3, 26, 26, pixel.Sunken, pixel.Well)
			if s.Portrait != nil {
				g.Sprite(13, y+4, s.Portrait, 0, pixel.Ink, 2)
			}
			g.Text(44, y+2, pixel.Wrap(s.Place, cardW-48, 1)[0], pixel.Ink, 1)
			g.Text(44, y+cardH-pixel.LineHeight-1, clockTime(s.Played), pixel.Faint, 1)
		}
		if sel >= 0 {
			g.Rect(0, sel*(cardH+3)+cardH-2, cardW, 2, pixel.Accent)
		}
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		cur.Get()
	})
	return el
}

// clockTime prints play time as H:MM.
func clockTime(d time.Duration) string {
	return fmt.Sprintf("%d:%02d", int(d.Hours()), int(d.Minutes())%60)
}
