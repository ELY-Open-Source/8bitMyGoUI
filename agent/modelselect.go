package agent

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Model is a fighter to pick; stats run 1–5.
type Model struct {
	ID, Name string
	// Portrait fits 12 dots square; zero means a robot.
	Portrait           *pixel.Sprite
	Speed, Power, Cost int
}

const fighter = 30

// ModelSelect picks a model the way fighters are picked.
func ModelSelect[V ui.ListValue[Model]](text string, models V, chosen *ui.Signal[string]) ui.Element {
	need("ModelSelect", text, "models", models)
	need("ModelSelect", text, "chosen", chosen)
	k := pixel.K()
	read, fixed := listed[Model](models)
	// at is where id stands among list, else -1.
	at := func(list []Model, id string) int {
		return slices.IndexFunc(list, func(m Model) bool { return m.ID == id })
	}
	list := ui.NewMemoFunc(func() []Model {
		list, seen := slices.Clone(read()), map[string]bool{}
		if fixed && len(list) == 0 {
			panic(fmt.Sprintf("agent: ModelSelect chose %d of %d", -1, 0))
		}
		for i, m := range list {
			for _, s := range []int{m.Speed, m.Power, m.Cost} {
				if m.Name == "" || s < 1 || s > 5 {
					panic(fmt.Sprintf("agent: ModelSelect model %q has a stat of %d", m.Name, s))
				}
			}
			if seen[m.ID] {
				panic(fmt.Sprintf("agent: ModelSelect %q duplicate key %v (keys must be unique)", text, m.ID))
			}
			seen[m.ID] = true
			list[i].Portrait = portrait("ModelSelect", m.Portrait)
		}
		return list
	}, nil)
	pick := ui.NewMemo(func() int {
		l := list.Get()
		i := at(l, chosen.Get())
		if i < 0 && len(l) > 0 {
			panic(fmt.Sprintf("agent: ModelSelect chose %d of %d", i, len(l)))
		}
		return i
	})
	cur := ui.NewSignal(max(0, at(list.Peek(), chosen.Peek())))
	count := ui.NewMemo(func() int { return len(list.Get()) })
	ui.Watch(count.Get, func(n, was int) {
		switch {
		case was == 0 && n > 0:
			// Models that arrive late open on the choice.
			cur.Set(max(0, at(list.Peek(), chosen.Peek())))
		case n > 0 && cur.Peek() > n-1:
			cur.Set(n - 1)
		}
	})
	// under is the cursor's place among the models.
	under := func() int { return max(0, min(cur.Get(), count.Get()-1)) }
	type stat struct {
		name  string
		value int
		ink   pixel.Slot
	}
	stats := func(m Model) []stat {
		return []stat{{k.Msg("speed"), m.Speed, pixel.Info}, {k.Msg("power"), m.Power, pixel.Bad}, {k.Msg("cost"), m.Cost, pixel.Warn}}
	}
	said := func() string {
		l := list.Get()
		chosenAt := pick.Get()
		if len(l) == 0 {
			return ""
		}
		i := under()
		out := l[i].Name
		for _, s := range stats(l[i]) {
			out += fmt.Sprintf(", %s %d", s.name, s.value)
		}
		if i == chosenAt {
			out += ", " + k.Msg("chosen")
		}
		return out
	}
	row := ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Start))
	row.Children(func() {
		cells := func() pixel.Cells {
			n := count.Get()
			return pixel.Cells{Cols: max(1, min(n, 4)), N: n, W: fighter, H: fighter}
		}
		pad := pixel.Pad(text, cells, cur, func(i int) {
			m := list.Peek()[i]
			if m.ID == chosen.Peek() {
				return
			}
			chosen.Set(m.ID)
			slog.Debug("8bit: model chosen", "label", text, "model", m.Name)
			row.SetChanged()
		}).Description(said)
		pixel.Paint(k, pad, func(g pixel.Canvas) {
			st := g.State(pad)
			l, i0, chosenAt := list.Peek(), cur.Peek(), pick.Peek()
			cols := max(1, min(len(l), 4))
			for i, m := range l {
				f := m.Portrait
				x, y := i%cols*fighter, i/cols*fighter
				// The cursor lights its cell; the portrait shows on it.
				if i == i0 && st.Focus {
					g.Cursor(x, y, fighter, fighter)
				} else {
					g.Frame(x+1, y+1, 28, 28, pixel.Sunken, pixel.Well)
				}
				g.Sprite(x+15-f.W, y+15-f.H, f, 0, pixel.Ink, 2)
				// The chosen fighter wears an Accent ring and corner.
				if i == chosenAt {
					g.Rect(x+1, y+1, 28, 1, pixel.Accent)
					g.Rect(x+1, y+28, 28, 1, pixel.Accent)
					g.Rect(x+1, y+1, 1, 28, pixel.Accent)
					g.Rect(x+28, y+1, 1, 28, pixel.Accent)
					g.Rect(x+2, y+2, 6, 2, pixel.Accent)
					g.Rect(x+2, y+4, 4, 2, pixel.Accent)
					g.Rect(x+2, y+6, 2, 2, pixel.Accent)
				}
			}
			g.Finish(st)
		}, func() { list.Get(); cur.Get(); pick.Get() })
		// The panel shows the fighter under the cursor, bobbing.
		panel := ui.Box().Style(style.Width(k.D(120)), style.Height(k.D(98))).Role(ui.RoleNone)
		pixel.Paint(k, panel, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Double, pixel.Face)
			l := list.Peek()
			if len(l) == 0 {
				return
			}
			i := max(0, min(cur.Peek(), len(l)-1))
			m, face := l[i], l[i].Portrait
			g.Sprite(6+3*(12-face.W)/2, 6-g.Step(4)%2+3*(12-face.H)/2, face, 0, pixel.Ink, 3)
			g.Text(48, 6, pixel.Wrap(m.Name, g.W-52, 1)[0], pixel.Ink, 1)
			if i == pick.Peek() {
				g.Text(48, 22, pixel.Wrap(k.Msg("chosen"), g.W-52, 1)[0], pixel.Good, 1)
			}
			for i, s := range stats(m) {
				y := 46 + i*pixel.LineHeight
				g.Text(6, y, pixel.Wrap(s.name, 40, 1)[0], pixel.Faint, 1)
				for j := range 5 {
					ink := pixel.Shade
					if j < s.value {
						ink = s.ink
					}
					g.Rect(50+j*12, y+5, 10, 6, ink)
				}
			}
		}, func() { list.Get(); cur.Get(); pick.Get() })
	})
	return row
}
