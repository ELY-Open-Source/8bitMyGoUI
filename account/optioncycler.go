package account

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type OptionCyclerOptions struct {
	// Width is the value's room; zero fits the longest.
	Width int
}

// OptionCycler steps ◀ VALUE ▶ through options, wrapping around.
func OptionCycler[V ui.ListValue[input.Option]](text string, options V, selected *ui.Signal[string], o OptionCyclerOptions) ui.Element {
	need("OptionCycler", text, "selected signal", selected)
	k := pixel.K()
	// The key is escaped, as the text is a format.
	twin := fmt.Sprintf("account: OptionCycler %s", strings.ReplaceAll(fmt.Sprintf("%q", text), "%", "%%")) + " duplicate key %v (keys must be unique)"
	all := listed("OptionCycler", text, "options", options, func(p input.Option) string { return p.ID }, twin)
	at := func() int {
		id := selected.Get()
		return slices.IndexFunc(all.Get(), func(p input.Option) bool { return p.ID == id })
	}
	watchChoice("OptionCycler", func() (int, int) { return at(), len(all.Get()) })
	names := ui.NewMemoFunc(func() []string {
		var out []string
		for _, p := range all.Get() {
			out = append(out, p.Label)
		}
		return out
	}, slices.Equal[[]string])
	var el ui.Element
	el = cycler(k, text, names.Get, at, func(i int) {
		selected.Set(all.Peek()[i].ID)
		slog.Debug("8bit: option cycler", "label", text, "selected", i)
		el.SetChanged()
	}, o.Width)
	return el
}

// cycler draws one of names; set hears the user's step.
func cycler(k pixel.Kit, text string, names func() []string, at func() int, set func(i int), width int) ui.Element {
	room := ui.NewMemo(func() int {
		longest := 0
		for _, s := range names() {
			longest = max(longest, pixel.Measure(s))
		}
		return pixel.Or("OptionCycler Width", width, longest)
	})
	// A negative width panics in the body.
	pixel.Or("OptionCycler Width", width, 0)
	value := func() string {
		if list, i := names(), at(); i >= 0 && i < len(list) {
			return list[i]
		}
		return ""
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleStepper).Label(text)).Description(value)
	el.Style(style.Width(func() float32 { return k.D(room.Get() + 32) }), style.Height(k.D(pixel.LineHeight+4)))
	step := func(d int) {
		n, i := len(names()), at()
		if n == 0 {
			return
		}
		if to := ((i+d)%n + n) % n; to != i {
			set(to)
		}
	}
	// Enter and Space step on; taken, clicks come from pointers.
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			step(-1)
		case ui.KeyRight, ui.KeyEnter, ui.KeySpace:
			step(1)
		default:
			return false
		}
		return true
	})
	// A click on the left half steps back, else on.
	el.OnPointer(func(ev ui.PointerEvent) {
		b := el.Bounds()
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= b.W || ev.Y >= b.H {
			return
		}
		if ev.X < b.W/2 {
			step(-1)
		} else {
			step(1)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		w, v := room.Peek(), value()
		g.Text(2, 2, "◀", pixel.Accent, 1)
		g.Text(16+(w-pixel.Measure(v))/2, 2, v, pixel.Ink, 1)
		g.Text(w+30-pixel.Measure("▶"), 2, "▶", pixel.Accent, 1)
		g.Finish(g.State(el))
	}, func() { value() })
	return el
}
