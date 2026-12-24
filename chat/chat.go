// Package chat draws messages, channels, mail and calls.
package chat

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Message is a chat line; Mine sits on the right.
type Message struct {
	From, Text string
	At         time.Time
	Mine       bool
}

// need panics on a missing required value.
func need(component, label, what string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("chat: %s %q requires non-nil %s", component, label, what))
	}
}

// reader reads items, following them in a binding.
func reader[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}

// unique panics on twin keys, naming the component.
func unique[T any](component, label string, items []T, id func(T) string) []string {
	out, seen := make([]string, len(items)), map[string]bool{}
	for i, it := range items {
		k := id(it)
		if seen[k] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("chat: %s %q", component, label), k))
		}
		out[i], seen[k] = k, true
	}
	return out
}

// find is the item with id, else zero.
func find[T any](list []T, id func(T) string, want string) (it T) {
	if i := slices.IndexFunc(list, func(x T) bool { return id(x) == want }); i >= 0 {
		it = list[i]
	}
	return it
}

// same is a row key that is its own ID.
func same(id string) string { return id }

// list is a data.List of w dots.
func list[T any](text string, items func() []T, id func(T) string, selected *ui.Signal[string], w int, o data.ListOptions[T], name func(T) string, row func(T)) ui.Element {
	k := pixel.K()
	return data.List(text, items, id, selected, o, name, row).Style(style.Width(k.D(w)))
}

// para wraps s to w dots, hugging its lines.
func para(k pixel.Kit, s string, w, maxLines int, ink pixel.Slot) ui.Element {
	lines := pixel.Wrap(s, w, maxLines)
	lw := 0
	for _, l := range lines {
		lw = max(lw, pixel.Measure(l))
	}
	el := ui.Box().Role(ui.RoleText).Label(s).Style(style.Width(k.D(lw)), style.Height(k.D(len(lines)*pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, l := range lines {
			g.Text(0, i*pixel.LineHeight, l, ink, 1)
		}
	}, nil)
	return el
}

// line is s cut to w dots with an ellipsis.
func line(s string, w int) string { return pixel.Wrap(s, w, 1)[0] }

// clock prints t's time of day.
func clock(t time.Time) string { return t.Format("15:04") }

// tag draws s in micro letters, or the font.
func tag(g pixel.Canvas, x, y int, s string, ink pixel.Slot) {
	if pixel.MicroOK(s) {
		g.Micro(x, y+3, s, ink, 1)
		return
	}
	g.Text(x, y, s, ink, 1)
}

// tagW is tag's width for s.
func tagW(s string) int {
	if pixel.MicroOK(s) {
		return pixel.MicroWidth(s)
	}
	return pixel.Measure(s)
}

// rule centers label on a line across w dots.
func rule(k pixel.Kit, label func() string, w int, ink, edge pixel.Slot) ui.Element {
	fits := ui.NewMemo(func() string {
		s := label()
		if w < tagW(s)+16 {
			panic(fmt.Sprintf("chat: a %d-dot rule cannot hold %q", w, s))
		}
		return s
	})
	el := ui.Box().Role(ui.RoleText).Label(fits).Style(style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		s := fits.Peek()
		tw := tagW(s)
		x, y := (w-tw)/2, pixel.LineHeight/2
		g.HLine(0, y, x-4, edge)
		g.HLine(x+tw+4, y, w-x-tw-4, edge)
		tag(g, x, 0, s, ink)
	}, func() { fits.Get() })
	return el
}
