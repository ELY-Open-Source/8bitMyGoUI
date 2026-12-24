package game

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Enemy is a target; at zero HP, a shadow.
type Enemy struct {
	ID        string
	Name      string
	Sprite    *pixel.Sprite
	HP, MaxHP int
}

func enemyID(e Enemy) string { return e.ID }

type TargetSelectorOptions struct {
	// OnChoose hears Enter or a click on a target.
	OnChoose func(id string)
}

// foeW and foeH are a target's cell: cursor, sprite, name.
const foeW, foeH = 40, 12 + 24 + 4 + pixel.LineHeight

// TargetSelector rows enemies under a bobbing ▼; arrows choose.
func TargetSelector[V ui.ListValue[Enemy]](text string, enemies V, selected *ui.Signal[string], o TargetSelectorOptions) ui.Element {
	k := pixel.K()
	need("TargetSelector", text, "non-nil selected signal", selected)
	all := followed(reader[Enemy]("TargetSelector", text, enemies), func(list []Enemy) {
		unique("TargetSelector", text, list, enemyID)
		for _, en := range list {
			if en.Sprite == nil {
				panic(fmt.Sprintf("game: enemy %q has no sprite", en.Name))
			}
			amount("enemy "+en.Name+" HP", en.HP, en.MaxHP)
		}
	})
	bad := func(at, n int) { panic(fmt.Sprintf("game: TargetSelector target %d of %d", at, n)) }
	if x, ok := any(enemies).([]Enemy); ok && len(x) == 0 {
		bad(-1, 0)
	}
	at, cur := cursor(all, enemyID, selected, bad)
	el := pixel.Pad(text, func() pixel.Cells {
		n := len(all.Get())
		// An emptied field keeps a row of one.
		return pixel.Cells{Cols: max(1, n), N: n, W: foeW, H: foeH}
	}, cur, func(i int) {
		en := all.Peek()[i]
		slog.Debug("8bit: target", "label", text, "enemy", en.Name, "chosen", i)
		if o.OnChoose != nil {
			o.OnChoose(en.ID)
		}
	})
	// Added first, it sets selected before the caller's OnChange.
	el.OnChange(func() {
		en := all.Peek()[cur.Peek()]
		selected.Set(en.ID)
		slog.Debug("8bit: target", "label", text, "enemy", en.Name, "chosen", -1)
	})
	el.Description(func() string {
		if i := at(); i >= 0 {
			en := all.Get()[i]
			return en.Name + " " + ratio(en.HP, en.MaxHP)
		}
		return ""
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, en := range all.Peek() {
			x := i * foeW
			sx := x + (foeW-2*en.Sprite.W)/2
			ink := pixel.Ink
			if en.HP == 0 {
				g.Silhouette(sx, 12, en.Sprite, 0, pixel.Shade, 2)
				ink = pixel.Faint
			} else {
				g.Sprite(sx, 12, en.Sprite, 0, pixel.Ink, 2)
			}
			name := pixel.Wrap(en.Name, foeW-2, 1)[0]
			g.Text(x+(foeW-pixel.Measure(name))/2, 12+24+4, name, ink, 1)
			// The cursor bobs a dot; reduced, it holds.
			if i == cur.Peek() {
				g.Text(x+(foeW-pixel.Measure("▼"))/2, g.Step(4)%2-4, "▼", pixel.Accent, 1)
			}
		}
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		cur.Get()
	})
	return el
}
