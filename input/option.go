package input

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Option is a choice; its ID outlasts its label.
type Option struct{ ID, Label string }

// words reads a component's followed text.
func words[L ui.StringValue](name string, text L) *ui.Memo[string] {
	if pixel.IsNil(text) {
		panic(fmt.Sprintf("input: %s requires non-nil text", name))
	}
	return pixel.Str(text)
}

// listed reads a component's options and checks their IDs.
func listed[V ui.ListValue[Option]](name, label string, options V) *ui.Memo[[]Option] {
	needs(name, label, "options", options)
	var read func() []Option
	switch x := any(options).(type) {
	case []Option:
		read = func() []Option { return x }
	case func() []Option:
		read = x
	case *ui.Signal[[]Option]:
		read = x.Get
	case *ui.Memo[[]Option]:
		read = x.Get
	case *ui.Async[[]Option]:
		read = x.Get
	}
	return ui.NewMemoFunc(func() []Option {
		all, seen := read(), map[string]bool{}
		for _, opt := range all {
			if seen[opt.ID] {
				panic(fmt.Sprintf("input: %s %q duplicate key %v (keys must be unique)", name, label, opt.ID))
			}
			seen[opt.ID] = true
		}
		return all
	}, slices.Equal[[]Option])
}

// each makes a row per ID; new labels keep it.
func each(all *ui.Memo[[]Option], row func(id string, label *ui.Memo[string])) {
	pixel.For(func() []string { return ids(all.Get()) }, func(id string) string { return id }, func(id string) {
		row(id, ui.NewMemo(func() string { return labelOf(all.Get(), id) }))
	})
}

func ids(all []Option) []string {
	out := make([]string, len(all))
	for i, opt := range all {
		out[i] = opt.ID
	}
	return out
}

func place(all []Option, id string) int {
	return slices.IndexFunc(all, func(opt Option) bool { return opt.ID == id })
}

// labelOf is id's label, or id itself outside the options.
func labelOf(all []Option, id string) string {
	if i := place(all, id); i >= 0 {
		return all[i].Label
	}
	return id
}

// firstOf follows whether id comes first.
func firstOf(all *ui.Memo[[]Option], id string) *ui.Memo[bool] {
	return ui.NewMemo(func() bool { return place(all.Get(), id) == 0 })
}

// widest is the widest option's width in dots.
func widest(all []Option) int {
	w := 0
	for _, opt := range all {
		w = max(w, pixel.Measure(opt.Label))
	}
	return w
}

// flip copies set with id put in or out.
func flip(set []string, id string) []string {
	if slices.Contains(set, id) {
		return slices.DeleteFunc(slices.Clone(set), func(s string) bool { return s == id })
	}
	return append(slices.Clone(set), id)
}

// holds follows whether set has id.
func holds(set *ui.Signal[[]string], id string) *ui.Memo[bool] {
	return ui.NewMemo(func() bool { return slices.Contains(set.Get(), id) })
}

// turner is a control shown on; using it runs turn.
func turner(role ui.AccessRole, label *ui.Memo[string], on *ui.Memo[bool], turn func()) ui.Element {
	return pixel.Shell(ui.ButtonBase().Role(role).Label(label).Checked(on)).OnClick(turn)
}

// line fits a text line after lead dots.
func line(k pixel.Kit, lead int, text *ui.Memo[string]) style.Attr {
	return style.Of(style.Width(func() float32 { return k.D(lead + pixel.Measure(text.Get())) }), style.Height(k.D(pixel.LineHeight)))
}
