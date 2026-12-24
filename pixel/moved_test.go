package pixel_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// port is a box that scrolls and keeps its height.
var port = s.Of(s.Width(80), s.Height(60), s.NoShrink(true))

func line(i int) { pixel.Text(fmt.Sprint("row ", i), pixel.TextOptions{}) }

// wheeled scrolls view by odd DIPs, watching the dots.
func wheeled(t *testing.T, view func()) {
	t.Helper()
	w := uitest.Open(t, 80, 80, uitest.Options{}, view)
	was := w.Find("row 1").Y
	for _, by := range []float32{1, 2, 5} {
		w.Wheel(ui.Point{X: 20, Y: 30}, 0, by, true, 0)
		now := w.Find("row 1").Y
		if was-now != by {
			t.Fatalf("wheeled by %v, moved by %v", by, was-now)
		}
		was = now
		w.Dots().Keep()
	}
}

func TestAWheeledScrollViewKeepsWholeDots(t *testing.T) {
	wheeled(t, func() {
		ui.ScrollView().Style(port).Children(func() {
			for i := range 20 {
				line(i)
			}
		})
	})
}

func TestAWheeledListKeepsWholeDots(t *testing.T) {
	wheeled(t, func() {
		items := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		pixel.List(items, itself, func(i int, _ ui.ListRow) { line(i) }).Label("list").Style(port)
	})
}

func TestMovedDialogKeepsWholeDots(t *testing.T) {
	for _, grown := range []float32{1, 3, 6, 10} {
		open, high, st := ui.NewSignal(true), ui.NewSignal(float32(0)), pixel.State{}
		w := uitest.Open(t, 200, 120, uitest.Options{}, func() {
			k := pixel.K()
			pixel.DialogBase(open, func(_, panel ui.Element) {
				panel.Label("panel").Style(s.Width(80), s.Padding(k.D(4)))
				panel.Draw(func(p *ui.Painter, r ui.Rect) {
					g := k.Canvas(p, r)
					g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
				})
				k.Follow(panel, nil)
				pixel.Text("title", pixel.TextOptions{})
				ui.Box().Style(s.Width(9), s.Height(func() float32 { return high.Get() }))
				block("ok", &st, func() {})
			})
		})
		w.Dots().Keep()
		was := w.Find("title").Y
		uitest.Set(w, high, grown)
		if now := w.Find("title").Y; was-now != grown/2 {
			t.Fatalf("grown by %v: the title moved by %v", grown, was-now)
		}
		w.Dots().Keep()
	}
}
