package code_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestDisabledScrollersHoldStill(t *testing.T) {
	var lines []string
	var logs []code.LogLine
	for i := range 30 {
		lines = append(lines, fmt.Sprint("line ", i))
		logs = append(logs, code.LogLine{ID: fmt.Sprint(i), Level: code.Info, Text: fmt.Sprint("log ", i)})
	}
	least, input := ui.NewSignal(code.Info), ui.NewSignal("")
	tt := view(t, 700, 500, func() {
		ui.Row().Children(func() {
			code.Terminal("Shell", lines, input, code.TerminalOptions{}).Disabled(true)
			code.LogViewer("Log", logs, least, code.LogViewerOptions{}).Disabled(true)
		})
	})
	tt.Frame()
	tt.Frame()
	// Disabled, it neither follows nor turns with the wheel.
	for _, l := range []string{"line 0", "00:00:00 INFO log 0"} {
		r := find(t, tt, l)
		for _, dy := range []float32{-300, 300} {
			tt.Scroll(pt(r.X+4, r.Y+4), 0, dy)
			if after := find(t, tt, l); after.Y != r.Y || after.H == 0 {
				t.Fatalf("%q moved from %v to %v", l, r, after)
			}
		}
	}
}

func TestPixelEditorSurvivesAShrinkMidDrag(t *testing.T) {
	art := ui.NewSignal("....\n....\n")
	tt := view(t, 500, 300, func() {
		code.PixelEditor("Art", art, code.PixelEditorOptions{Zoom: 8})
	})
	r := find(t, tt, "Art")
	tt.Press(pt(r.X+16*3+8, r.Y+16+8), 0)
	uitest.Set(tt, art, "..\n")
	tt.MoveTo(pt(r.X+8, r.Y+8))
	tt.Release(pt(r.X+8, r.Y+8))
	if art.Peek() != "k.\n" {
		t.Fatalf("after the shrink the drag left %q", art.Peek())
	}
}

func TestPaletteEditorSwatchesWearTheEdit(t *testing.T) {
	pal := ui.NewSignal(*pixel.SpringDay)
	tt := view(t, 600, 300, func() {
		code.PaletteEditor("Copy", pal)
	})
	click(t, tt, "R")
	tt.Key(0, ui.KeyEnd)
	// Accent, slot 8, is the second row's first swatch.
	x, y, _, _ := dots(find(t, tt, "Copy"))
	want := pal.Peek().Colors[pixel.Accent]
	if c := tt.Image().RGBAAt(2*(x+6), 2*(y+14+6)); c.R != want.R || c.G != want.G || c.B != want.B {
		t.Fatalf("the Accent swatch is %v, want the edit %v", c, want)
	}
}

func TestJSONTreeShowsAnEmptyRoot(t *testing.T) {
	for _, doc := range []string{"{}", "[]", "42"} {
		tt := view(t, 400, 200, func() {
			code.JSONTree("Doc", doc, ui.NewSignal(""), code.JSONTreeOptions{})
		})
		if r := find(t, tt, "Doc"); r.H != 2*pixel.LineHeight {
			t.Errorf("%s shows %v, want one row", doc, r)
		}
	}
}

func TestCrashScreenReadsGameOver(t *testing.T) {
	tt := view(t, 600, 300, func() {
		code.CrashScreen("panic: oops", []string(nil), code.CrashScreenOptions{})
	})
	// The group and its title both read GAME OVER.
	n := 0
	for _, s := range tt.Texts() {
		if s == "GAME OVER" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("GAME OVER read %d times in %q", n, tt.Texts())
	}
	find(t, tt, "CONTINUE?")
}

func TestTerminalShowsAnEmptyLineOnceItRuns(t *testing.T) {
	input := ui.NewSignal("")
	tt := view(t, 500, 300, func() {
		code.Terminal("Shell", []string(nil), input, code.TerminalOptions{})
	})
	click(t, tt, "COMMAND")
	x, y, w, h := dots(find(t, tt, "COMMAND"))
	empty := count(tt.Image(), x, y, w, h, pixel.Ink)
	tt.Type("help")
	tt.Key(0, ui.KeyEnter)
	if n := count(tt.Image(), x, y, w, h, pixel.Ink); n != empty {
		t.Fatalf("after Enter the field shows %d ink dots, empty is %d", n, empty)
	}
}

func TestCrashScreenStepsAtFourFPS(t *testing.T) {
	tt := view(t, 600, 300, func() {
		code.CrashScreen("panic: oops", []string(nil), code.CrashScreenOptions{})
	})
	x, y, _, _ := dots(find(t, tt, "GAME OVER"))
	// Lit for two quarter-second steps, dark for two.
	for i, lit := range []bool{true, true, false, false, true} {
		if got := at(tt.Image(), x, y) == pixel.Bad; got != lit {
			t.Fatalf("step %d: lit %v", i, got)
		}
		tt.Advance(time.Second / 4)
	}
}

func TestSpriteSheetKeepsS5Rates(t *testing.T) {
	for _, fps := range []int{2, 30} {
		mustPanic(t, fmt.Sprint(fps, " fps"), func() {
			view(t, 600, 300, func() {
				code.SpriteSheet("S", spin, ui.NewSignal(0), ui.NewSignal(false), code.SpriteSheetOptions{FPS: fps})
			})
		})
	}
}
