package media

import (
	"fmt"
	"log/slog"
	"regexp"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Row is one tracker line; no Note is a rest.
type Row struct {
	// Note is like "C-4" or "C#4".
	Note string
	// Instrument is 1–99 and Volume 0–64 under a note.
	Instrument, Volume int
}

var noteForm = regexp.MustCompile(`^[A-G][-#][0-9]$`)

// Tracker edits rows: piano letters write notes, Delete rests.
func Tracker(text string, rows *ui.Signal[[]Row], cur *ui.Signal[int]) ui.Element {
	need("Tracker", text, "rows", rows)
	need("Tracker", text, "cur", cur)
	k := pixel.K()
	check(func() {
		all, at := rows.Get(), cur.Get()
		if at < 0 || at >= len(all) {
			panic(fmt.Sprintf("media: Tracker cursor %d of %d rows", at, len(all)))
		}
		for i, r := range all {
			if r.Note != "" && (!noteForm.MatchString(r.Note) || r.Instrument < 1 || r.Instrument > 99 || r.Volume < 0 || r.Volume > 64) {
				panic(fmt.Sprintf("media: Tracker row %d is %+v", i, r))
			}
		}
	})
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 1, N: len(rows.Get()), W: 52, H: 7} }, cur, nil)
	el.OnKey(func(ev ui.KeyEvent) bool {
		semi, ok := played(ev)
		rest := ev.Mods == 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace)
		if !ok && !rest {
			return false
		}
		all, at := slices.Clone(rows.Peek()), cur.Peek()
		old := all[at]
		if ok {
			write(all, at, cell(semi))
		} else {
			all[at] = Row{}
		}
		next := at
		if ok {
			next = min(len(all)-1, at+1)
		}
		if all[at] == old && next == at {
			return true
		}
		slog.Debug("8bit: tracker", "label", text, "row", at, "note", all[at].Note)
		rows.Set(all)
		cur.Set(next)
		el.SetChanged()
		return true
	})
	el.Description(func() string {
		all, at := rows.Get(), cur.Get()
		if at < 0 || at >= len(all) {
			return ""
		}
		return line(at, all[at])
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		at := cur.Peek()
		g.Rect(0, 0, g.W, g.H, pixel.Well)
		for i, row := range rows.Peek() {
			y := i * 7
			num, ink := pixel.Faint, pixel.Ink
			switch {
			case i == at:
				g.Rect(0, y, g.W, 7, pixel.Accent)
				num, ink = pixel.AccentInk, pixel.AccentInk
			case i%4 == 0:
				g.Rect(0, y, g.W, 7, pixel.Face)
			}
			g.Micro(2, y+1, fmt.Sprintf("%02d", i), num, 1)
			if row.Note == "" {
				g.Micro(14, y+1, "--- .. ..", num, 1)
				continue
			}
			ins, vol := pixel.Info, pixel.Good
			if i == at {
				ins, vol = ink, ink
			}
			g.Micro(14, y+1, row.Note, ink, 1)
			g.Micro(30, y+1, fmt.Sprintf("%02d", row.Instrument), ins, 1)
			g.Micro(42, y+1, fmt.Sprintf("%02d", row.Volume), vol, 1)
		}
		g.Finish(g.State(el))
	}, func() {
		rows.Get()
		cur.Get()
	})
	return el
}

// cell is a semitone in tracker form, like "C-4".
func cell(semi int) string {
	n := note(semi)
	if len(n) == 2 {
		return n[:1] + "-" + n[1:]
	}
	return n
}

// write notes row i; a rest borrows the voice above.
func write(rows []Row, i int, n string) {
	if rows[i].Note == "" {
		rows[i] = Row{Instrument: 1, Volume: 64}
		for j := i - 1; j >= 0; j-- {
			if rows[j].Note != "" {
				rows[i] = rows[j]
				break
			}
		}
	}
	rows[i].Note = n
}

// line reads a row aloud: number, note, instrument, volume.
func line(i int, r Row) string {
	if r.Note == "" {
		return fmt.Sprintf("%02d ---", i)
	}
	return fmt.Sprintf("%02d %s %02d %02d", i, r.Note, r.Instrument, r.Volume)
}
