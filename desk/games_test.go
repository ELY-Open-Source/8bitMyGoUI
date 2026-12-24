package desk_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestMinesweeperFirstClickIsSafe(t *testing.T) {
	won := 0
	tt := view(t, 600, 500, newWorld(), func() {
		// Seven mines fill all but the click's 3×3: it wins.
		desk.Minesweeper("Mines", desk.MinesweeperOptions{Cols: 4, Rows: 4, Mines: 7, Seed: 3, OnEnd: func(w bool) {
			if w {
				won++
			}
		}})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if won != 1 {
		t.Fatalf("won %d times: %q", won, tt.Texts())
	}
	find(t, tt, "STAGE CLEAR!")
}

func TestMinesweeperFlagsTimesAndResets(t *testing.T) {
	wd := newWorld()
	off := ui.NewSignal(false)
	tt := view(t, 600, 500, wd, func() {
		desk.Minesweeper("Mines", desk.MinesweeperOptions{Mines: 3, Seed: 5}).Disabled(off)
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyF)
	find(t, tt, "002")
	r := find(t, tt, "MINEFIELD")
	// The flag flies in Bad on the first cell.
	if fx, fy, _, _ := dots(r); count(tt.Image(), fx, fy, 16, 16, pixel.Bad) == 0 {
		t.Fatal("no Bad flag on the first cell")
	}
	tt.RightClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H - 4})
	find(t, tt, "001")
	// A flag lifts again; the first open starts the clock.
	tt.Key(0, ui.KeyF)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	later(tt, 5*time.Second)
	find(t, tt, "005")
	click(t, tt, "NEW GAME")
	find(t, tt, "003")
	find(t, tt, "000")
	set(tt, off, true)
	tt.Key(0, ui.KeyF)
	find(t, tt, "003")
}

func TestSnakeRunsCrashesAndContinues(t *testing.T) {
	wd := newWorld()
	over, score := 0, -1
	tt := view(t, 400, 300, wd, func() {
		desk.Snake("Snake", desk.SnakeOptions{Cols: 6, Rows: 4, Seed: 9,
			OnStart: func() { score = 0 }, OnScore: func(n int) { score = n }, OnOver: func(int) { over++ }})
	})
	x, y, w, h := dots(find(t, tt, "Snake"))
	frozen := append([]byte(nil), tt.Image().Pix...)
	later(tt, time.Second)
	if string(frozen) != string(tt.Image().Pix) {
		t.Fatal("it moved before it started")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	// A turn back on its neck is ignored; it lives.
	tt.Key(0, ui.KeyLeft)
	later(tt, 150*time.Millisecond)
	if over != 0 {
		t.Fatal("turning back on itself crashed it")
	}
	// Heading right from the fourth column, the wall comes fast.
	later(tt, time.Second)
	if over != 1 || count(tt.Image(), x, y+16, w, h-16, pixel.Good) > 0 {
		t.Fatalf("over %d times, or the body is still Good", over)
	}
	later(tt, time.Second)
	tt.Key(0, ui.KeyEnter)
	if over != 1 || score != 0 || count(tt.Image(), x, y+16, w, h-16, pixel.Good) == 0 {
		t.Fatalf("after CONTINUE: over %d, score %d", over, score)
	}
}

func TestSnakePausesWithoutFocus(t *testing.T) {
	wd := newWorld()
	tt := view(t, 400, 300, wd, func() {
		desk.Snake("Snake", desk.SnakeOptions{Seed: 9})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.SetFocused(false)
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	later(tt, time.Second)
	if string(before) != string(tt.Image().Pix) {
		t.Fatal("it ran on without the keyboard")
	}
}

func TestDiskDefragSortsWhileRunning(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		running, done := ui.NewSignal(false), 0
		tt := view(t, 600, 300, wd, func() {
			desk.DiskDefrag("Disk", running, desk.DiskDefragOptions{Blocks: 64, Seed: 4, OnDone: func() { done++ }})
		})
		x, y, w, _ := dots(find(t, tt, "Disk"))
		// Inside the frame, Lit is a fragment or a read.
		frag := func() int { return count(tt.Image(), x+2, y+2, w-4, 12, pixel.Lit) }
		start := frag()
		later(tt, 10*time.Second)
		if frag() != start || done != 0 {
			t.Fatalf("reduce %v: it sorted while stopped", reduce)
		}
		// A loader keeps time, so Reduce Motion runs it too.
		set(tt, running, true)
		for range 20 {
			later(tt, time.Second)
		}
		if done != 1 || frag() != 0 || start == 0 {
			t.Fatalf("reduce %v: done %d, %d fragmented dots of %d", reduce, done, frag(), start)
		}
	}
}
