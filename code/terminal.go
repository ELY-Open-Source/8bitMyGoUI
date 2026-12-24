package code

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TerminalOptions struct {
	// Prompt starts the input line; zero means "$".
	Prompt string
	// Width and Height are dots; zeros mean 240 by 120.
	Width, Height int
	// OnRun hears the command Enter sent, never "".
	OnRun func(cmd string)
}

// term is history, how far back, the draft.
type term struct {
	history []string
	back    int
	draft   string
}

// Terminal prints lines over a prompt; Enter runs, arrows recall.
func Terminal[V ui.ListValue[string]](text string, lines V, input *ui.Signal[string], o TerminalOptions) ui.Element {
	need("Terminal", text, "lines", lines)
	need("Terminal", text, "input signal", input)
	k, read := pixel.K(), list[string](lines)
	w, h := pixel.Or("Terminal Width", o.Width, 240), pixel.Or("Terminal Height", o.Height, 120)
	prompt := o.Prompt
	if prompt == "" {
		prompt = "$"
	}
	var (
		root   ui.Element
		scroll = ui.NewScrollState()
		tm     term
	)
	changed := func(ran bool) {
		slog.Debug("8bit: terminal", "label", text, "ran", ran, "runes", utf8.RuneCountInString(input.Peek()))
		root.SetChanged()
	}
	run := func(string) {
		if k.Inert().Peek() {
			return
		}
		cmd := input.Peek()
		tm.back = 0
		if cmd == "" {
			return
		}
		input.Set("")
		if n := len(tm.history); n == 0 || tm.history[n-1] != cmd {
			tm.history = append(tm.history, cmd)
		}
		changed(true)
		if o.OnRun != nil {
			o.OnRun(cmd)
		}
	}
	root = layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 2}, func() {
		ui.Column().Style(style.Size(k.D(w), style.Length(k.D(h))), style.Gap(k.D(2))).Children(func() {
			layout.ScrollArea(scroll, layout.ScrollAreaOptions{Label: text, Follow: true}, func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					pixel.Dynamic(func() {
						for _, l := range read() {
							pixel.Text(l, pixel.TextOptions{Wrap: true})
						}
					})
				})
			}).Style(style.Grow(1), style.Width(style.Fill))
			ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(4))).Children(func() {
				pixel.Text(prompt, pixel.TextOptions{Slot: pixel.Good})
				ed := pixel.Editor(input, pixel.EditorOptions{Label: k.Msg("command"), OnSubmit: run})
				ed.Style(style.Grow(1))
				ed.OnChange(func() { changed(false) })
				// Up and Down are history here, taken from the editor.
				ed.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 || ev.Key != ui.KeyUp && ev.Key != ui.KeyDown {
						return false
					}
					if !k.Inert().Peek() && recall(&tm, input, ev.Key == ui.KeyUp) {
						changed(false)
					}
					return true
				})
			})
		})
	})
	return root
}

// recall steps through history; past the newest is the draft.
func recall(tm *term, input *ui.Signal[string], up bool) bool {
	n, was := len(tm.history), input.Peek()
	switch {
	case up && tm.back < n:
		if tm.back == 0 {
			tm.draft = was
		}
		tm.back++
	case !up && tm.back > 0:
		tm.back--
	default:
		return false
	}
	to := tm.draft
	if tm.back > 0 {
		to = tm.history[n-tm.back]
	}
	input.Set(to)
	return to != was
}
