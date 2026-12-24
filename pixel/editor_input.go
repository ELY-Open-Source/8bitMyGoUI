package pixel

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// MyGo counts the shown text in UTF-16; editState counts runes.

func units(rs []rune, i int) int { return ui.UTF16Len(string(rs[:i])) }

func runeAt(s string, unit int) int { return utf8.RuneCountInString(s[:ui.UTF16ByteOffset(s, unit)]) }

func unitRange(rs []rune, a, b int) ui.TextInputRange {
	return ui.TextInputRange{Start: units(rs, a), End: units(rs, b)}
}

// runes are the ends of r in the shown text.
func runes(rs []rune, r ui.TextInputRange) (int, int) {
	s := string(rs)
	a, b := runeAt(s, r.Start), runeAt(s, r.End)
	return min(a, b), max(a, b)
}

func (e *editor) TextForRange(r ui.TextInputRange) (string, ui.TextInputRange) {
	rs := e.view(e.mask.Peek(), true)
	a, b := runes(rs, r)
	return string(rs[a:b]), unitRange(rs, a, b)
}

func (e *editor) Selection() ui.TextInputSelection {
	rs := e.view(e.mask.Peek(), true)
	if len(e.compose) > 0 {
		return ui.TextInputSelection{Range: unitRange(rs, e.caret+e.composeFrom, e.caret+e.composeCaret)}
	}
	a, b := e.span()
	return ui.TextInputSelection{Range: unitRange(rs, a, b), Reversed: e.caret < e.anchor}
}

func (e *editor) MarkedRange() (ui.TextInputRange, bool) {
	if len(e.compose) == 0 {
		return ui.TextInputRange{}, false
	}
	return unitRange(e.view(e.mask.Peek(), true), e.caret, e.caret+len(e.compose)), true
}

func (e *editor) ReplaceText(r *ui.TextInputRange, text string) {
	e.sync()
	if r = e.beyondMark(r); r != nil {
		e.choose(*r)
	}
	e.compose, e.composeFrom, e.composeCaret = nil, 0, 0
	e.replace(clean(text, e.o.Multiline), e.o.MaxLength)
	e.commit()
}

func (e *editor) SetMarkedText(r *ui.TextInputRange, text string, selected ui.TextInputRange) {
	e.sync()
	if r = e.beyondMark(r); r != nil {
		e.choose(*r)
	}
	if r != nil || text != "" && len(e.compose) == 0 {
		e.erase(e.span())
	}
	e.compose = []rune(text)
	e.composeFrom, e.composeCaret = runes(e.compose, selected)
	e.commit()
}

func (e *editor) UnmarkText() {
	e.sync()
	e.settle(e.o.Multiline, e.o.MaxLength)
	e.commit()
}

func (e *editor) BoundsForRange(r ui.TextInputRange) (ui.Rect, ui.TextInputRange, bool) {
	width := e.width()
	rs, lines, _, _ := e.place(width)
	a, b := runes(rs, r)
	x, li := caretAt(lines, rs, a)
	// A range over several lines has its first line's box.
	b = max(a, min(b, lines[li].end))
	w := max(1, Measure(string(rs[a:b])))
	return e.box(x, li, w), unitRange(rs, a, b), x-e.scroll < width && x-e.scroll+w > 0
}

func (e *editor) IndexForPoint(p ui.Point) (int, bool) {
	return units(e.view(e.mask.Peek(), true), e.hit(p.X, p.Y)), true
}

// PrimarySelectionText keeps a masked text from Linux's middle click.
func (e *editor) PrimarySelectionText() string {
	if e.mask.Peek() != 0 {
		return ""
	}
	return e.selected()
}

// tell gives screen readers the text, unless it is masked.
func (e *editor) tell(t *ui.AccessText) {
	if e.mask.Peek() != 0 {
		return
	}
	rs := e.view(0, true)
	t.Value = string(rs)
	t.SelStart, t.SelEnd = runes(rs, e.Selection().Range)
}

// beyondMark is r, or nil for just what is composed.
func (e *editor) beyondMark(r *ui.TextInputRange) *ui.TextInputRange {
	if m, ok := e.MarkedRange(); ok && r != nil && *r == m {
		return nil
	}
	return r
}

// choose selects r, which counts what is composed as text.
func (e *editor) choose(r ui.TextInputRange) {
	a, b := runes(e.view(e.mask.Peek(), true), r)
	e.settle(e.o.Multiline, e.o.MaxLength)
	e.anchor, e.caret = min(a, len(e.text)), min(b, len(e.text))
}

// hit is the shown rune boundary nearest a point.
func (e *editor) hit(x, y float32) int {
	rs, lines, _, _ := e.place(e.width())
	li := max(0, min(int(y/e.k.Dot())/LineHeight, len(lines)-1))
	return hitLine(lines, rs, li, int(x/e.k.Dot())+e.scroll)
}

func (e *editor) pointer(ev ui.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	e.sync()
	switch ev.Kind {
	case ui.PointerPress:
		e.settle(e.o.Multiline, e.o.MaxLength)
		i := e.hit(ev.X, ev.Y)
		switch {
		case ev.Clicks == 2:
			e.anchor, e.caret = wordAt(e.text, i)
		case ev.Clicks >= 3:
			e.anchor, e.caret = 0, len(e.text)
		default:
			e.move(i, ev.Mods&ui.Shift != 0)
			e.dragging = true
		}
	case ui.PointerMove:
		if !e.dragging {
			return
		}
		e.move(e.hit(ev.X, ev.Y), true)
	case ui.PointerRelease, ui.PointerCancel:
		e.dragging = false
		return
	}
	e.commit()
}

// Command takes the Edit menu's; run false only asks.
func (e *editor) Command(name string, run bool) bool {
	chosen := e.caret != e.anchor
	can := true
	switch name {
	case "copy", "cut":
		can = chosen && e.mask.Peek() == 0
	case "delete":
		can = chosen
	case "undo":
		can = len(e.undo) > 0
	case "redo":
		can = len(e.redo) > 0
	case "paste", "selectAll":
	default:
		return false
	}
	if !run {
		return can
	}
	e.sync()
	e.command(name)
	e.commit()
	return true
}

func (e *editor) command(name string) {
	switch name {
	case "copy", "cut":
		a, b := e.span()
		if e.mask.Peek() != 0 || a == b {
			return
		}
		e.c.WriteClipboard(e.selected())
		if name == "cut" {
			e.erase(a, b)
		}
	case "paste":
		e.replace(clean(e.c.Clipboard().Text(), e.o.Multiline), e.o.MaxLength)
	case "selectAll":
		e.anchor, e.caret = 0, len(e.text)
	case "undo":
		e.restore(&e.undo, &e.redo)
	case "redo":
		e.restore(&e.redo, &e.undo)
	case "delete":
		e.erase(e.span())
	}
}

func (e *editor) submit() {
	slog.Debug("8bit: editor submit", "label", e.o.Label)
	if e.o.OnSubmit != nil {
		e.o.OnSubmit(string(e.text))
	}
}

func (e *editor) key(ev ui.KeyEvent) bool {
	e.sync()
	if ev.Mods&^ui.Shift == ui.Cmd && e.chord(ev) || e.edit(ev) {
		e.commit()
		return true
	}
	return false
}

func (e *editor) chord(ev ui.KeyEvent) bool {
	switch ev.Key {
	case ui.KeyA:
		e.command("selectAll")
	case ui.KeyC:
		e.command("copy")
	case ui.KeyX:
		e.command("cut")
	case ui.KeyV:
		e.command("paste")
	case ui.KeyZ:
		if ev.Mods&ui.Shift != 0 {
			e.command("redo")
		} else {
			e.command("undo")
		}
	case ui.KeyY:
		e.command("redo")
	case ui.KeyEnter:
		e.submit()
	default:
		return false
	}
	return true
}

// edit moves the caret, erases, breaks lines and submits.
func (e *editor) edit(ev ui.KeyEvent) bool {
	m, shift := ev.Mods&^ui.Shift, ev.Mods&ui.Shift != 0
	word, line := m&(ui.Alt|ui.Ctrl) != 0 && m&ui.Super == 0, m == ui.Super
	rs := e.view(e.mask.Peek(), false)
	lines := editLayout(rs, e.width(), e.o.Multiline)
	x, li := caretAt(lines, rs, e.caret)
	a, b := e.span()
	switch ev.Key {
	case ui.KeyLeft:
		switch {
		case a != b && !shift && m == 0:
			e.move(a, false)
		case word:
			e.move(wordLeft(e.text, e.caret), shift)
		case line:
			e.move(lines[li].start, shift)
		default:
			e.move(e.caret-1, shift)
		}
	case ui.KeyRight:
		switch {
		case a != b && !shift && m == 0:
			e.move(b, false)
		case word:
			e.move(wordRight(e.text, e.caret), shift)
		case line:
			e.move(lineEnd(lines, li), shift)
		default:
			e.move(e.caret+1, shift)
		}
	case ui.KeyUp, ui.KeyDown:
		to, end := li+1, len(e.text)
		if ev.Key == ui.KeyUp {
			to, end = li-1, 0
		}
		if !e.o.Multiline || line || to < 0 || to >= len(lines) {
			e.move(end, shift)
		} else {
			e.move(hitLine(lines, rs, to, x), shift)
		}
	case ui.KeyHome:
		to := lines[li].start
		if m&ui.Ctrl != 0 {
			to = 0
		}
		e.move(to, shift)
	case ui.KeyEnd:
		to := lineEnd(lines, li)
		if m&ui.Ctrl != 0 {
			to = len(e.text)
		}
		e.move(to, shift)
	case ui.KeyBackspace:
		switch {
		case word:
			e.eraseOr(wordLeft(e.text, e.caret), e.caret)
		case line:
			e.eraseOr(lines[li].start, e.caret)
		default:
			e.eraseOr(e.caret-1, e.caret)
		}
	case ui.KeyDelete:
		if word {
			e.eraseOr(e.caret, wordRight(e.text, e.caret))
		} else {
			e.eraseOr(e.caret, e.caret+1)
		}
	case ui.KeyEnter:
		if e.o.Multiline && m == 0 && (shift || !e.o.EnterSends) {
			e.replace([]rune{'\n'}, e.o.MaxLength)
		} else {
			e.submit()
		}
	default:
		return false
	}
	return true
}
