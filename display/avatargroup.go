package display

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AvatarGroupOptions struct {
	// Max faces shown before +N; zero means 4.
	Max   int
	Scale int
}

// AvatarGroup overlaps faces and counts the rest in a chip.
func AvatarGroup[N ui.ListValue[string]](names N, o AvatarGroupOptions) ui.Element {
	if pixel.IsNil(names) {
		panic(missing("AvatarGroup", "names"))
	}
	k, sc, most, all := pixel.K(), scale(o.Scale), pixel.Or("AvatarGroup Max", o.Max, 4), list(names)
	step := 12 * sc
	// split is the faces shown and the chip's text.
	split := func(names []string) (shown []string, more string) {
		shown = names[:min(len(names), most)]
		if rest := len(names) - len(shown); rest > 0 {
			more = "+" + itoa(rest)
		}
		return shown, more
	}
	label := func() string { return strings.Join(all.Get(), ", ") }
	width := func() float32 {
		shown, more := split(all.Get())
		w := max(0, len(shown)-1)*step + 16*sc
		if more != "" {
			w += pixel.MicroWidth(more) + 8
		}
		return k.D(w)
	}
	return art(k, label, width, k.D(16*sc), func(g pixel.Canvas) {
		shown, more := split(all.Peek())
		for i, name := range shown {
			x := i * step
			Face(g, x, 0, name, sc)
			if i > 0 {
				g.VLine(x, 0, 16*sc, pixel.Back)
			}
		}
		if more != "" {
			x := len(shown)*step + 4*sc
			cw := pixel.MicroWidth(more) + 4
			g.Frame(x, (16*sc-9)/2, cw, 9, pixel.Notched, pixel.Face)
			g.Micro(x+2, (16*sc-9)/2+2, more, pixel.Ink, 1)
		}
	}, func() { all.Get() })
}

// list reads any list of names, as pixel.Str reads strings.
func list[N ui.ListValue[string]](names N) *ui.Memo[[]string] {
	read := func() []string { return nil }
	switch x := any(names).(type) {
	case []string:
		read = func() []string { return x }
	case func() []string:
		read = x
	case *ui.Signal[[]string]:
		read = x.Get
	case *ui.Memo[[]string]:
		return x
	case *ui.Async[[]string]:
		read = x.Get
	}
	return ui.NewMemoFunc(read, nil)
}
