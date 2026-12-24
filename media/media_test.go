package media_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// world is the settings a test view runs under.
type world struct {
	reduce bool
	pal    *pixel.Palette
}

func newWorld() *world { return &world{pal: pixel.SpringDay} }

// view builds on the Tester's clock, two pixels a dot.
func view(t *testing.T, w, h float32, wd *world, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, uitest.Options{Palette: wd.pal, Reduce: wd.reduce}, build)
}

// later waits, then builds a frame.
func later(tt *uitest.Window, d time.Duration) {
	tt.Advance(d)
	tt.Frame()
}

func press(tt *uitest.Window, x, y float32)          { tt.Tester.Press(ui.Point{X: x, Y: y}, 0) }
func release(tt *uitest.Window, x, y float32)        { tt.Tester.Release(ui.Point{X: x, Y: y}) }
func move(tt *uitest.Window, x, y float32)           { tt.MoveTo(ui.Point{X: x, Y: y}) }
func pressAt(tt *uitest.Window) func(x, y float32)   { return func(x, y float32) { press(tt, x, y) } }
func releaseAt(tt *uitest.Window) func(x, y float32) { return func(x, y float32) { release(tt, x, y) } }
func moveAt(tt *uitest.Window) func(x, y float32)    { return func(x, y float32) { move(tt, x, y) } }

// none is a color outside the palette.
const none pixel.Slot = 255

// at is the slot at dot x, y, or none.
func at(img *image.RGBA, pal *pixel.Palette, x, y int) pixel.Slot {
	c := img.RGBAAt(2*x, 2*y)
	for s, want := range pal.Colors {
		if c.R == want.R && c.G == want.G && c.B == want.B {
			return pixel.Slot(s)
		}
	}
	return none
}

// count is how many dots in a box hold s.
func count(img *image.RGBA, pal *pixel.Palette, x, y, w, h int, s pixel.Slot) int {
	n := 0
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if at(img, pal, i, j) == s {
				n++
			}
		}
	}
	return n
}

// dots is a found box in dots.
func dots(r ui.Rect) (x, y, w, h int) {
	return int(r.X / 2), int(r.Y / 2), int(r.W / 2), int(r.H / 2)
}

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

func TestTransportPlaysStopsAndSkips(t *testing.T) {
	wd := newWorld()
	playing := ui.NewSignal(false)
	var changed, stopped, prev, next int
	tt := view(t, 400, 100, wd, func() {
		media.Transport("Deck", playing, media.TransportOptions{
			OnStop: func() { stopped++ }, OnPrevious: func() { prev++ }, OnNext: func() { next++ },
		}).OnChange(func() { changed++ })
	})
	// ▶ has 50 ink dots; ❚❚ has 60.
	ink := func() int {
		x, y, w, h := dots(tt.Find("PLAY"))
		return count(tt.Image(), wd.pal, x, y, w, h, pixel.Ink)
	}
	if n := ink(); n != 50 {
		t.Fatalf("stopped, PLAY shows %d ink dots, want ▶'s 50", n)
	}
	tt.Click("PLAY")
	if !playing.Peek() || changed != 1 || ink() != 60 {
		t.Fatalf("PLAY: playing %v, %d changes, %d ink dots", playing.Peek(), changed, ink())
	}
	tt.Click("STOP")
	if playing.Peek() || stopped != 1 || changed != 2 {
		t.Fatalf("STOP: playing %v, %d stops, %d changes", playing.Peek(), stopped, changed)
	}
	tt.Click("STOP")
	if stopped != 2 || changed != 2 {
		t.Fatalf("STOP while stopped: %d stops, %d changes; nothing changed", stopped, changed)
	}
	tt.Click("PREVIOUS")
	if prev != 1 || next != 0 || changed != 2 {
		t.Fatalf("PREVIOUS: %d %d %d", prev, next, changed)
	}
	tt.Click("NEXT")
	if prev != 1 || next != 1 || changed != 2 {
		t.Fatalf("NEXT: %d %d %d", prev, next, changed)
	}
	uitest.Set(tt, playing, true)
	if ink() != 60 || changed != 2 {
		t.Fatalf("set from outside: %d ink dots, %d changes", ink(), changed)
	}
}

func TestScrubberSeeksByPressAndKeys(t *testing.T) {
	wd := newWorld()
	total := 192 * time.Second
	pos, length := ui.NewSignal(72*time.Second), ui.NewSignal(total)
	changed := 0
	tt := view(t, 400, 100, wd, func() {
		media.Scrubber("Seek", pos, length.Get, media.ScrubberOptions{Width: 96}).OnChange(func() { changed++ })
	})
	tt.Find("1:12")
	tt.Find("3:12")
	r := tt.Find("Seek")
	press(tt, r.X+r.W/2, r.Y+r.H/2)
	release(tt, r.X+r.W/2, r.Y+r.H/2)
	if changed != 1 || pos.Peek() != total/2 || !tt.HasText("1:36") {
		t.Fatalf("pressing the middle: %d changes, at %v; want %v", changed, pos.Peek(), total/2)
	}
	tt.Key(0, ui.KeyHome)
	if pos.Peek() != 0 || !tt.HasText("0:00") {
		t.Fatalf("Home: at %v, %q", pos.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if pos.Peek() != 9600*time.Millisecond {
		t.Fatalf("Right steps a twentieth of 3:12, 9.6 s: %v", pos.Peek())
	}
	changed = 0
	uitest.Set(tt, pos, time.Minute)
	if !tt.HasText("1:00") || changed != 0 {
		t.Fatalf("set from outside: %q, %d changes", tt.Texts(), changed)
	}
	// A new total remakes the slider, the focus kept.
	uitest.Set(tt, length, 100*time.Second)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if pos.Peek() != 100*time.Second || !tt.HasText("1:40") {
		t.Fatalf("End on the new total: at %v, %q", pos.Peek(), tt.Texts())
	}
	mustPanic(t, "a place past the end", func() {
		view(t, 400, 100, newWorld(), func() {
			media.Scrubber("Seek", ui.NewSignal(total+time.Second), pixel.Fixed(total), media.ScrubberOptions{})
		})
	})
}

func TestVolumeStepsMutesAndLights(t *testing.T) {
	wd := newWorld()
	level, muted := ui.NewSignal(5), ui.NewSignal(false)
	changed := 0
	tt := view(t, 400, 100, wd, func() {
		media.Volume("Volume", level, muted, media.VolumeOptions{}).OnChange(func() { changed++ })
	})
	bars := func() []pixel.Slot {
		img := tt.Image()
		x, y, _, h := dots(tt.Find("Volume"))
		var out []pixel.Slot
		for i := range 8 {
			out = append(out, at(img, wd.pal, x+4*i+1, y+h-2))
		}
		return out
	}
	want := []pixel.Slot{pixel.Good, pixel.Good, pixel.Good, pixel.Good, pixel.Good, pixel.Well, pixel.Well, pixel.Well}
	if got := bars(); !slices.Equal(got, want) {
		t.Fatalf("level 5 lights %v, want %v", got, want)
	}
	r := tt.Find("Volume")
	press(tt, r.X+r.W-1, r.Y+r.H/2)
	release(tt, r.X+r.W-1, r.Y+r.H/2)
	if level.Peek() != 8 || changed != 1 {
		t.Fatalf("pressing the top bar: level %d, %d changes", level.Peek(), changed)
	}
	if got := bars(); got[5] != pixel.Good || got[6] != pixel.Warn || got[7] != pixel.Warn {
		t.Fatalf("the loud quarter is Warn: %v", got)
	}
	tt.Key(0, ui.KeyLeft)
	if level.Peek() != 7 {
		t.Fatalf("Left: level %d, want 7", level.Peek())
	}
	changed = 0
	tt.Click("MUTE")
	if !muted.Peek() || changed != 1 || bars()[0] != pixel.Faint {
		t.Fatalf("MUTE: muted %v, %d changes, bars %v", muted.Peek(), changed, bars())
	}
	uitest.Set(tt, muted, false)
	uitest.Set(tt, level, 2)
	if got := bars(); got[1] != pixel.Good || got[2] != pixel.Well || changed != 1 {
		t.Fatalf("set from outside: %v, %d changes", got, changed)
	}
	mustPanic(t, "level above the bars", func() {
		view(t, 400, 100, newWorld(), func() {
			media.Volume("Volume", ui.NewSignal(9), ui.NewSignal(false), media.VolumeOptions{})
		})
	})
}

func gainSignal(v ...float64) *ui.Signal[[]float64] {
	return ui.NewSignalFunc(v, slices.Equal[[]float64])
}

func opts(ids ...string) []input.Option {
	var out []input.Option
	for _, id := range ids {
		out = append(out, input.Option{ID: id, Label: id})
	}
	return out
}

func TestEqualizerReportsTheBand(t *testing.T) {
	wd := newWorld()
	gains := gainSignal(0, 0, 0)
	band, changed := "", 0
	tt := view(t, 400, 200, wd, func() {
		media.Equalizer("EQ", opts("BASS", "MID", "HIGH"), gains, media.EqualizerOptions{OnBand: func(id string) { band = id }}).OnChange(func() { changed++ })
	})
	tt.Click("MID")
	tt.Key(0, ui.KeyUp)
	g := gains.Peek()
	if band != "MID" || changed == 0 || g[1] <= 1 || g[0] != 0 || g[2] != 0 {
		t.Fatalf("Up on MID: band %q, %d changes, gains %v", band, changed, g)
	}
	n := changed
	x, y, w, h := dots(tt.Find("MID"))
	before := tt.Image()
	uitest.Set(tt, gains, []float64{0, -12, 0})
	after := tt.Image()
	same := true
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			same = same && at(before, wd.pal, i, j) == at(after, wd.pal, i, j)
		}
	}
	if same || changed != n {
		t.Fatalf("set from outside: same look %v, %d changes", same, changed-n)
	}
	mustPanic(t, "gain past 12 dB", func() {
		view(t, 400, 200, newWorld(), func() {
			media.Equalizer("EQ", opts("A"), gainSignal(13), media.EqualizerOptions{})
		})
	})
	mustPanic(t, "bands without gains", func() {
		view(t, 400, 200, newWorld(), func() {
			media.Equalizer("EQ", opts("A", "B"), gainSignal(0), media.EqualizerOptions{})
		})
	})
}

var songs = []media.Track{
	{ID: "one", Title: "One", Artist: "Ann", Length: 61 * time.Second},
	{ID: "two", Title: "Two", Artist: "Bob", Length: 3723 * time.Second},
	{ID: "six", Title: "Six", Artist: "Cy", Length: 9 * time.Second},
}

func TestPlaylistMarksPlayingAndSubmits(t *testing.T) {
	wd := newWorld()
	sel, playing := ui.NewSignal("one"), ui.NewSignal("six")
	changed, submitted := 0, ""
	tt := view(t, 500, 300, wd, func() {
		media.Playlist("List", songs, playing.Get, sel, media.PlaylistOptions{OnSubmit: func(s media.Track) { submitted = s.ID }}).OnChange(func() { changed++ })
	})
	tt.Find("Six, Cy, PLAYING")
	tt.Click("Two, Bob")
	if sel.Peek() != "two" || changed != 1 {
		t.Fatalf("clicking Two: selected %q, %d changes", sel.Peek(), changed)
	}
	tt.Key(0, ui.KeyEnter)
	if submitted != "two" {
		t.Fatalf("Enter did not submit: %q", submitted)
	}
	// Past the ♪, the playing row's title is Accent too.
	title := func(label string) int {
		x, y, _, _ := dots(tt.Find(label))
		return count(tt.Image(), wd.pal, x+27, y, 30, 12, pixel.Accent)
	}
	if title("Six, Cy, PLAYING") == 0 {
		t.Fatal("the playing title is not Accent")
	}
	uitest.Set(tt, playing, "one")
	uitest.Set(tt, sel, "six")
	if title("One, Ann, PLAYING") == 0 || title("Six, Cy") != 0 || changed != 1 {
		t.Fatalf("set from outside: %q, %d changes", tt.Texts(), changed)
	}
	mustPanic(t, "playing past the end", func() {
		view(t, 500, 300, newWorld(), func() {
			media.Playlist("List", songs, pixel.Fixed("nope"), ui.NewSignal("one"), media.PlaylistOptions{})
		})
	})
}

func TestAudioPlayerStopRewinds(t *testing.T) {
	wd := newWorld()
	pl := ui.NewSignal(media.Player{At: 30 * time.Second, Level: 4})
	track := ui.NewSignal(songs[1])
	var changed, stopped, next int
	tt := view(t, 600, 300, wd, func() {
		media.AudioPlayer("Deck", track.Get, pl, media.AudioPlayerOptions{
			OnStop: func() { stopped++ }, OnNext: func() { next++ },
		}).OnChange(func() { changed++ })
	})
	tt.Find("Two, Bob")
	tt.Find("1:02:03")
	tt.Click("PLAY")
	if !pl.Peek().Playing || changed != 1 {
		t.Fatalf("PLAY: %+v, %d changes", pl.Peek(), changed)
	}
	tt.Click("STOP")
	if p := pl.Peek(); p.Playing || p.At != 0 || stopped != 1 || changed != 2 {
		t.Fatalf("STOP did not end play and rewind: %+v, %d stops, %d changes", p, stopped, changed)
	}
	tt.Click("NEXT")
	if next != 1 || changed != 2 {
		t.Fatalf("NEXT: %d, %d changes", next, changed)
	}
	tt.Click("MUTE")
	if !pl.Peek().Muted || changed != 3 {
		t.Fatalf("MUTE: %+v, %d changes", pl.Peek(), changed)
	}
	uitest.Set(tt, track, songs[0])
	uitest.Set(tt, pl, media.Player{At: 9 * time.Second, Level: 4})
	tt.Frame()
	tt.Find("One, Ann")
	tt.Find("0:09")
	tt.Find("1:01")
	if changed != 3 {
		t.Fatalf("set from outside: %d changes", changed)
	}
}

func TestVideoFrameShowsTheScreenAndSeeks(t *testing.T) {
	wd := newWorld()
	playing, pos := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	changed := 0
	tt := view(t, 600, 400, wd, func() {
		screen := func() {
			ui.Box().Style(style.Size(400, 400), style.Shrink(0)).Label("film").Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, wd.pal.C(pixel.Good), 0) })
		}
		media.VideoFrame("Clip", playing, pos, pixel.Fixed(20*time.Second), media.VideoFrameOptions{}, screen).OnChange(func() { changed++ })
	})
	// The screen, 160 by 90 dots, clips the film.
	x, y, _, _ := dots(tt.Find("film"))
	if img := tt.Image(); at(img, wd.pal, x+1, y+89) != pixel.Good || at(img, wd.pal, x+1, y+90) == pixel.Good {
		t.Fatal("the screen does not clip the film to 90 dots")
	}
	tt.Click("PLAY")
	if !playing.Peek() || changed != 1 {
		t.Fatalf("PLAY: playing %v, %d changes", playing.Peek(), changed)
	}
	r := tt.Find("SEEK")
	press(tt, r.X+r.W/2, r.Y+r.H/2)
	release(tt, r.X+r.W/2, r.Y+r.H/2)
	if pos.Peek() != 10*time.Second || changed != 2 {
		t.Fatalf("seeking the middle: at %v, %d changes", pos.Peek(), changed)
	}
	uitest.Set(tt, pos, 5*time.Second)
	if !tt.HasText("0:05") || changed != 2 {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
}
