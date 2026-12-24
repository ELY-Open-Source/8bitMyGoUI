package text_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// step is one at 15 fps; start begins one.
const step = time.Second / 15

var start = time.Unix(0, 1_000_000_000_000_000/int64(step)*int64(step))

// open is a window whose clock begins at start.
func open(t *testing.T, w, h float32, view func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Now: start}, view)
}

// at moves the clock to show start plus d.
func at(t *testing.T, w *uitest.Window, d time.Duration) {
	t.Helper()
	const frame = 16 * time.Millisecond
	if w.Now().After(start.Add(d - frame)) {
		t.Fatalf("the clock is past %v already: %v", d, w.Now().Sub(start))
	}
	w.Advance(start.Add(d - frame).Sub(w.Now()))
	if got := w.Now().Sub(start); got != d {
		t.Fatalf("the frame shows %v, want %v", got, d)
	}
}

// inBox gives view a width in DIPs.
func inBox(width float32, view func()) func() {
	return func() { ui.Box().Style(style.Width(width)).Children(view) }
}

func TestHeadingLevels(t *testing.T) {
	w := open(t, 600, 300, func() {
		ui.Column().Children(func() {
			text.Heading("BIG", text.HeadingOptions{})
			text.Heading("small", text.HeadingOptions{Level: 3})
		})
	})
	if _, _, wide, high := w.Box("BIG"); wide != pixel.Measure("BIG")*3+1 || high != pixel.LineHeight*3+1 {
		t.Fatalf("level 1 box %d×%d", wide, high)
	}
	if _, _, _, high := w.Box("small"); high != pixel.LineHeight+1 {
		t.Fatalf("level 3 box %d high", high)
	}
}

func TestParagraphAlignAndLimit(t *testing.T) {
	words := "one two three four five six seven eight nine ten"
	w := open(t, 400, 300, inBox(200, func() {
		text.Paragraph(words, text.ParagraphOptions{MaxLines: 1})
		text.Paragraph("hi", text.ParagraphOptions{Align: text.Center})
		text.Paragraph("hi", text.ParagraphOptions{Align: text.Right})
	}))
	if r := w.Find(words); r.H != pixel.LineHeight*2 {
		t.Fatalf("MaxLines 1 paragraph is %v DIPs tall", r.H)
	}
	d := w.Dots()
	left := func(row int) int {
		for x := range 100 {
			if d.Count(x, row, 1, pixel.LineHeight, pixel.Ink) > 0 {
				return x
			}
		}
		return -1
	}
	n := pixel.Measure("hi")
	if c, r := left(16), left(32); c < (100-n)/2 || c > (100-n)/2+2 || r < 100-n || r > 100-n+2 {
		t.Fatalf("centered ink at %d, right ink at %d, for width %d", c, r, n)
	}
}

func TestParagraphWrapsAgainInANewWidth(t *testing.T) {
	words := "one two three four five six seven eight nine ten"
	width, said := ui.NewSignal(200.0), ui.NewSignal("one")
	w := open(t, 600, 300, func() {
		ui.Box().Style(style.Width(width.Get)).Children(func() { text.Paragraph(said, text.ParagraphOptions{Gap: 2}) })
	})
	uitest.Set(w, said, words)
	for _, dips := range []float64{200, 90, 400} {
		uitest.Set(w, width, dips)
		lines := len(pixel.Wrap(words, int(dips)/2, 0))
		if _, _, wide, high := w.Box(words); wide != int(dips)/2 || high != lines*(pixel.LineHeight+2)-2 {
			t.Errorf("at %v DIPs the box is %d×%d for %d lines", dips, wide, high, lines)
		}
	}
}

func TestTypewriterGlyphs(t *testing.T) {
	s, done := ui.NewSignal("AAAA\nBBBB"), 0
	n := 4 * pixel.Measure("A")
	// Ten a second, from a clock on a tenth's edge.
	w := uitest.Open(t, 200, 100, uitest.Options{Now: time.Unix(1_000_000, 0)}, inBox(float32(2*(n+8)), func() {
		text.Typewriter(s, text.TypewriterOptions{CPS: 10, OnDone: func() { done++ }})
	}))
	to := func(d time.Duration) { w.Advance(time.Unix(1_000_000, 0).Add(d - 16*time.Millisecond).Sub(w.Now())) }
	ink := func(y int) int { return w.Dots().Count(0, y, n, pixel.LineHeight, pixel.Ink) }
	to(400 * time.Millisecond)
	if ink(0) == 0 || ink(pixel.LineHeight) != 0 || done != 0 {
		t.Fatalf("at 4 of 8 glyphs: line inks %d, %d, done %d", ink(0), ink(pixel.LineHeight), done)
	}
	to(700 * time.Millisecond)
	if ink(pixel.LineHeight) == 0 || done != 0 {
		t.Fatalf("at 7 of 8 glyphs: second line ink %d, done %d", ink(pixel.LineHeight), done)
	}
	to(800 * time.Millisecond)
	if done != 1 {
		t.Fatal("the eighth glyph did not finish the text")
	}
	// A box-wide line would push the mark out.
	uitest.Set(w, s, "AAAAA")
	w.Click("AAAAA")
	marks := func(x, wide int) int { return w.Dots().Count(x, 0, wide, 3*pixel.LineHeight, pixel.Accent) }
	if marks(0, n+8) == 0 {
		w.Advance(500 * time.Millisecond)
	}
	if marks(0, n+8) == 0 {
		t.Fatal("the done mark never showed")
	}
	if got := marks(n+8, 20); got != 0 {
		t.Fatalf("the done mark left the box: %d dots outside", got)
	}
}

func TestTypewriter(t *testing.T) {
	s, off, done := ui.NewSignal("ABCDEFGHIJ"), ui.NewSignal(false), 0
	w := open(t, 400, 200, func() {
		text.Typewriter(s, text.TypewriterOptions{CPS: 10, OnDone: func() { done++ }}).Disabled(off)
	})
	at(t, w, 500*time.Millisecond)
	if done != 0 {
		t.Fatal("half the time showed the whole text")
	}
	at(t, w, 1100*time.Millisecond)
	if done != 1 {
		t.Fatalf("after the whole time done fired %d times", done)
	}
	uitest.Set(w, s, "NEW LINE")
	w.Click("NEW LINE")
	if done != 2 {
		t.Fatal("a click did not complete a new line")
	}
	uitest.Set(w, s, "THIRD")
	w.Key(0, ui.KeyEnter)
	if done != 3 {
		t.Fatal("Enter did not complete the line")
	}
	off.Set(true)
	uitest.Set(w, s, "FOURTH")
	w.Click("FOURTH")
	if done != 3 {
		t.Fatal("a disabled typewriter completed on a click")
	}
	off.Set(false)
	uitest.Set(w, s, "FIFTH")
	w.SetReduceMotion(true)
	w.Frame()
	if done != 4 {
		t.Fatal("Reduce Motion did not show the whole line at once")
	}
	// Each new text ends once more.
	uitest.Set(w, s, "SIXTH")
	if done != 5 {
		t.Fatalf("under Reduce Motion done fired %d times, want 5", done)
	}
}

func TestTypewriterStaysDoneAcrossWraps(t *testing.T) {
	width, done := ui.NewSignal(80.0), 0
	w := open(t, 400, 200, func() {
		ui.Box().Style(style.Width(width.Get)).Children(func() {
			text.Typewriter("AAAA BBBB", text.TypewriterOptions{OnDone: func() { done++ }})
		})
		pixel.Text("AAAA BBBB", pixel.TextOptions{})
	})
	w.ClickAt(ui.Point{X: 10, Y: 10})
	if r := w.Find("AAAA BBBB"); done != 1 || r.H != 2*pixel.LineHeight*2 {
		t.Fatalf("narrow: done %d, box %v", done, r)
	}
	uitest.Set(w, width, 200)
	d := w.Dots()
	for y := range pixel.LineHeight {
		for x := range pixel.Measure("AAAA BBBB") {
			if d.At(x, y) != d.At(x, pixel.LineHeight+y) {
				t.Fatalf("after widening, dot %d,%d differs from the full text", x, y)
			}
		}
	}
	if done != 1 {
		t.Fatalf("done fired %d times", done)
	}
}

func TestMarqueeScrollsAndPauses(t *testing.T) {
	w := open(t, 400, 100, func() { text.Marquee("HELLO", text.MarqueeOptions{Width: 60}) })
	// last is the rightmost ink column inside the window.
	last := func() int {
		d := w.Dots()
		if d.Count(60, 0, 140, pixel.LineHeight, pixel.Ink) != 0 {
			t.Fatal("the marquee drew outside its window")
		}
		for x := 59; x >= 0; x-- {
			if d.Count(x, 0, 1, pixel.LineHeight, pixel.Ink) > 0 {
				return x
			}
		}
		return -1
	}
	// Steps come at 15 a second, a dot each.
	const late = time.Millisecond
	at(t, w, step+late)
	r0 := last()
	at(t, w, 11*step+late)
	r1 := last()
	w.MoveTo(ui.Point{X: 10, Y: 10})
	at(t, w, 21*step+late)
	r2 := last()
	w.MoveTo(ui.Point{X: 300, Y: 90})
	at(t, w, 26*step+late)
	if r3 := last(); r0 < 0 || r0-r1 != 10 || r2 != r1 || r1-r3 != 5 {
		t.Fatalf("ends at %d, %d (10 steps), %d (hovered), %d (5 more)", r0, r1, r2, r3)
	}
	w.SetReduceMotion(true)
	w.Advance(time.Second)
	rest := uitest.Open(t, 400, 100, uitest.Options{Reduce: true}, func() { text.Marquee("HELLO", text.MarqueeOptions{Width: 60}) })
	if !slices.Equal(w.Image().Pix, rest.Image().Pix) || last() != r0+1 {
		t.Fatal("under Reduce Motion the text is not shown at rest")
	}
}

func TestBlinkUnderReduceMotion(t *testing.T) {
	w := uitest.Open(t, 200, 100, uitest.Options{Now: time.Unix(1_000_000, 0)}, func() { text.BlinkText("ON", text.BlinkTextOptions{}) })
	ink := func() int { return w.Dots().Count(0, 0, 30, pixel.LineHeight, pixel.Ink) }
	if ink() == 0 {
		t.Fatal("step 0 hid the text")
	}
	w.Advance(500 * time.Millisecond)
	if ink() != 0 {
		t.Fatal("step 2 showed the text")
	}
	w.SetReduceMotion(true)
	w.Frame()
	if ink() == 0 {
		t.Fatal("Reduce Motion hid the text")
	}
}

func TestLinkOpens(t *testing.T) {
	url, off := ui.NewSignal("https://example.com/docs"), ui.NewSignal(false)
	clicks := 0
	var w *uitest.Window
	w = open(t, 300, 100, func() {
		text.Link("Docs", url, text.LinkOptions{OnClick: func() {
			// The page is asked for first.
			if clicks++; len(w.OpenedURLs()) != clicks {
				t.Errorf("click %d ran with %d pages asked for", clicks, len(w.OpenedURLs()))
			}
		}}).Disabled(off)
		text.Link("Plain", "https://example.com/plain", text.LinkOptions{})
	})
	w.Click("Docs")
	w.Key(0, ui.KeyEnter)
	if got := w.OpenedURLs(); clicks != 2 || len(got) != 2 || got[0] != "https://example.com/docs" {
		t.Fatalf("clicks %d, opened %q", clicks, got)
	}
	uitest.Set(w, url, "https://example.com/new")
	w.Click("Docs")
	w.Click("Plain")
	if got := w.OpenedURLs(); clicks != 3 || !slices.Equal(got[2:], []string{"https://example.com/new", "https://example.com/plain"}) {
		t.Fatalf("clicks %d, opened %q", clicks, got)
	}
	uitest.Set(w, off, true)
	w.Click("Docs")
	if clicks != 3 || len(w.OpenedURLs()) != 4 {
		t.Fatal("a disabled link opened")
	}
	x, y, wide, high := w.Box("Docs")
	if d := w.Dots(); d.Count(x, y, wide, high, pixel.Faint) == 0 || d.Count(x, y, wide, high, pixel.Info) != 0 {
		t.Fatal("a disabled link does not look it")
	}
}

func TestLinkUnderAVeilKeepsItsLook(t *testing.T) {
	w := open(t, 300, 100, func() { text.Link("Docs", "https://example.com/docs", text.LinkOptions{}) })
	before := slices.Clone(w.Image().Pix)
	uitest.Set(w, w.Inert, true)
	w.Click("Docs")
	if !slices.Equal(before, w.Image().Pix) || len(w.OpenedURLs()) != 0 {
		t.Fatalf("under a veil the link changed or opened %q", w.OpenedURLs())
	}
}

func TestSevenSegmentLightsSegments(t *testing.T) {
	d := open(t, 200, 100, func() { text.SevenSegment("1", text.SevenSegmentOptions{}) }).Dots()
	if d.Count(6, 1, 1, 4, pixel.Bad) != 4 || d.Count(6, 6, 1, 4, pixel.Bad) != 4 {
		t.Fatal("1 did not light b and c")
	}
	if d.Count(1, 0, 5, 1, pixel.Bad) != 0 || d.Count(1, 0, 5, 1, pixel.Faint) == 0 {
		t.Fatal("1 lit a, or left no ghost")
	}
}

func TestScrambleSettles(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		s := ui.NewSignal("AB")
		w := uitest.Open(t, 300, 100, uitest.Options{Now: start, Reduce: reduce}, func() {
			ui.Column().Children(func() {
				text.ScrambleText(s, text.ScrambleTextOptions{})
				pixel.Text(s, pixel.TextOptions{})
			})
		})
		same := func() bool { return alike(w, 0, pixel.LineHeight, pixel.Measure(s.Peek()), pixel.LineHeight) }
		if same() != reduce {
			t.Fatalf("Reduce Motion %v: settled at first %v", reduce, same())
		}
		at(t, w, 6*step)
		if !same() {
			t.Fatalf("Reduce Motion %v: after 6 steps the text had not settled", reduce)
		}
		if uitest.Set(w, s, "CD"); same() != reduce {
			t.Fatalf("Reduce Motion %v: a new text settled at once %v", reduce, same())
		}
		at(t, w, 12*step)
		if !same() {
			t.Fatalf("Reduce Motion %v: the new text had not settled", reduce)
		}
	}
}

// alike compares two rows of dots, high dots each.
func alike(w *uitest.Window, y0, y1, wide, high int) bool {
	d := w.Dots()
	for y := range high {
		for x := range wide {
			if d.At(x, y0+y) != d.At(x, y1+y) {
				return false
			}
		}
	}
	return true
}

func TestKbdOutlineRainbow(t *testing.T) {
	down := ui.NewSignal(true)
	w := uitest.Open(t, 400, 200, uitest.Options{Now: time.Unix(1_000_000, 0)}, func() {
		ui.Column().Style(style.Align(style.Start)).Children(func() {
			ui.Row().Children(func() {
				text.Kbd("A", text.KbdOptions{})
				text.Kbd("B", text.KbdOptions{Pressed: down.Get})
			})
			text.OutlineText("I", text.OutlineTextOptions{})
			text.RainbowText("AB", text.RainbowTextOptions{})
		})
	})
	d := w.Dots()
	ax, _, _, _ := w.Box("A")
	bx, _, _, _ := w.Box("B")
	if d.At(ax+4, 0) != pixel.Edge || d.At(bx+4, 0) == pixel.Edge {
		t.Fatal("the pressed key did not sink")
	}
	uitest.Set(w, down, false)
	if w.Dots().At(bx+4, 0) != pixel.Edge {
		t.Fatal("the released key did not rise")
	}
	ox, oy, wide, high := w.Box("I")
	for y := range high {
		for x := range wide {
			if d.At(ox+x, oy+y) != pixel.Lit {
				continue
			}
			for _, by := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				if n := d.At(ox+x+by[0], oy+y+by[1]); n != pixel.Lit && n != pixel.Edge {
					t.Fatalf("outline gap beside %d,%d", x, y)
				}
			}
		}
	}
	x, y, _, _ := w.Box("AB")
	a := pixel.Measure("A")
	banded := func(when string) {
		d := w.Dots()
		if d.Count(x, y, a, pixel.LineHeight, pixel.Bad) == 0 || d.Count(x+a, y, pixel.Measure("B"), pixel.LineHeight, pixel.Warn) == 0 {
			t.Errorf("%s: rainbow did not give A Bad and B Warn", when)
		}
	}
	banded("at the clock's start")
	w.Advance(time.Second / 8)
	if n := w.Dots().Count(x, y, a, pixel.LineHeight, pixel.Warn); n == 0 {
		t.Error("a step later A did not take the next slot")
	}
	w.SetReduceMotion(true)
	w.Frame()
	banded("under Reduce Motion")
}
