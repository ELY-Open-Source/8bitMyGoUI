package input

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ComboboxOptions struct {
	Placeholder string
	// Width is in dots; zero means 120.
	Width int
	// OnChoose hears an option taken, also the one already there.
	OnChoose func(option string)
}

// comboRows is how many options show at once.
const comboRows = 8

// combo is the list under a Combobox.
type combo struct {
	open, typed *ui.Signal[bool]
	// lit is the lit option; top, the first row shown.
	lit, top *ui.Signal[int]
	shown    *ui.Memo[[]string]
}

// Combobox lists matching options; Enter or a click takes one.
func Combobox[V ui.ListValue[string]](text string, value *ui.Signal[string], options V, o ComboboxOptions) ui.Element {
	needs("Combobox", text, "value signal", value)
	needs("Combobox", text, "options", options)
	k, all := pixel.K(), stringsOf(options)
	root, editor := field(value, pixel.EditorOptions{Label: text, Placeholder: o.Placeholder}, o.Width, nil, nil, nil)
	editor.Role(ui.RoleComboBox)
	st := combo{open: ui.NewSignal(false), typed: ui.NewSignal(false), lit: ui.NewSignal(0), top: ui.NewSignal(0)}
	st.shown = ui.NewMemoFunc(func() []string {
		list, seen := all(), map[string]bool{}
		for _, opt := range list {
			if seen[opt] {
				panic(fmt.Sprintf("input: Combobox %q duplicate key %v (keys must be unique)", text, opt))
			}
			seen[opt] = true
		}
		if st.typed.Get() {
			return matching(list, value.Get())
		}
		return list
	}, slices.Equal)
	take := func(opt string) {
		changed := value.Peek() != opt
		value.Set(opt)
		st.open.Set(false)
		st.typed.Set(false)
		slog.Debug("8bit: combobox chosen", "label", text, "runes", utf8.RuneCountInString(opt))
		if changed {
			root.SetChanged()
		}
		if o.OnChoose != nil {
			o.OnChoose(opt)
		}
	}
	editor.OnChange(func() {
		st.show(true)
		root.SetChanged()
	})
	editor.OnKey(func(ev ui.KeyEvent) bool {
		list, open := st.shown.Peek(), st.open.Peek()
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyDown && open:
			st.light(st.lit.Peek() + 1)
		case ev.Key == ui.KeyDown:
			st.show(false)
		case ev.Key == ui.KeyUp && open:
			st.light(st.lit.Peek() - 1)
		case ev.Key == ui.KeyEnter && open && len(list) > 0:
			take(list[st.lit.Peek()])
		default:
			return false
		}
		return true
	})
	ui.WatchFunc(st.shown.Get, func(_, _ []string) { st.light(st.lit.Peek()) }, nil)
	st.popup(k, root, value, take)
	// The focus leaving the field closes the list.
	ui.Watch(editor.Focused, func(on, _ bool) {
		if !on {
			st.open.Set(false)
		}
	})
	return root
}

// show opens the list, narrowed by typing or whole.
func (s combo) show(typed bool) {
	s.open.Set(true)
	s.typed.Set(typed)
	s.light(0)
}

// light lights option i; the rows shown follow it.
func (s combo) light(i int) {
	n := len(s.shown.Peek())
	i = max(0, min(i, n-1))
	s.lit.Set(i)
	s.top.Set(max(0, min(s.top.Peek(), i, n-comboRows), i-comboRows+1))
}

// rows are the options in view.
func (s combo) rows() []string {
	list := s.shown.Get()
	top := min(s.top.Get(), len(list))
	return list[top:min(len(list), top+comboRows)]
}

// popup lists the options below root while there are any.
func (s combo) popup(k pixel.Kit, root ui.Element, value *ui.Signal[string], take func(opt string)) {
	shows := ui.NewSignal(false)
	some := ui.NewMemo(func() bool { return s.open.Get() && len(s.shown.Get()) > 0 })
	ui.Watch(some.Get, func(on, _ bool) { shows.Set(on) })
	// Escape or a press outside closes shows alone.
	ui.Watch(shows.Get, func(on, _ bool) {
		if !on && some.Peek() {
			s.open.Set(false)
		}
	})
	lit := ui.NewMemo(func() string {
		if list, i := s.shown.Get(), s.lit.Get(); i < len(list) {
			return list[i]
		}
		return ""
	})
	pixel.PopoverBase(root, shows, func(panel ui.Element) {
		panel.KeepFocus().Style(style.MinWidth(root.LayoutBounds().W))
		var wheel float32
		panel.OnScroll(func(ev ui.ScrollEvent) bool {
			wheel += ev.DY
			s.light(s.lit.Peek() + turn(&wheel, k.D(pixel.LineHeight)))
			return true
		})
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			g, top := k.Canvas(p, r), s.top.Peek()
			if top > 0 {
				g.Sprite(g.W-8, 2, tinyUp, 0, pixel.Faint, 1)
			}
			if top+comboRows < len(s.shown.Peek()) {
				g.Sprite(g.W-8, g.H-5, tinyDown, 0, pixel.Faint, 1)
			}
		})
		k.Follow(panel, func() {
			s.top.Get()
			s.shown.Get()
		})
		menu(panel, func() {
			pixel.For(s.rows, func(opt string) string { return opt }, func(opt string) {
				item := ui.Box().Role(ui.RoleListItem).Label(opt).OnClick(func() { take(opt) })
				// Only a pointer that moves lights the option under it.
				item.OnPointerMove(func(_, _ float32) { s.light(slices.Index(s.shown.Peek(), opt)) })
				row(item, pixel.Str(opt), func() bool { return lit.Get() == opt }, func() bool { return value.Get() == opt })
			})
		})
	})
}

// matching are options holding q, prefix matches first.
func matching(options []string, q string) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return options
	}
	var starts, holds []string
	for _, opt := range options {
		switch l := strings.ToLower(opt); {
		case strings.HasPrefix(l, q):
			starts = append(starts, opt)
		case strings.Contains(l, q):
			holds = append(holds, opt)
		}
	}
	return append(starts, holds...)
}
