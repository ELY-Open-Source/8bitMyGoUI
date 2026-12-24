package navigation

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// option is a choice; its ID outlasts its label.
type option = input.Option

// choice is a drawn radio whose edits are root's.
func choice(name, label, id string, selected *ui.Signal[string], root *ui.Element, text func() string) ui.Element {
	el := pixel.Shell(ui.RadioBase(selected, id).Label(ui.NewMemo(text)))
	el.OnChange(func() {
		slog.Debug("8bit: "+name, "label", label, "selected", selected.Peek())
		root.SetChanged()
	})
	return el
}
