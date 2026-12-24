package display_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// slots are the dots of label's box, row by row.
func slots(w *uitest.Window, label string) []pixel.Slot {
	x, y, wide, high := w.Box(label)
	d := w.Dots()
	var out []pixel.Slot
	for j := range high {
		for i := range wide {
			out = append(out, d.At(x+i, y+j))
		}
	}
	return out
}

func middle(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// focused asks for label's own focus, not its parent's.
func focused(t *testing.T, w *uitest.Window, label string) bool {
	t.Helper()
	a, ok := w.AccessNamed(label)
	if !ok {
		t.Fatalf("no %q to read", label)
	}
	return a.Focused
}

func boards(names ...string) []display.Board {
	var out []display.Board
	for _, n := range names {
		out = append(out, display.Board{ID: "to-" + n, Label: n})
	}
	return out
}

// padded leaves room for the focus mark, and stretches nothing.
func padded(build func()) func() {
	return func() { ui.Row().Style(s.Padding(40), s.Gap(40), s.Align(s.Start)).Children(build) }
}

func TestIconLabels(t *testing.T) {
	w := uitest.Open(t, 200, 100, uitest.Options{}, func() {
		display.Icon(icon.Heart, display.IconOptions{Scale: 3, Label: "heart"})
		display.Icon(icon.Star, display.IconOptions{})
	})
	if r := w.Find("heart"); r.W != float32(icon.Heart.W*3*2) {
		t.Fatalf("icon box %v", r)
	}
	if a, _ := w.AccessNamed("heart"); a.Role != ui.RoleImage {
		t.Errorf("a named icon reads as role %v", a.Role)
	}
	if len(w.Texts()) != 1 {
		t.Fatalf("an unlabeled icon reached assistive technology: %q", w.Texts())
	}
}

func TestAnEmptyNameHidesTheImage(t *testing.T) {
	name := ui.NewSignal("Aria")
	w := uitest.Open(t, 200, 100, uitest.Options{}, func() { display.Avatar(name, display.AvatarOptions{}) })
	images := func() (n int) {
		for _, a := range w.AccessAll() {
			if a.Role == ui.RoleImage {
				n++
			}
		}
		return n
	}
	if images() != 1 {
		t.Fatalf("a named avatar reads as %d images", images())
	}
	uitest.Set(w, name, "")
	if images() != 0 || len(w.Texts()) != 0 {
		t.Errorf("without a name it reads as %d images, %q", images(), w.Texts())
	}
	uitest.Set(w, name, "Brom")
	if a, _ := w.AccessNamed("Brom"); a.Role != ui.RoleImage {
		t.Errorf("named again, it reads as role %v", a.Role)
	}
}

func TestSpritePlaysAndMirrors(t *testing.T) {
	sp := pixel.MustSprite("r.\n..\n\n.r\n..")
	w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
		display.Sprite(sp, display.SpriteOptions{FPS: 4, Label: "s"})
		display.Sprite(sp, display.SpriteOptions{Mirror: true, Label: "m"})
	})
	f0, m := slots(w, "s"), slots(w, "m")
	if f0[0] != pixel.Bad || m[1] != pixel.Bad {
		t.Fatalf("frame 0 %v, mirrored %v", f0, m)
	}
	w.Advance(time.Second / 4)
	if slots(w, "s")[1] != pixel.Bad {
		t.Fatal("the sprite did not play its second frame")
	}
	if slots(w, "m")[1] != pixel.Bad {
		t.Fatal("a sprite without FPS played")
	}
	w.SetReduceMotion(true)
	w.Frame()
	if slots(w, "s")[0] != pixel.Bad {
		t.Fatal("Reduce Motion did not hold the first frame")
	}
}

func gray(v uint8) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = v
	}
	return img
}

func TestPictureRecolors(t *testing.T) {
	w := uitest.Open(t, 100, 100, uitest.Options{}, func() {
		display.Picture(pixel.Fixed[image.Image](gray(200)), display.PictureOptions{Label: "pic"})
	})
	day := slots(w, "pic")
	uitest.Set(w, w.Palette, pixel.WinterNight)
	night := slots(w, "pic")
	// Quantized afresh, a gray lands on other slots at night.
	if slices.Equal(day, night) {
		t.Fatalf("the picture kept its day slots at night: %v", night[:4])
	}
}

// listImage holds a slice, so its values do not compare.
type listImage struct{ px []color.RGBA }

func (l listImage) ColorModel() color.Model { return color.RGBAModel }
func (l listImage) Bounds() image.Rectangle { return image.Rect(0, 0, 4, 4) }
func (l listImage) At(x, y int) color.Color { return l.px[y*4+x] }

func TestPictureFollowsEditsAndAnyImage(t *testing.T) {
	img := gray(0)
	list := listImage{make([]color.RGBA, 16)}
	for i := range list.px {
		list.px[i] = color.RGBA{0, 0, 0, 255}
	}
	shown := ui.NewSignalFunc[image.Image](img, nil)
	w := uitest.Open(t, 200, 100, uitest.Options{}, func() {
		display.Picture(shown.Get, display.PictureOptions{Label: "rgba"})
		display.Picture(pixel.Fixed[image.Image](list), display.PictureOptions{Label: "list"})
	})
	before := slots(w, "rgba")
	copy(img.Pix, gray(255).Pix)
	uitest.Set[image.Image](w, shown, img)
	if slices.Equal(before, slots(w, "rgba")) {
		t.Fatal("an image edited in place and set again did not redraw")
	}
	if got := slots(w, "list"); got[0] != pixel.Ink {
		t.Fatalf("a black list image drew %v", got[0])
	}
	uitest.Set[image.Image](w, shown, list)
	if _, _, wide, high := w.Box("rgba"); wide != 4 || high != 4 {
		t.Fatalf("a 4×4 image took %d×%d dots", wide, high)
	}
}

func TestBadgeAndTrophyTakeAnyText(t *testing.T) {
	w := uitest.Open(t, 400, 200, uitest.Options{}, func() {
		ui.Row().Children(func() {
			display.Badge(pixel.Fixed(0), display.BadgeOptions{Text: "新"})
			display.Badge(pixel.Fixed(7), display.BadgeOptions{})
			display.Trophy("冠军 É", display.TrophyOptions{})
		})
	})
	if cjk, digit := w.Find("新"), w.Find("7"); cjk.H <= digit.H {
		t.Fatalf("the CJK badge %v is no taller than the micro one %v", cjk, digit)
	}
	if !slices.Contains(slots(w, "新"), pixel.AccentInk) {
		t.Fatal("the CJK badge drew no text")
	}
	// The cup has no Ink; only the plaque's words do.
	if !slices.Contains(slots(w, "冠军 É"), pixel.Ink) {
		t.Fatal("the trophy plaque drew no text")
	}
}

func TestSignpostIsOneTabStop(t *testing.T) {
	w := uitest.Open(t, 300, 300, uitest.Options{}, func() {
		display.Signpost(boards("Town", "Cave", "Shop"), display.SignpostOptions{})
		ui.ButtonBase().Label("after").Style(s.Size(20))
	})
	w.Key(0, ui.KeyTab)
	if !focused(t, w, "Town") {
		t.Fatal("Tab did not enter at the first board")
	}
	w.Key(0, ui.KeyDown)
	if !focused(t, w, "Cave") {
		t.Fatal("Down did not move to the next board")
	}
	w.Key(0, ui.KeyTab)
	if !focused(t, w, "after") {
		t.Fatal("Tab did not leave the signpost")
	}
}

func TestBadgeTagStatus(t *testing.T) {
	removed, disabled := 0, ui.NewSignal(false)
	view := func() {
		display.Badge(pixel.Fixed(128), display.BadgeOptions{})
		display.Badge(pixel.Fixed(5), display.BadgeOptions{Text: "NEW"})
		display.Tag("fire", display.TagOptions{Removable: true, OnRemove: func() { removed++ }}).Disabled(disabled)
		display.StatusDot(pixel.Fixed(display.Online), display.StatusDotOptions{Live: true})
	}
	w := uitest.Open(t, 400, 200, uitest.Options{}, view)
	w.Find("99+")
	w.Find("NEW")
	good := func() bool { return slices.Contains(slots(w, "ONLINE"), pixel.Good) }
	if !good() {
		t.Fatal("step 0 hid the online light")
	}
	w.Advance(500 * time.Millisecond)
	if good() {
		t.Fatal("a live online dot did not blink")
	}
	w.SetReduceMotion(true)
	w.Frame()
	if !good() {
		t.Fatal("Reduce Motion left the light off")
	}
	w.Click("REMOVE fire")
	if removed != 1 {
		t.Fatalf("one click removed %d times", removed)
	}
	uitest.Set(w, disabled, true)
	w.Click("REMOVE fire")
	if removed != 1 {
		t.Fatal("a disabled tag was removed")
	}
	uitest.Open(t, 400, 200, uitest.Options{Locale: pixel.Zh}, view).Find("在线")
}

func TestTagRemovesByKeysAndRests(t *testing.T) {
	removed, disabled := 0, ui.NewSignal(false)
	w := uitest.Open(t, 400, 200, uitest.Options{}, padded(func() {
		display.Tag("fire", display.TagOptions{Icon: icon.Sparkle, Removable: true, OnRemove: func() { removed++ }}).Disabled(disabled)
		display.Tag("plain", display.TagOptions{})
		display.Tag("mute", display.TagOptions{Removable: true})
	}))
	if w.Shows("REMOVE plain") {
		t.Error("a tag that is not removable has a remove box")
	}
	// Nobody listens, and nothing breaks.
	w.Click("REMOVE mute")
	w.Focus("REMOVE fire")
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeySpace)
	if removed != 2 {
		t.Errorf("Enter and Space removed %d times", removed)
	}
	x, y, wide, _ := w.Box("fire")
	edge := func() int { return w.Dots().Count(x+1, y, wide-2, 1, pixel.Edge) }
	if got := edge(); got != wide-2 {
		t.Fatalf("at rest the top edge has %d of %d dots", got, wide-2)
	}
	uitest.Set(w, w.Inert, true)
	w.ClickAt(middle(w.Find("REMOVE fire")))
	if got := edge(); got != wide-2 || removed != 2 {
		t.Errorf("veiled: %d of %d edge dots, removed %d times", got, wide-2, removed)
	}
	uitest.Set(w, w.Inert, false)
	if !focused(t, w, "REMOVE fire") {
		t.Error("the focus did not come back after the veil")
	}
	uitest.Set(w, disabled, true)
	if got := edge(); got < (wide-2)/2 || got > (wide-1)/2 {
		t.Errorf("disabled, the top edge has %d of %d dots", got, wide-2)
	}
	w.Dots().Keep()
}

func TestSignpostBoards(t *testing.T) {
	var clicked []string
	disabled := ui.NewSignal(false)
	w := uitest.Open(t, 300, 300, uitest.Options{}, padded(func() {
		display.Signpost(boards("Town", "Cave", "Shop"), display.SignpostOptions{
			OnClick: func(id string) { clicked = append(clicked, id) },
		}).Disabled(disabled)
	}))
	w.Click("Cave")
	w.Key(0, ui.KeyDown)
	w.Key(0, ui.KeyEnter)
	if want := []string{"to-Cave", "to-Shop"}; !slices.Equal(clicked, want) {
		t.Fatalf("clicked %q, want %q", clicked, want)
	}
	// Boards point right, left, right: a tip is one dot.
	d := w.Dots()
	for label, left := range map[string]bool{"Town": false, "Cave": true, "Shop": false} {
		x, y, wide, high := w.Box(label)
		tip, end := x+wide-1, x
		if left {
			tip, end = end, tip
		}
		if d.At(tip, y+(high-1)/2) != pixel.Edge || d.At(end, y+1) != pixel.Edge || d.At(tip, y+1) == pixel.Edge {
			t.Errorf("%s does not point the right way", label)
		}
	}
	rest := slots(w, "Town")
	uitest.Set(w, w.Inert, true)
	w.ClickAt(middle(w.Find("Shop")))
	if !slices.Equal(slots(w, "Town"), rest) {
		t.Error("a veil changed a board's look")
	}
	uitest.Set(w, w.Inert, false)
	if !focused(t, w, "Shop") {
		t.Error("the focus did not come back after the veil")
	}
	uitest.Set(w, disabled, true)
	w.Click("Shop")
	if len(clicked) != 2 {
		t.Fatalf("a board that was off clicked: %q", clicked)
	}
	if slices.Equal(slots(w, "Town"), rest) {
		t.Error("a disabled board looks as at rest")
	}
	for n, want := range map[int]string{0: "display: Signpost needs 1–3 boards, got 0", 4: "display: Signpost needs 1–3 boards, got 4"} {
		uitest.MustPanic(t, want, func() {
			uitest.Open(t, 100, 100, uitest.Options{}, func() { display.Signpost(make([]display.Board, n), display.SignpostOptions{}) })
		})
	}
	uitest.MustPanic(t, "pixel: For duplicate key a (keys must be unique)", func() {
		uitest.Open(t, 100, 100, uitest.Options{}, func() {
			display.Signpost([]display.Board{{ID: "a", Label: "A"}, {ID: "a", Label: "B"}}, display.SignpostOptions{})
		})
	})
}

func TestSignpostSinksUnderAPress(t *testing.T) {
	w := uitest.Open(t, 300, 300, uitest.Options{}, padded(func() {
		display.Signpost(boards("Town"), display.SignpostOptions{})
	}))
	x, y, wide, high := w.Box("Town")
	lit := func() int { return w.Dots().Count(x, y, wide, high, pixel.Lit) }
	top := func() int { return w.Dots().Count(x+1, y, wide/2, 1, pixel.Edge) }
	if lit() != 0 || top() != wide/2 {
		t.Fatalf("at rest %d Lit dots, %d of %d on the top edge", lit(), top(), wide/2)
	}
	p := middle(w.Find("Town"))
	w.MoveTo(p)
	if lit() == 0 {
		t.Error("a hovered board does not light up")
	}
	w.Press(p, 0)
	if top() == wide/2 {
		t.Error("a pressed board does not sink")
	}
	w.Release(p)
	w.Dots().Keep()
}

func TestQRCodeQuietZoneAndFinder(t *testing.T) {
	w := uitest.Open(t, 400, 400, uitest.Options{}, func() { display.QRCode("HELLO", display.QRCodeOptions{Scale: 1}) })
	sl := slots(w, "HELLO")
	_, _, n, _ := w.Box("HELLO")
	if n != 21+8 {
		t.Fatalf("version 1 code with quiet zone is %d modules, want 29", n)
	}
	at := func(x, y int) pixel.Slot { return sl[y*n+x] }
	for i := range 4 {
		if at(i, i) != pixel.AccentInk || at(n-1-i, i) != pixel.AccentInk {
			t.Fatal("the quiet zone is not light")
		}
	}
	for i := range 7 {
		if at(4+i, 4) != pixel.Ink || at(4, 4+i) != pixel.Ink || at(4+i, 10) != pixel.Ink {
			t.Fatal("the top-left finder is not a dark ring")
		}
	}
	if at(5, 5) != pixel.AccentInk || at(7, 7) != pixel.Ink {
		t.Fatal("the finder's gap or center is wrong")
	}
}

func TestBubbleTailMovesContent(t *testing.T) {
	side := ui.NewSignal(display.Bottom)
	w := uitest.Open(t, 300, 200, uitest.Options{}, func() {
		display.Bubble(display.BubbleOptions{Tail: side.Get}, func() { pixel.Text("HI", pixel.TextOptions{}) })
	})
	below := w.Find("HI")
	uitest.Set(w, side, display.Top)
	if above := w.Find("HI"); above.Y != below.Y+5*2 {
		t.Fatalf("a top tail put the text at %v, bottom at %v", above.Y, below.Y)
	}
	uitest.Set(w, side, display.Left)
	if left := w.Find("HI"); left.X != below.X+5*2 {
		t.Fatalf("a left tail put the text at %v", left.X)
	}
}

func TestOnlyALegendaryFrameGlints(t *testing.T) {
	const wide, high = 40, 30
	// lit are the edge's Lit dots beyond the 2×2 corners.
	lit := func(w *uitest.Window) (out []int) {
		d := w.Dots()
		for i := 2; i < wide-2; i++ {
			for n, y := range []int{0, high - 1} {
				if d.At(i, y) == pixel.Lit {
					out = append(out, 1000*n+i)
				}
			}
		}
		for i := 2; i < high-2; i++ {
			for n, x := range []int{0, wide - 1} {
				if d.At(x, i) == pixel.Lit {
					out = append(out, 1000*(n+2)+i)
				}
			}
		}
		return out
	}
	open := func(r display.Rarity) *uitest.Window {
		return uitest.Open(t, 100, 80, uitest.Options{}, func() {
			ui.Row().Style(s.Align(s.Start)).Children(func() {
				display.RarityFrame(r, display.RarityFrameOptions{}, nil).Style(s.Size(2*wide, 2*high))
			})
		})
	}
	legend, epic := open(display.Legendary), open(display.Epic)
	seen := map[string]bool{}
	for range 5 {
		at := lit(legend)
		if len(at) == 0 {
			t.Error("a legendary frame has no glint")
		}
		seen[fmt.Sprint(at)] = true
		if at := lit(epic); len(at) != 0 {
			t.Errorf("an epic frame glints at %v", at)
		}
		legend.Advance(100 * time.Millisecond)
		epic.Advance(100 * time.Millisecond)
	}
	if len(seen) != 5 {
		t.Errorf("the glint stood in %d places in 5 steps", len(seen))
	}
}
