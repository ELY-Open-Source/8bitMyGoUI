package game

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Skill is a node of a skill tree.
type Skill struct {
	ID     string
	Name   string
	Sprite *pixel.Sprite
	// At places it on the tree's grid.
	At Spot
	// Needs lists the skills that open it.
	Needs   []int
	Learned bool
}

func skillID(s Skill) string { return s.ID }

type SkillTreeOptions struct {
	// OnLearn hears each skill learned.
	OnLearn func(id string)
}

// node is a node's side; cellPitch adds the gap.
const node, cellPitch = 20, 28

// grown fails on a tree that cannot be drawn.
func grown(skills []Skill) {
	for i, s := range skills {
		if s.Sprite == nil || s.At.X < 0 || s.At.Y < 0 {
			panic(fmt.Sprintf("game: skill %q needs a sprite and a place on the grid, not %v", s.Name, s.At))
		}
		for _, n := range s.Needs {
			if n < 0 || n >= len(skills) || n == i {
				panic(fmt.Sprintf("game: skill %q needs %d", s.Name, n))
			}
		}
		for j := range i {
			if skills[j].At == s.At {
				panic(fmt.Sprintf("game: skills %q and %q share %v", skills[j].Name, s.Name, s.At))
			}
		}
	}
	if loop := cycle(skills); loop >= 0 {
		panic(fmt.Sprintf("game: skill %q needs itself through others", skills[loop].Name))
	}
}

// open is whether skill i can be learned.
func open(skills []Skill, i int) bool {
	for _, n := range skills[i].Needs {
		if !skills[n].Learned {
			return false
		}
	}
	return !skills[i].Learned
}

// spread is the grid's size in cells.
func spread(skills []Skill) (cols, rows int) {
	for _, s := range skills {
		cols, rows = max(cols, s.At.X+1), max(rows, s.At.Y+1)
	}
	return cols, rows
}

// SkillTree links skills; points learn the cursor's skill.
func SkillTree(text string, skills *ui.Signal[[]Skill], cursor *ui.Signal[string], points *ui.Signal[int], o SkillTreeOptions) ui.Element {
	k := pixel.K()
	need("SkillTree", text, "non-nil skills signal", skills)
	need("SkillTree", text, "non-nil cursor signal", cursor)
	need("SkillTree", text, "non-nil points signal", points)
	all := followed(skills.Get, func(list []Skill) {
		unique("SkillTree", text, list, skillID)
		grown(list)
	})
	at := ui.NewMemo(func() int {
		list, p := all.Get(), points.Get()
		i := place(list, cursor.Get(), skillID)
		if i < 0 && len(list) > 0 || p < 0 {
			panic(fmt.Sprintf("game: SkillTree cursor %d of %d, %d points", i, len(list), p))
		}
		return i
	})
	if len(skills.Peek()) == 0 {
		panic(fmt.Sprintf("game: SkillTree cursor -1 of 0, %d points", points.Peek()))
	}
	at.Peek()
	state := func(list []Skill, i int) string {
		switch {
		case list[i].Learned:
			return k.Msg("learned")
		case open(list, i):
			return k.Msg("can_learn")
		}
		return k.Msg("locked")
	}
	caption := func() string {
		if i := at.Get(); i >= 0 {
			return all.Get()[i].Name + " · " + state(all.Get(), i)
		}
		return ""
	}
	left := func() string { return fmt.Sprintf(k.Msg("points"), points.Get()) }
	top := pixel.LineHeight + 4
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
	move := func(i int) {
		if list := all.Peek(); i >= 0 && i < len(list) && list[i].ID != cursor.Peek() {
			cursor.Set(list[i].ID)
			slog.Debug("8bit: skill cursor", "label", text, "skill", list[i].Name)
			el.SetChanged()
		}
	}
	learn := func() {
		i, list := at.Peek(), all.Peek()
		if i < 0 || !open(list, i) || points.Peek() <= 0 {
			return
		}
		next := slices.Clone(skills.Peek())
		next[i].Learned = true
		skills.Set(next)
		points.Set(points.Peek() - 1)
		slog.Debug("8bit: skill learned", "label", text, "skill", next[i].Name, "points", points.Peek())
		el.SetChanged()
		if o.OnLearn != nil {
			o.OnLearn(next[i].ID)
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
			learn()
			return true
		}
		list := all.Peek()
		spots := make([]Spot, len(list))
		for i, s := range list {
			spots[i] = s.At
		}
		i := at.Peek()
		if i < 0 {
			return false
		}
		to, ok := arrowTo(spots, i, ev.Key)
		if ok {
			move(to)
		}
		return ok
	})
	// A click moves the cursor; clicking it again learns.
	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 {
			return
		}
		dx, dy := int(ev.X/k.Dot()), int(ev.Y/k.Dot())-top
		for i, s := range all.Peek() {
			x, y := s.At.X*cellPitch, s.At.Y*cellPitch
			if dx >= x && dx < x+node && dy >= y && dy < y+node {
				if i == at.Peek() {
					learn()
				} else {
					move(i)
				}
				return
			}
		}
	})
	el.Description(func() string { return caption() + " · " + left() })
	sized(k, el, func() int {
		cols, _ := spread(all.Get())
		return max(cols*cellPitch-(cellPitch-node), pixel.Measure(left())+8+pixel.Measure(caption()))
	}, func() int {
		_, rows := spread(all.Get())
		return top + rows*cellPitch - (cellPitch - node) + 4
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		shown, cur := all.Peek(), at.Peek()
		var head, note string
		ui.Untrack(func() bool {
			head, note = left(), caption()
			return true
		})
		g.Text(0, 0, head, pixel.Accent, 1)
		g.Text(g.W-pixel.Measure(note), 0, note, pixel.Faint, 1)
		mid := func(s Spot) (int, int) { return s.X*cellPitch + node/2, top + s.Y*cellPitch + node/2 }
		for _, s := range shown {
			for _, n := range s.Needs {
				x0, y0 := mid(shown[n].At)
				x1, y1 := mid(s.At)
				ink := pixel.Shade
				if shown[n].Learned {
					ink = pixel.Accent
				}
				g.Line(x0, y0, x1, y1, ink)
			}
		}
		for i, s := range shown {
			x, y := s.At.X*cellPitch, top+s.At.Y*cellPitch
			sx, sy := x+(node-s.Sprite.W)/2, y+(node-s.Sprite.H)/2
			switch {
			case s.Learned:
				g.Frame(x, y, node, node, pixel.Raised, pixel.Lit)
				g.Sprite(sx, sy, s.Sprite, 0, pixel.Ink, 1)
			case open(shown, i):
				g.Frame(x, y, node, node, pixel.Flat, pixel.Face)
				g.Sprite(sx, sy, s.Sprite, 0, pixel.Ink, 1)
			default:
				g.Frame(x, y, node, node, pixel.Sunken, pixel.Well)
				g.Silhouette(sx, sy, s.Sprite, 0, pixel.Shade, 1)
			}
			if i == cur {
				g.HLine(x-2, y-2, node+4, pixel.Accent)
				g.HLine(x-2, y+node+1, node+4, pixel.Accent)
				g.VLine(x-2, y-2, node+4, pixel.Accent)
				g.VLine(x+node+1, y-2, node+4, pixel.Accent)
			}
		}
		g.Finish(g.State(el))
	}, func() {
		all.Get()
		at.Get()
		points.Get()
	})
	return el
}

// cycle finds a skill needing itself, or -1.
func cycle(skills []Skill) int {
	state := make([]int, len(skills))
	var visit func(i int) bool
	// visit is false on a loop; state 1 is mid-walk.
	visit = func(i int) bool {
		if state[i] != 0 {
			return state[i] == 2
		}
		state[i] = 1
		for _, n := range skills[i].Needs {
			if !visit(n) {
				return false
			}
		}
		state[i] = 2
		return true
	}
	for i := range skills {
		if !visit(i) {
			return i
		}
	}
	return -1
}
