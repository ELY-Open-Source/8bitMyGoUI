package overlay

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type ChoicePromptOptions struct {
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction hears the choice after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// ChoicePrompt asks a question; a hand picks, or keys 1–9.
func ChoicePrompt[Q ui.StringValue, V ui.ListValue[Action]](question Q, choices V, open *ui.Signal[bool], o ChoicePromptOptions) {
	need("ChoicePrompt", "question", question)
	words := pixel.Str(question)
	who := named("ChoicePrompt", words.Peek())
	need(who, "choices", choices)
	need(who, "open", open)
	if l, fixed := any(choices).([]Action); fixed && len(l) == 0 {
		panic("overlay: ChoicePrompt has no choices")
	}
	read := listOf[Action](choices)
	list := func() []Action {
		l := read()
		ids := make([]string, len(l))
		for i, a := range l {
			ids[i] = a.ID
		}
		checkIDs(who, ids)
		return l
	}
	k, disabled := pixel.K(), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: choice", "question", words.Peek(), "chosen", -1)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	answer := func(id string) {
		slog.Debug("8bit: choice", "question", words.Peek(), "chosen", id)
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 4)
		panel.Label(words).Style(s.Width(k.D(180)))
		cur := ui.NewSignal(0)
		layout.Window(layout.WindowOptions{}, func() {
			veiled(disabled.Get, func() {
				text.Paragraph(words, text.ParagraphOptions{})
				ui.Box().Style(s.Height(k.D(6)))
				choose(words.Peek(), list, cur, true, answer)
			}, s.Align(s.Stretch))
		})
	})
}
