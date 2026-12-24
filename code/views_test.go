package code_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestLogViewerFiltersByLevel(t *testing.T) {
	at := uitest.Start
	lines := []code.LogLine{{ID: "d", At: at, Level: code.Debug, Text: "d"}, {ID: "i", At: at, Level: code.Info, Text: "i"}, {ID: "e", At: at, Level: code.Error, Text: "e"}}
	least, changes := ui.NewSignal(code.Info), 0
	tt := view(t, 600, 300, func() {
		code.LogViewer("Log", lines, least, code.LogViewerOptions{}).OnChange(func() { changes++ })
	})
	if tt.HasText("10:30:00 DEBUG d") || !tt.HasText("10:30:00 INFO i") {
		t.Fatalf("INFO and up shows %q", tt.Texts())
	}
	x, y, w, h := dots(find(t, tt, "10:30:00 ERROR e"))
	if count(tt.Image(), x, y, w, h, pixel.Bad) == 0 {
		t.Fatal("an ERROR line is not Bad")
	}
	click(t, tt, "ERROR")
	if least.Peek() != code.Error || changes != 1 || tt.HasText("10:30:00 INFO i") {
		t.Fatalf("ERROR filter: least %v, changes %v, %q", least.Peek(), changes, tt.Texts())
	}
	uitest.Set(tt, least, code.Debug)
	if !tt.HasText("10:30:00 DEBUG d") || changes != 1 {
		t.Fatalf("an outside level shows %q", tt.Texts())
	}
	mustPanic(t, "a level past ERROR", func() {
		view(t, 600, 300, func() {
			code.LogViewer("Log", []code.LogLine(nil), ui.NewSignal(code.Level(4)), code.LogViewerOptions{})
		})
	})
}

func TestHexViewerWalksBytes(t *testing.T) {
	data := []byte("HELLO\x00WORLD\x00\x01\x02\x03\x04\xff\xfe\x00\x10")
	cur, changes := ui.NewSignal(0), 0
	tt := view(t, 600, 300, func() {
		code.HexViewer("Bytes", data, cur, code.HexViewerOptions{}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Bytes")
	x, y, _, _ := dots(r)
	img := tt.Image()
	// The cursor's cell is Accent; a zero byte is Faint.
	if at(img, x+1, y+2) != pixel.Accent || count(img, x+5*12, y, 11, 12, pixel.Faint) == 0 || count(img, x+12, y, 11, 12, pixel.Faint) != 0 {
		t.Fatal("cursor or zero bytes are not marked")
	}
	click(t, tt, "Bytes")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if cur.Peek() != 9 || changes == 0 {
		t.Fatalf("Right, Down: cursor %d, changes %v", cur.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if cur.Peek() != len(data)-1 {
		t.Fatalf("End: cursor %d", cur.Peek())
	}
	before := changes
	uitest.Set(tt, cur, 1)
	if at(tt.Image(), x+12+1, y+2) != pixel.Accent || changes != before {
		t.Fatal("an outside cursor is not drawn, or counted as an edit")
	}
	for name, cols := range map[string]int{"3 a row": 3, "17 a row": 17} {
		mustPanic(t, name, func() {
			view(t, 600, 300, func() {
				code.HexViewer("B", data, ui.NewSignal(0), code.HexViewerOptions{Columns: cols})
			})
		})
	}
}

func TestMemoryMapFillsByUse(t *testing.T) {
	tt := view(t, 600, 300, func() {
		code.MemoryMap("Memory", []code.Bank{{ID: "0", Name: "ROM0", Used: 15, Size: 16}, {ID: "1", Name: "ROM1", Used: 8, Size: 16}, {ID: "2", Name: "WRAM", Used: 3, Size: 16}, {ID: "3", Name: "OAM", Size: 16}}, code.MemoryMapOptions{})
	})
	for i, tc := range []struct {
		label string
		floor pixel.Slot
	}{{"ROM0, 0 of 0 KB, 93%", pixel.Bad}, {"ROM1, 0 of 0 KB, 50%", pixel.Warn}, {"WRAM, 0 of 0 KB, 18%", pixel.Good}, {"OAM, 0 of 0 KB, 0%", pixel.Well}} {
		x, y, _, _ := dots(find(t, tt, tc.label))
		if got := at(tt.Image(), x+20, y+26); got != tc.floor {
			t.Errorf("bank %d floor is %v, want %v", i, got, tc.floor)
		}
	}
	for name, b := range map[string]code.Bank{"overfull": {Name: "A", Used: 2, Size: 1}, "empty": {Name: "A"}, "hanzi": {Name: "内存", Size: 1}} {
		mustPanic(t, name, func() {
			view(t, 600, 300, func() { code.MemoryMap("M", []code.Bank{b}, code.MemoryMapOptions{}) })
		})
	}
}

func TestJSONTreeOpensAndRejectsBadJSON(t *testing.T) {
	sel, toggled, changes := ui.NewSignal(""), false, 0
	doc := ui.NewSignal(`{"a": {"b": 1}, "c": "x"}`)
	tt := view(t, 600, 300, func() {
		code.JSONTree("Doc", doc, sel, code.JSONTreeOptions{OnToggle: func(string, bool) { toggled = true }}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Doc")
	if r.H != 2*2*pixel.LineHeight {
		t.Fatalf("closed, the tree is %v tall", r.H)
	}
	tt.ClickAt(pt(r.X+r.W/2, r.Y+r.H/4))
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyRight)
	if r := find(t, tt, "Doc"); !toggled || r.H != 3*2*pixel.LineHeight {
		t.Fatalf("Right did not open a: toggled %v, %v tall", toggled, r.H)
	}
	if sel.Peek() != "0" || changes == 0 {
		t.Fatalf("chosen %q after %d changes", sel.Peek(), changes)
	}
	before := changes
	uitest.Set(tt, sel, "1")
	x, y, _, _ := dots(find(t, tt, "Doc"))
	if at(tt.Image(), x+1, y+2*pixel.LineHeight+1) != pixel.Accent || changes != before {
		t.Fatal("an outside choice is not lit, or counted as an edit")
	}
	uitest.Set(tt, doc, `{"z": 1}`)
	if r := find(t, tt, "Doc"); r.H != 2*pixel.LineHeight {
		t.Fatalf("a new document is %v tall", r.H)
	}
	for name, doc := range map[string]string{"broken": `{"a": }`, "two values": `{} {}`, "a stray brace": `{}}`} {
		panics(t, name, func() { code.JSONTree("J", doc, ui.NewSignal(""), code.JSONTreeOptions{}) })
	}
}

func TestVariablesChooseByID(t *testing.T) {
	sel, changes := ui.NewSignal(""), 0
	vars := ui.NewSignalFunc([]code.Var{{ID: "hp", Name: "HP", Type: "int", Value: "3"}}, nil)
	tt := view(t, 600, 300, func() {
		code.Variables("Locals", vars, sel, code.VariablesOptions{}).OnChange(func() { changes++ })
	})
	row := find(t, tt, "Locals")
	tt.ClickAt(pt(row.X+row.W/2, row.Y+row.H/2))
	if sel.Peek() != "hp" || changes != 1 {
		t.Fatalf("chosen %q after %d changes", sel.Peek(), changes)
	}
	uitest.Set(tt, vars, []code.Var{{ID: "hp", Name: "HP", Type: "int", Value: "4"}, {ID: "mp", Name: "MP", Type: "int", Value: "1"}})
	find(t, tt, "HP: int 4")
	x, y, _, _ := dots(find(t, tt, "Locals"))
	uitest.Set(tt, sel, "mp")
	if at(tt.Image(), x+1, y+pixel.LineHeight+1) != pixel.Accent || changes != 1 {
		t.Fatal("an outside choice is not lit, or counted as an edit")
	}
}

func TestDiffViewSignsAndColors(t *testing.T) {
	tt := view(t, 600, 300, func() {
		code.DiffView("Diff", "a = 1\nb = 2", "a = 1\nb = 3\nc = 4", code.DiffViewOptions{})
	})
	find(t, tt, "  a = 1")
	for label, s := range map[string]pixel.Slot{"- b = 2": pixel.Bad, "+ b = 3": pixel.Good, "+ c = 4": pixel.Good} {
		x, y, w, h := dots(find(t, tt, label))
		if at(tt.Image(), x, y+2) != s || count(tt.Image(), x+32, y, w-32, h, s) == 0 {
			t.Errorf("%q has no %v bar and text", label, s)
		}
	}
}

func TestCrashScreenBlinksAndContinues(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		cont := false
		tt := uitest.Open(t, 600, 300, uitest.Options{Reduce: reduce}, func() {
			code.CrashScreen("panic: oops", []string{"main.main()"}, code.CrashScreenOptions{OnContinue: func() { cont = true }})
		})
		find(t, tt, "panic: oops")
		find(t, tt, "  main.main()")
		// The group is named by its title and found first.
		x, y, _, _ := dots(find(t, tt, "GAME OVER"))
		corner := func() pixel.Slot { return at(tt.Image(), x, y) }
		if corner() != pixel.Bad {
			t.Fatal("the frame is not lit at first")
		}
		tt.Advance(time.Second/2 + time.Millisecond)
		if lit := corner() == pixel.Bad; lit != reduce {
			t.Fatalf("reduce %v: lit %v half a second on", reduce, lit)
		}
		click(t, tt, "CONTINUE?")
		if !cont {
			t.Fatal("CONTINUE did not continue")
		}
	}
	mustPanic(t, "no error", func() {
		view(t, 600, 300, func() { code.CrashScreen("", []string(nil), code.CrashScreenOptions{}) })
	})
}

func TestFPSMeterKeepsTheNewestAndColorsByTime(t *testing.T) {
	ms := time.Millisecond
	// Twenty dots hold eight bars: the first two scroll off.
	frames := []time.Duration{20 * ms, 20 * ms, 40 * ms, 10 * ms, 10 * ms, 10 * ms, 10 * ms, 10 * ms, 10 * ms, 20 * ms}
	tt := view(t, 600, 300, func() {
		code.FPSMeter("Frames", frames, code.FPSMeterOptions{Width: 20, Height: 30})
	})
	x, y, _, _ := dots(find(t, tt, "Frames"))
	bar := func(i int) pixel.Slot { return at(tt.Image(), x+2+2*i, y+8+30-3) }
	if bar(0) != pixel.Bad || bar(1) != pixel.Good || bar(7) != pixel.Warn {
		t.Fatalf("bars %v %v %v", bar(0), bar(1), bar(7))
	}
	mustPanic(t, "a negative frame", func() {
		view(t, 600, 300, func() {
			code.FPSMeter("F", []time.Duration{-1}, code.FPSMeterOptions{})
		})
	})
}

func TestProfilerBarsPlaceSpansByTime(t *testing.T) {
	ms := time.Millisecond
	root := code.Span{Name: "frame", Length: 10 * ms, Children: []code.Span{{Name: "a", Length: 5 * ms}, {Name: "b", Start: 5 * ms, Length: 5 * ms, Children: []code.Span{{Name: "c", Start: 5 * ms, Length: ms}}}}}
	tt := view(t, 600, 300, func() {
		code.ProfilerBars("Frame", func() code.Span { return root }, code.ProfilerBarsOptions{Width: 100})
	})
	x, y, _, h := dots(find(t, tt, "Frame"))
	img := tt.Image()
	row := func(r int) int { return y + r*pixel.LineHeight + 6 }
	if h != 3*pixel.LineHeight || at(img, x+99, row(0)) != pixel.Accent || at(img, x+30, row(1)) != pixel.Info ||
		at(img, x+52, row(2)) != pixel.Good || at(img, x+80, row(2)) == pixel.Good {
		t.Fatal("bars are not where their spans are")
	}
	mustPanic(t, "a child past its parent", func() {
		view(t, 600, 300, func() {
			code.ProfilerBars("F", func() code.Span {
				return code.Span{Length: ms, Children: []code.Span{{Start: ms / 2, Length: ms}}}
			}, code.ProfilerBarsOptions{})
		})
	})
}
