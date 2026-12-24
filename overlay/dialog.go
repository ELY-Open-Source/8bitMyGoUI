package overlay

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Action is a button or choice of a dialog.
type Action struct{ ID, Label string }

type DialogOptions struct {
	// Actions sit under the content; any one closes.
	Actions []Action
	// Width is the window's in dots; zero means 220.
	Width int
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnAction runs after the dialog closed.
	OnAction func(id string)
	// OnClose runs after Escape or a press outside.
	OnClose func()
}

// Dialog is a titled window over a checkered backdrop.
func Dialog[T ui.StringValue](title T, open *ui.Signal[bool], o DialogOptions, content func()) {
	need("Dialog", "title", title)
	name := pixel.Str(title)
	who := named("Dialog", name.Peek())
	need(who, "open", open)
	need(who, "content", content)
	ids := map[string]bool{}
	for _, a := range o.Actions {
		switch {
		case a.Label == "":
			panic(fmt.Sprintf("overlay: Dialog %q action %q requires non-empty Label", name.Peek(), a.ID))
		case ids[a.ID]:
			panic(fmt.Sprintf("overlay: Dialog %q duplicate action ID %q (IDs must be unique)", name.Peek(), a.ID))
		}
		ids[a.ID] = true
	}
	k, w, disabled := pixel.K(), pixel.Or("Dialog Width", o.Width, 220), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: dialog closed", "title", name.Peek())
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	act := func(id string) {
		slog.Debug("8bit: dialog action", "title", name.Peek(), "action", id)
		open.Set(false)
		if o.OnAction != nil {
			o.OnAction(id)
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, backSlot, 8)
		panel.Label(name).Style(s.Width(k.D(w)))
		layout.Window(layout.WindowOptions{Title: name.Get}, func() {
			off := ui.NewMemo(func() bool { return disabled.Get() || k.Inert().Get() })
			ui.Column().Style(s.Gap(k.D(6)), s.Align(s.Stretch)).Disabled(off).Children(func() {
				pixel.Scope(pixel.Settings{Inert: disabled.Get}, content)
				actions(o.Actions, disabled.Get, act)
			})
		})
	})
}

// actions lines buttons up at the right.
func actions(list []Action, disabled func() bool, act func(id string)) {
	if len(list) == 0 {
		return
	}
	ui.Row().Style(s.Gap(pixel.K().D(4)), s.Justify(s.End)).Children(func() {
		for _, a := range list {
			pixel.Park(input.Button(a.Label, func() { act(a.ID) }, input.ButtonOptions{Size: input.Small}), disabled)
		}
	})
}
