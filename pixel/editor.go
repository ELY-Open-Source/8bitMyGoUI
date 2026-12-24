package pixel

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type EditorOptions struct {
	Multiline bool
	// MaxLength is in runes; zero means no limit.
	MaxLength int
	// Mask follows: its rune hides the text and stops copying.
	Mask        func() rune
	Placeholder string
	Label       string
	// EnterSends submits a multi-line field on Enter; Shift+Enter breaks lines.
	EnterSends bool
	// OnSubmit hears Enter, or Cmd+Enter between lines.
	OnSubmit func(text string)
}

type editLine struct{ start, end int }

// editor is one Editor: its text, value and elements.
type editor struct {
	editState
	k     Kit
	c     *ui.Context
	o     EditorOptions
	value *ui.Signal[string]
	mask  *ui.Memo[rune]
	// told says that o.Mask gave a value.
	told bool
	// el takes the input and draws; room measures the lines.
	el, room ui.Element
}

// Editor edits value in the pixel font.
func Editor(value *ui.Signal[string], o EditorOptions) ui.Element {
	if value == nil {
		panic(fmt.Sprintf("pixel: Editor %q requires non-nil value signal", o.Label))
	}
	if o.MaxLength < 0 {
		panic(fmt.Sprintf("pixel: Editor %q invalid MaxLength %d (>=0; 0 means unlimited)", o.Label, o.MaxLength))
	}
	if o.EnterSends && !o.Multiline {
		panic(fmt.Sprintf("pixel: Editor %q EnterSends requires Multiline", o.Label))
	}
	k := K()
	e := &editor{k: k, c: ui.Current(), o: o, value: value}
	e.mask = ui.NewMemo(func() rune {
		if o.Mask == nil {
			return 0
		}
		return o.Mask()
	})
	e.el = Shell(ui.Box().TextInputClient(e)).Role(ui.RoleTextField).Label(o.Label).
		Placeholder(o.Placeholder).Multiline(o.Multiline).OnKey(e.key).OnPointer(e.pointer)
	if o.Mask != nil {
		e.el.AccessText(e.tell)
	}
	// MyGo lets no element both measure and take text.
	e.el.Children(func() {
		e.room = ui.Box().Style(style.Width(style.Fill)).Measure(func(maxW, _ float32) (w, h float32) {
			// Unbounded room overflows an int; no text is this wide.
			lines := editLayout(e.view(e.cover(), true), int(min(maxW, 1e6)/k.Dot()), o.Multiline)
			return 0, k.D(len(lines) * LineHeight)
		})
	})
	Paint(k, e.el, e.draw, func() { e.mask.Get() })
	ui.Watch(value.Get, func(_, _ string) { e.sync() })
	if o.Mask != nil {
		ui.Watch(e.mask.Get, func(_, _ rune) {
			e.told = true
			e.update()
		})
	}
	// A new line has its place only once laid out.
	ui.Watch(e.el.Size().Get, func(_, _ ui.Size) { e.reveal() })
	return e.el
}

// cover is the rune hiding the text; 0 shows it.
func (e *editor) cover() rune {
	// A mask still pending may turn out to hide.
	if e.o.Mask != nil && !e.told {
		return '★'
	}
	return e.mask.Peek()
}

// sync takes a value the caller set.
func (e *editor) sync() {
	if v := e.value.Peek(); v != e.kept {
		e.reset(v)
		e.update()
	}
}

// commit shows the state and tells the caller an edit.
func (e *editor) commit() {
	e.update()
	if !e.changed {
		return
	}
	e.changed, e.kept = false, string(e.text)
	if e.kept == e.value.Peek() {
		return
	}
	e.value.Set(e.kept)
	e.el.SetChanged()
	// OnChange may have put the old value back.
	e.sync()
}

func (e *editor) update() {
	e.el.Repaint()
	if e.o.Multiline {
		e.room.Relayout()
	}
	e.reveal()
}

// reveal scrolls what is around to the caret's line.
func (e *editor) reveal() {
	if e.o.Multiline && e.el.Focused() {
		_, _, x, li := e.place(e.width())
		e.el.Reveal(e.box(x, li, 1))
	}
}

// width is the laid-out width in dots.
func (e *editor) width() int { return int(e.el.LayoutBounds().W / e.k.Dot()) }

// box is w dots at x on line li.
func (e *editor) box(x, li, w int) ui.Rect {
	return ui.Rect{X: e.k.D(x - e.scroll), Y: e.k.D(li * LineHeight), W: e.k.D(w), H: e.k.D(LineHeight)}
}

// place lays the shown runes out and finds the caret.
func (e *editor) place(width int) (rs []rune, lines []editLine, x, li int) {
	rs = e.view(e.cover(), true)
	lines = editLayout(rs, width, e.o.Multiline)
	x, li = caretAt(lines, rs, e.caret+e.composeCaret)
	if !e.o.Multiline {
		e.keepVisible(x, Measure(string(rs)), width)
	}
	return rs, lines, x, li
}

func (e *editor) draw(g Canvas) {
	shown, lines, cx, cl := e.place(g.W)
	sa, sb := e.span()
	ca, cb := e.caret, e.caret+len(e.compose)
	composing := cb > ca
	ink := Ink
	if g.State(e.el).Disabled {
		ink = Faint
	}
	g.Clip(0, 0, g.W, g.H, func() {
		if len(shown) == 0 {
			g.Text(0, 0, e.o.Placeholder, Faint, 1)
		}
		for li, l := range lines {
			y, x0 := li*LineHeight, -e.scroll
			g.Text(x0, y, string(shown[l.start:l.end]), ink, 1)
			if a, b := max(sa, l.start), min(sb, l.end); a < b && !composing {
				xa := x0 + Measure(string(shown[l.start:a]))
				g.Rect(xa, y, Measure(string(shown[a:b])), LineHeight, Accent)
				g.Text(xa, y, string(shown[a:b]), AccentInk, 1)
			}
			if a, b := max(ca, l.start), min(cb, l.end); a < b {
				xa := x0 + Measure(string(shown[l.start:a]))
				for i := range Measure(string(shown[a:b])) {
					if i%2 == 0 {
						g.Dot(xa+i, y+LineHeight-1, Accent)
					}
				}
			}
		}
		if e.el.Focused() && g.Step(4)%4 < 2 {
			g.VLine(cx-e.scroll, cl*LineHeight+1, LineHeight-2, Ink)
		}
	})
}

// view is the shown runes: masked, with any composition.
func (s *editState) view(mask rune, composing bool) []rune {
	out := make([]rune, 0, len(s.text)+len(s.compose))
	for _, r := range s.text {
		if mask != 0 && r != '\n' {
			r = mask
		}
		out = append(out, r)
	}
	if composing {
		c := s.compose
		if mask != 0 {
			c = slices.Repeat([]rune{mask}, len(c))
		}
		out = slices.Insert(out, s.caret, c...)
	}
	return out
}

func (s *editState) keepVisible(cx, total, width int) {
	if width <= 0 {
		s.scroll = 0
		return
	}
	if cx-s.scroll > width-1 {
		s.scroll = cx - width + 1
	}
	s.scroll = max(0, min(s.scroll, cx, total-width+1))
}

// editLayout wraps a dot short, leaving the caret its column.
func editLayout(rs []rune, width int, multi bool) []editLine {
	if !multi {
		return []editLine{{0, len(rs)}}
	}
	width = max(0, width-1)
	var out []editLine
	start := 0
	for i := 0; i <= len(rs); i++ {
		if i == len(rs) || rs[i] == '\n' {
			for _, r := range wrapRanges(rs[start:i], width) {
				out = append(out, editLine{start + r[0], start + r[1]})
			}
			start = i + 1
		}
	}
	return out
}

// caretAt is the caret's x in dots and its line.
func caretAt(lines []editLine, rs []rune, idx int) (int, int) {
	li := 0
	for i, l := range lines {
		if l.start <= idx {
			li = i
		}
	}
	l := lines[li]
	return Measure(string(rs[l.start:min(idx, l.end)])), li
}

// hitLine is the rune boundary nearest x on line li.
func hitLine(lines []editLine, rs []rune, li, x int) int {
	l := lines[li]
	pos := 0
	for i := l.start; i < l.end; i++ {
		adv := glyphOf(rs[i]).adv
		if x < pos+adv/2 {
			return i
		}
		pos += adv
	}
	return lineEnd(lines, li)
}

// lineEnd keeps a wrapped line's caret on that line.
func lineEnd(lines []editLine, li int) int {
	l := lines[li]
	if li+1 < len(lines) && lines[li+1].start == l.end && l.end > l.start {
		return l.end - 1
	}
	return l.end
}
