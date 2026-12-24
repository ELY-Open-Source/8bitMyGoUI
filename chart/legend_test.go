package chart_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestLegendTogglesSeries(t *testing.T) {
	hidden, changes := ui.NewSet[string](), 0
	disabled := ui.NewSignal(false)
	tt := open(t, 300, 60, func() {
		chart.Legend("Series", hp, hidden).Disabled(disabled).OnChange(func() { changes++ })
	})
	tt.Click("MP")
	if hidden.PeekHas("hp") || !hidden.PeekHas("mp") || changes != 1 {
		t.Fatalf("a click on MP left %v hidden, %d changes", hidden.PeekKeys(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if !hidden.PeekHas("hp") || !hidden.PeekHas("mp") || changes != 2 {
		t.Fatalf("click MP, Left, Space left %v hidden, %d changes", hidden.PeekKeys(), changes)
	}
	tt.Dots().Keep()
	r := tt.Find("HP")
	for name, off := range map[string]*ui.Signal[bool]{"disabled": disabled, "inert": tt.Inert} {
		uitest.Set(tt, off, true)
		tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
		tt.Key(0, ui.KeySpace)
		if !hidden.PeekHas("hp") || changes != 2 {
			t.Fatalf("a %s legend toggled", name)
		}
		uitest.Set(tt, off, false)
	}
	tt.Click("HP")
	if hidden.PeekHas("hp") || changes != 3 {
		t.Fatalf("a click on HP left %v hidden, %d changes", hidden.PeekKeys(), changes)
	}
}

func TestLegendShowsAnOutsideChange(t *testing.T) {
	changes := 0
	show := func(hidden *ui.Set[string]) *uitest.Window {
		return open(t, 300, 60, func() { chart.Legend("Series", hp, hidden).OnChange(func() { changes++ }) })
	}
	hidden := ui.NewSet[string]()
	tt := show(hidden)
	before := bytes.Clone(tt.Image().Pix)
	hidden.Add("mp")
	tt.Frame()
	if after := tt.Image().Pix; bytes.Equal(before, after) || !bytes.Equal(after, show(ui.NewSet("mp")).Image().Pix) {
		t.Fatal("hiding MP from outside does not show")
	}
	if !tt.Checked("HP") || tt.Checked("MP") || changes != 0 {
		t.Fatalf("HP on %v, MP on %v, %d changes", tt.Checked("HP"), tt.Checked("MP"), changes)
	}
}

func TestLegendKeyUnderAVeilHidesNothing(t *testing.T) {
	for _, veil := range []bool{false, true} {
		hidden := ui.NewSet[string]()
		tt := open(t, 400, 200, func() { chart.Legend("Key", hp, hidden) })
		tt.Key(0, ui.KeyTab)
		uitest.Set(tt, tt.Inert, veil)
		tt.Key(0, ui.KeySpace)
		if hidden.PeekHas("hp") == veil {
			t.Errorf("veiled %v, Space left %v hidden", veil, hidden.PeekKeys())
		}
	}
}

func TestLegendKeyTakesItsFocusBackAfterAVeil(t *testing.T) {
	hidden := ui.NewSet[string]()
	tt := open(t, 400, 200, func() { chart.Legend("Key", hp, hidden) })
	tt.Key(0, ui.KeyTab)
	uitest.Set(tt, tt.Inert, true)
	if tt.Focused("HP") {
		t.Fatal("HP keeps the focus under a veil")
	}
	uitest.Set(tt, tt.Inert, false)
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	if !tt.Focused("HP") || !hidden.PeekHas("hp") {
		t.Fatalf("after a veil HP has the focus: %v, Space left %v hidden", tt.Focused("HP"), hidden.PeekKeys())
	}
}

func TestLegendTellsItsKeys(t *testing.T) {
	tt := open(t, 300, 60, func() { chart.Legend("Series", hp, ui.NewSet("mp")) })
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Series"); !ok {
		t.Errorf("no group named Series in %+v", tt.AccessAll())
	}
	for name, shown := range map[string]bool{"HP": true, "MP": false} {
		if a, ok := tt.AccessByRole(ui.RoleToggleButton, name); !ok || a.Checked != shown {
			t.Errorf("%s is a toggle button: %v, on: %v, want on: %v", name, ok, a.Checked, shown)
		}
	}
}

func TestLegendDithersWhenOff(t *testing.T) {
	off := ui.NewSignal(true)
	tt := open(t, 300, 60, func() { chart.Legend("Series", hp, ui.NewSet[string]()).Disabled(off) })
	x, y, _, _ := tt.Box("HP")
	if n := tt.Dots().Count(x, y+5, 6, 6, pixel.Good); n != 18 {
		t.Fatalf("a swatch turned off holds %d of 36 dots", n)
	}
	uitest.Set(tt, off, false)
	if n := tt.Dots().Count(x, y+5, 6, 6, pixel.Good); n != 36 {
		t.Fatalf("a swatch turned on holds %d of 36 dots", n)
	}
}
