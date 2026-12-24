package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
)

func TestDPadKeysDoNotClickWhereThePointerRests(t *testing.T) {
	var pressed []input.Direction
	w := view(t, 300, 200, func() {
		input.DPad("Pad", func(arm input.Direction) { pressed = append(pressed, arm) })
	})
	r := w.Find("Pad")
	// The pointer rests on the up arm.
	w.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/6})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeySpace)
	w.Key(0, ui.KeyEnter)
	if len(pressed) != 0 {
		t.Fatalf("Space and Enter pressed %v", pressed)
	}
}
