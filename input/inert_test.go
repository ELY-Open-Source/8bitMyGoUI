package input_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
)

func TestTextAreaHoldsStillWhenInert(t *testing.T) {
	v := ui.NewSignal("1\n2\n3\n4\n5\n6\n7\n8")
	w := view(t, 400, 200, func() { input.TextArea("Notes", v, input.TextAreaOptions{Lines: 2}) })
	r := w.Find("Notes")
	uitest.Set(w, w.Inert, true)
	before := w.Image()
	// The caret keeps the view at the end; wheel upward.
	p := ui.Point{X: r.X + 10, Y: r.Y + r.H - 10}
	w.MoveTo(p)
	w.Scroll(p, 0, -80)
	w.Frame()
	if !bytes.Equal(before.Pix, w.Image().Pix) {
		t.Fatal("the wheel scrolled an inert text area")
	}
	uitest.Set(w, w.Inert, false)
	w.Scroll(p, 0, -80)
	if bytes.Equal(before.Pix, w.Image().Pix) {
		t.Fatal("the wheel does not scroll a live text area")
	}
}
