package code_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestBreakpointsToggleByClickAndEnter(t *testing.T) {
	src, changes := ui.NewSignal("a := 1\nb := 2\nc := 3"), 0
	marks := ui.NewSignalFunc(map[int]bool{}, nil)
	tt := view(t, 400, 200, func() {
		code.Breakpoints("Code", src, marks).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Code")
	x, y, _, _ := dots(r)
	line2 := pt(r.X+20, r.Y+float32(2*pixel.LineHeight)+12)
	tt.ClickAt(line2)
	if !marks.Peek()[2] || changes != 1 || at(tt.Image(), x+5, y+pixel.LineHeight+6) != pixel.Bad {
		t.Fatalf("a click on line 2: %v", marks.Peek())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.ClickAt(line2)
	if m := marks.Peek(); !m[3] || m[2] || len(m) != 1 || changes != 3 {
		t.Fatalf("Down, Enter, then line 2 again: %v", m)
	}
	// Marks set from outside show, and are no edit.
	uitest.Set(tt, marks, map[int]bool{1: true})
	if at(tt.Image(), x+5, y+6) != pixel.Bad || changes != 3 {
		t.Fatal("an outside mark is not drawn")
	}
	uitest.Set(tt, marks, map[int]bool{})
	// Fewer lines keep the cursor on the code.
	uitest.Set(tt, src, "a := 1")
	tt.Key(0, ui.KeyEnter)
	if !marks.Peek()[1] {
		t.Fatalf("after the code shrank: %v", marks.Peek())
	}
	panics(t, "no marks", func() { code.Breakpoints("C", "x", nil) })
}

func TestCommandHistoryReruns(t *testing.T) {
	sel, changes, rerun := ui.NewSignal("a"), 0, ""
	tt := view(t, 400, 200, func() {
		code.CommandHistory("History", []code.Command{{ID: "a", Text: "ls"}, {ID: "b", Text: "run"}}, sel,
			code.CommandHistoryOptions{OnRerun: func(c code.Command) { rerun = c.Text }}).OnChange(func() { changes++ })
	})
	click(t, tt, "run")
	if sel.Peek() != "b" || changes != 1 {
		t.Fatalf("clicking run: %q, %d changes", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if rerun != "run" {
		t.Fatal("Enter did not rerun")
	}
	x, y, w, h := dots(find(t, tt, "History"))
	before := tt.Image()
	uitest.Set(tt, sel, "a")
	after, differs := tt.Image(), false
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			differs = differs || at(before, i, j) != at(after, i, j)
		}
	}
	if !differs || changes != 1 {
		t.Fatal("an outside choice is not drawn, or counted as an edit")
	}
}

func TestShortcutListNamesChords(t *testing.T) {
	tt := view(t, 400, 200, func() {
		code.ShortcutList("Keys", []code.Shortcut{{ID: "save", Action: "Save", Keys: []string{"Ctrl", "S"}}}, code.ShortcutListOptions{})
	})
	find(t, tt, "Save, Ctrl+S")
	mustPanic(t, "an action without keys", func() {
		view(t, 400, 200, func() {
			code.ShortcutList("K", []code.Shortcut{{Action: "Nothing"}}, code.ShortcutListOptions{})
		})
	})
}

func TestDebugGridRulesItsContent(t *testing.T) {
	tt := view(t, 400, 200, func() {
		code.DebugGrid(code.DebugGridOptions{Step: 4}, func() {
			ui.Box().Style(style.Size(40, style.Length(40))).Label("thing")
		})
	})
	x, y, _, _ := dots(find(t, tt, "thing"))
	img := tt.Image()
	if at(img, x, y) != pixel.Accent || at(img, x+4, y+2) != pixel.Accent || at(img, x+1, y+1) == pixel.Accent || at(img, x-10, y-10) != pixel.Shade {
		t.Fatal("no grid every four dots, or no rulers")
	}
	for _, step := range []int{1, 33} {
		mustPanic(t, "a step outside 2–32", func() {
			view(t, 400, 200, func() { code.DebugGrid(code.DebugGridOptions{Step: step}, func() {}) })
		})
	}
}

func TestPixelEditorPaintsFillsErasesPicks(t *testing.T) {
	art, changes := ui.NewSignal("....\n....\n....\n"), 0
	tt := view(t, 500, 300, func() {
		code.PixelEditor("Art", art, code.PixelEditorOptions{Zoom: 8}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Art")
	cell := func(cx, cy int) ui.Point { return pt(r.X+float32(16*cx+8), r.Y+float32(16*cy+8)) }
	// A drag paints every cell it crosses, even jumping.
	tt.Press(cell(0, 0), 0)
	tt.MoveTo(cell(3, 0))
	tt.Release(cell(3, 0))
	if art.Peek() != "kkkk\n....\n....\n" || changes == 0 {
		t.Fatalf("a drag across row 0 left %q", art.Peek())
	}
	click(t, tt, "ERASE")
	tt.ClickAt(cell(1, 0))
	if art.Peek() != "k.kk\n....\n....\n" {
		t.Fatalf("erasing left %q", art.Peek())
	}
	// The erased dot touches the clear rows: one run.
	click(t, tt, "FILL")
	tt.ClickAt(cell(0, 2))
	if art.Peek() != "kkkk\nkkkk\nkkkk\n" {
		t.Fatalf("filling the clear run left %q", art.Peek())
	}
	click(t, tt, "COLOR")
	tt.Key(0, ui.KeyHome)
	for range int(pixel.Good) {
		tt.Key(0, ui.KeyRight)
	}
	click(t, tt, "PEN")
	tt.ClickAt(cell(1, 0))
	// Back to Ink; PICK takes Good, the pen lays it.
	click(t, tt, "COLOR")
	tt.Key(0, ui.KeyHome)
	click(t, tt, "PICK")
	tt.ClickAt(cell(1, 0))
	tt.ClickAt(cell(2, 2))
	if art.Peek() != "kgkk\nkkkk\nkkgk\n" {
		t.Fatalf("pick then paint left %q", art.Peek())
	}
	click(t, tt, "COPY")
	if tt.Clipboard() != art.Peek() {
		t.Fatalf("COPY gave %q", tt.Clipboard())
	}
	// Art set from outside shows, and is no edit.
	before := changes
	uitest.Set(tt, art, "gggg\ngggg\ngggg\n")
	if x, y, _, _ := dots(find(t, tt, "Art")); at(tt.Image(), x+4, y+4) != pixel.Good || changes != before {
		t.Fatal("outside art is not drawn, or counted as an edit")
	}
	for name, a := range map[string]string{"two frames": "k\n\nk", "bad letter": "z"} {
		mustPanic(t, name, func() {
			view(t, 500, 300, func() { code.PixelEditor("A", ui.NewSignal(a), code.PixelEditorOptions{}) })
		})
	}
}

func TestPixelEditorKeysAndGrid(t *testing.T) {
	art := ui.NewSignal("...\n...\n")
	tt := view(t, 500, 300, func() {
		code.PixelEditor("Art", art, code.PixelEditorOptions{Zoom: 4})
	})
	// The click paints the middle; keys paint above it.
	click(t, tt, "Art")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if art.Peek() != ".k.\n.k.\n" {
		t.Fatalf("Home, Right, Enter left %q", art.Peek())
	}
	x, y, _, _ := dots(find(t, tt, "Art"))
	if at(tt.Image(), x+4, y+1) != pixel.Shade {
		t.Fatal("no grid line between cells")
	}
	click(t, tt, "GRID")
	if at(tt.Image(), x+4, y+1) == pixel.Shade {
		t.Fatal("GRID off still draws lines")
	}
}

func TestPaletteEditorStepsChannelsAndPreviews(t *testing.T) {
	pal, changes := ui.NewSignal(*pixel.SpringDay), 0
	tt := view(t, 600, 300, func() {
		code.PaletteEditor("Copy", pal).OnChange(func() { changes++ })
	})
	click(t, tt, "R")
	before := changes
	tt.Key(0, ui.KeyEnd)
	if pal.Peek().Colors[pixel.Accent].R != 255 || changes != before+1 || pixel.SpringDay.Colors[pixel.Accent].R == 255 {
		t.Fatalf("End on R gave %v; the palette itself must not change", pal.Peek().Colors[pixel.Accent])
	}
	tt.Key(0, ui.KeyLeft)
	if changes != before+2 {
		t.Fatalf("two key edits told %d times", changes-before)
	}
	if pal.Peek().Colors[pixel.Accent].R != 238 {
		t.Fatalf("a step down from 255 is 238, got %d", pal.Peek().Colors[pixel.Accent].R)
	}
	// The preview's title bar wears the edited Accent.
	x, y, _, _ := dots(find(t, tt, "PREVIEW"))
	img, want := tt.Image(), pal.Peek().Colors[pixel.Accent]
	if c := img.RGBAAt(2*(x+10), 2*(y+6)); c.R != want.R || c.G != want.G || c.B != want.B {
		t.Fatalf("preview title %v, want %v", c, want)
	}
	outside := *pixel.SpringDay
	before = changes
	outside.Colors[pixel.Accent] = pixel.WinterDay.Colors[pixel.Accent]
	uitest.Set(tt, pal, outside)
	want = outside.Colors[pixel.Accent]
	if c := tt.Image().RGBAAt(2*(x+10), 2*(y+6)); c.R != want.R || c.G != want.G || c.B != want.B || changes != before {
		t.Fatalf("an outside palette shows %v, want %v", c, want)
	}
	mustPanic(t, "no palette", func() {
		view(t, 600, 300, func() { code.PaletteEditor("P", nil) })
	})
}

var spin = pixel.MustSprite("g\n\nr\n\nb\n\ny")

func TestSpriteSheetPlaysFromTheChosenFrame(t *testing.T) {
	frame, playing, changes := ui.NewSignal(0), ui.NewSignal(false), 0
	tt := view(t, 600, 300, func() {
		code.SpriteSheet("Sheet", spin, frame, playing, code.SpriteSheetOptions{FPS: 4}).OnChange(func() { changes++ })
	})
	click(t, tt, "PLAY")
	if !playing.Peek() || frame.Peek() != 0 || changes != 1 {
		t.Fatalf("PLAY: playing %v at %d", playing.Peek(), frame.Peek())
	}
	tt.Advance(250 * time.Millisecond)
	tt.Advance(250 * time.Millisecond)
	if frame.Peek() != 2 || changes != 1 {
		t.Fatalf("half a second at 4 fps: frame %d", frame.Peek())
	}
	tt.Advance(500 * time.Millisecond)
	if frame.Peek() != 0 {
		t.Fatalf("four frames on, it wraps: %d", frame.Peek())
	}
	// Choosing a frame while playing plays on from it.
	click(t, tt, "Sheet")
	before := changes
	tt.Key(0, ui.KeyEnd)
	tt.Advance(250 * time.Millisecond)
	if frame.Peek() != 0 || changes != before+1 {
		t.Fatalf("End then a step: frame %d, want 0 after 3", frame.Peek())
	}
	click(t, tt, "PLAY")
	tt.Advance(time.Second)
	if playing.Peek() || frame.Peek() != 0 {
		t.Fatalf("paused, it moved to %d", frame.Peek())
	}
	before = changes
	uitest.Set(tt, frame, 2)
	find(t, tt, "Sheet 3")
	if changes != before {
		t.Fatal("an outside frame counted as an edit")
	}
	mustPanic(t, "a frame past the sheet", func() {
		view(t, 600, 300, func() {
			code.SpriteSheet("S", spin, ui.NewSignal(4), ui.NewSignal(false), code.SpriteSheetOptions{})
		})
	})
}

func TestGlyphMapTurnsPages(t *testing.T) {
	r, changes := ui.NewSignal('A'), 0
	tt := view(t, 600, 300, func() {
		code.GlyphMap("Glyphs", r).OnChange(func() { changes++ })
	})
	find(t, tt, "U+0041 A")
	click(t, tt, "U+0041 A")
	click(t, tt, "Glyphs")
	for _, step := range []struct {
		key  ui.Key
		want rune
	}{{ui.KeyHome, 0}, {ui.KeyPageUp, 0}, {ui.KeyEnd, 127}, {ui.KeyPageDown, 255}, {ui.KeyLeft, 254}, {ui.KeyPageUp, 126}} {
		tt.Key(0, step.key)
		if r.Peek() != step.want {
			t.Fatalf("after key %v: %U, want %U", step.key, r.Peek(), step.want)
		}
	}
	if changes == 0 {
		t.Fatal("the user's edits were not told")
	}
	before := changes
	uitest.Set(tt, r, 0x0378)
	find(t, tt, "U+0378")
	if changes != before {
		t.Fatal("an outside rune counted as an edit")
	}
	mustPanic(t, "past the last rune", func() {
		view(t, 600, 300, func() {
			code.GlyphMap("G", ui.NewSignal(rune(0x110000)))
		})
	})
}

func TestRegisterViewLightsWhatChanged(t *testing.T) {
	cpu := ui.NewSignal(code.CPU{SP: 0xFD, P: 0x24, PC: 0xC000})
	tt := view(t, 600, 300, func() { code.RegisterView("CPU", cpu.Get, code.RegisterViewOptions{}) })
	for _, l := range []string{"A $00", "X $00", "SP $FD", "PC $C000", "P $24"} {
		find(t, tt, l)
	}
	// Hex text fills the first 40 dots of a row.
	accent := func(label string) int {
		x, y, _, h := dots(find(t, tt, label))
		return count(tt.Image(), x, y, 40, h, pixel.Accent)
	}
	if accent("A $00") != 0 {
		t.Fatal("nothing changed yet, but A is lit")
	}
	next := cpu.Peek()
	next.A, next.P = 0x3F, 0x25
	uitest.Set(tt, cpu, next)
	if accent("A $3F") == 0 || accent("X $00") != 0 {
		t.Fatal("A changed but is not lit, or X is")
	}
	// I and the spare bit are set; C just flipped.
	x, y, _, _ := dots(find(t, tt, "P $25"))
	img := tt.Image()
	flag := func(i int) pixel.Slot { return at(img, x+i*9+2, y+3) }
	if flag(5) != pixel.Good || flag(7) != pixel.Good || flag(0) != pixel.Well || at(img, x+7*9, y+3) != pixel.Accent {
		t.Fatal("flags do not show the P bits")
	}
}
