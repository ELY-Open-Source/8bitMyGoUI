package overlay_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestWidthAndActionsPlaceTheParts(t *testing.T) {
	const inset, line = 9, pixel.LineHeight
	const top = line + 1 + inset
	two := []overlay.Action{{ID: "no", Label: "NO"}, {ID: "ok", Label: "OK"}}
	for _, c := range []struct {
		name       string
		o          overlay.DialogOptions
		wide, high int
	}{
		{"plain", overlay.DialogOptions{}, 220, top + line + inset},
		{"narrow with actions", overlay.DialogOptions{Width: 100, Actions: two}, 100, top + line + 6 + line + inset},
	} {
		open := ui.NewSignal(true)
		w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
			overlay.Dialog("Quest", open, c.o, func() { pixel.Text("Go?", pixel.TextOptions{}) })
		})
		a, ok := w.AccessByRole(ui.RoleDialog, "Quest")
		box, text := a.Bounds, w.Find("Go?")
		if !ok || box.W != float32(2*c.wide) || box.H != float32(2*c.high) {
			t.Fatalf("%s: found %v, the window is %v, want %d×%d dots", c.name, ok, box, c.wide, c.high)
		}
		if text.X != box.X+2*inset || text.Y != box.Y+2*top {
			t.Errorf("%s: the content is at %v in %v", c.name, text, box)
		}
		if c.o.Actions == nil {
			continue
		}
		no, yes := w.Find("NO"), w.Find("OK")
		if yes.X+yes.W != box.X+box.W-2*inset || no.X+no.W != yes.X-2*4 {
			t.Errorf("%s: the actions are at %v and %v in %v", c.name, no, yes, box)
		}
		// Nobody has to hear an action.
		if w.Click("OK"); open.Peek() {
			t.Errorf("%s: an action without OnAction left it open", c.name)
		}
	}
}

func TestALongTitleStaysInItsTab(t *testing.T) {
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		overlay.Dialog("A title far too long for so narrow a window", ui.NewSignal(true), overlay.DialogOptions{Width: 100}, func() {})
	})
	x, y, wide, _ := w.Box("A title far too long for so narrow a window")
	d := w.Dots()
	if wide != 100 || d.Count(x+4, y, 90, (pixel.LineHeight+2), pixel.Ink) == 0 {
		t.Fatalf("the title does not show in %d dots", wide)
	}
	if n := d.Count(x+94, y, 60, (pixel.LineHeight + 2), pixel.Ink); n != 0 {
		t.Errorf("%d dots of the title run past the tab", n)
	}
	if n := d.Count(x+96, y, 60, (pixel.LineHeight+2)-1, pixel.Edge); n != 0 {
		t.Errorf("%d dots of the tab run past the window", n)
	}
	if n := d.Count(x+5, y+(pixel.LineHeight+2)-1, 90, 3, pixel.Face); n != 90*3 {
		t.Errorf("%d of %d dots join the tab to the window", n, 90*3)
	}
}

func TestTheBackdropCheckersWhatLiesUnder(t *testing.T) {
	d := openSave(t, uitest.Options{}, false)
	x, y, _, _ := d.Box("OPEN")
	back := func() int { return d.Dots().Count(x+2, y+2, 8, 8, pixel.Back) }
	if n := back(); n != 0 {
		t.Fatalf("%d Back dots on the opener", n)
	}
	uitest.Set(d.Window, d.open, true)
	if n := back(); n != 32 {
		t.Fatalf("%d of 64 dots under the backdrop are Back, want 32", n)
	}
}

// Nothing in this panel repaints the backdrop.
func TestTheBackdropFollowsThePaletteAlone(t *testing.T) {
	pal := ui.NewSignal(pixel.SpringDay)
	w := uitest.Open(t, 640, 400, uitest.Options{}, func() {
		pixel.Scope(pixel.Settings{Palette: pal.Get}, func() {
			pixel.DialogBase(ui.NewSignal(true), func(back, _ ui.Element) { overlay.Dim(back, pixel.Fixed(pixel.Back), 8) })
		})
	})
	for _, p := range pixel.Palettes {
		uitest.Set(w, pal, p)
		got, want := w.Image().RGBAAt(0, 0), p.C(pixel.Back)
		if got.R != want.R || got.G != want.G || got.B != want.B {
			t.Errorf("%s: the backdrop is %v, want %v", p.Name, got, want)
		}
	}
}

func TestDialogLogsActionsAndClosings(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	d := openSave(t, uitest.Options{}, true)
	buf.Reset()
	d.Click("SAVE")
	uitest.Set(d.Window, d.open, true)
	d.Key(0, ui.KeyEscape)
	out := buf.String()
	for _, line := range []string{`msg="8bit: dialog action" title="Save game?" action=save`, `msg="8bit: dialog closed" title="Save game?"`} {
		if strings.Count(out, line) != 1 {
			t.Errorf("%s: not once in %q", line, out)
		}
	}
}
