package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var studioEntries = []Entry{
	{356, "PianoKeys", "钢琴键", "media", "Click, or type A–K. W E T Y U play the black keys.", demoPianoKeys},
	{357, "StepSequencer", "步进音序器", "media", "Four tracks, sixteen steps. Press play and nod along.", demoStepSequencer},
	{358, "Tracker", "音轨编辑", "media", "Type A–K to write a note, Delete for a rest. Beats every four rows.", demoTracker},
	{359, "Waveform", "波形", "media", "Every sample a line, up or down from zero.", demoWaveform},
	{360, "VideoFrame", "视频框", "media", "A 16:9 screen with play and a scrubber. The slime does the rest.", demoVideoFrame},
	{361, "ImageCompare", "对比滑块", "media", "Drag the grip: sketch on the left, paint on the right.", demoImageCompare},
	{362, "Gallery", "相册", "media", "Arrows walk the thumbnails; the big picture follows.", demoGallery},
	{363, "Filmstrip", "胶片条", "media", "A sprite's frames on film, sprocket holes and all.", demoFilmstrip},
	{364, "RecordButton", "录制按钮", "media", "The dot blinks while it records, and the time runs.", demoRecordButton},
	{365, "Tuner", "调频器", "media", "Drag the needle across FM. A few stations are on the air.", demoTuner},
}

func demoPianoKeys(log func(string)) {
	k := pixel.K()
	notes := ui.NewSignalFunc([]string(nil), nil)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		media.PianoKeys("Piano", func(n string) {
			notes.Set(append(slices.Clone(notes.Peek()), n))
			log("♪ " + n)
		})
		pixel.Text(func() string {
			all := notes.Get()
			return "♪ " + strings.Join(all[max(0, len(all)-8):], " ")
		}, pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoStepSequencer(log func(string)) {
	k := pixel.K()
	var lanes []input.Option
	for _, n := range []string{"KICK", "SNARE", "HAT", "CLAP"} {
		lanes = append(lanes, input.Option{ID: n, Label: n})
	}
	pattern := ui.NewSignalFunc([][16]bool{beat("x...x...x...x..."), beat("....x.......x..."), beat("x.x.x.x.x.x.x.xx"), beat("............x...")}, nil)
	playing := ui.NewSignal(false)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		media.StepSequencer("Beat", lanes, pattern, media.StepSequencerOptions{Playing: playing.Get}).OnChange(func() { log("pattern changed") })
		input.Toggle("PLAY", playing, input.ToggleOptions{}).OnChange(func() { log(fmt.Sprintf("beat playing %v", playing.Peek())) })
	})
}

// beat reads a pattern: x hits, . rests.
func beat(s string) [16]bool {
	var b [16]bool
	for i, r := range s {
		b[i] = r == 'x'
	}
	return b
}

// melody is a pattern with a tune in it.
func melody() []media.Row {
	rows := make([]media.Row, 16)
	for i, n := range map[int]string{0: "C-4", 2: "E-4", 4: "G-4", 6: "E-4", 8: "F-4", 10: "A-4", 12: "G-4", 14: "C-5"} {
		rows[i] = media.Row{Note: n, Instrument: 1 + i/8, Volume: 64 - i*2}
	}
	return rows
}

func demoTracker(log func(string)) {
	rows, row := ui.NewSignalFunc(melody(), nil), ui.NewSignal(0)
	media.Tracker("Pattern", rows, row).OnChange(func() { log(fmt.Sprintf("pattern edited at row %02d", row.Peek())) })
}

func demoWaveform(log func(string)) {
	// A plucked string: a fast wiggle fading out.
	samples := make([]float64, 72)
	for i := range samples {
		f := float64(i)
		samples[i] = math.Sin(f*0.7) * math.Exp(-f/24)
	}
	media.Waveform("Pluck", samples, media.WaveformOptions{Height: 40})
}

func demoVideoFrame(log func(string)) {
	k := pixel.K()
	const length = 20 * time.Second
	playing, at := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	spin(playing.Get, func(d time.Duration) { at.Set((at.Peek() + d) % length) })
	screen := func() {
		film := ui.Box().Style(style.Size(k.D(160), style.Length(k.D(90))))
		pixel.Paint(k, film, func(g pixel.Canvas) {
			g.Rect(0, 0, g.W, g.H, pixel.Info)
			g.Rect(0, 72, g.W, 18, pixel.Good)
			g.Dither(0, 72, g.W, 18, pixel.Good, pixel.Shade, 4)
			// The slime hops right with the film's own clock.
			hop := int(at.Peek() / (time.Second / 4))
			x := int(float64(at.Peek()) / float64(length) * 128)
			g.Sprite(x, 48-hop%2*4, slime, hop%2, pixel.Ink, 2)
		}, func() { at.Get() })
	}
	frame := media.VideoFrame("Slime documentary", playing, at, pixel.Fixed(length), media.VideoFrameOptions{}, screen)
	frame.OnChange(func() {
		log(fmt.Sprintf("video playing %v at %s", playing.Peek(), at.Peek().Truncate(time.Second)))
	})
}

func demoImageCompare(log func(string)) {
	split := ui.NewSignal(0.5)
	after := scene(pixel.Warn, pixel.Info, pixel.Good, 24, 5)
	// The sketch is the painting in one faint ink.
	before := pixel.SpriteOf(after.W, after.H, func(x, y int) (pixel.Slot, bool) {
		if sl, _ := after.At(0, x, y, pixel.Ink); sl == pixel.Info {
			return pixel.Lit, true
		}
		return pixel.Faint, true
	})
	media.ImageCompare("Sketch and painting", before, after, split, media.ImageCompareOptions{Scale: 4}).OnChange(func() {
		log(fmt.Sprintf("split at %.0f%%", split.Peek()*100))
	})
}

var views = []media.Picture{
	{ID: "Morning", Name: "Morning", Sprite: scene(pixel.Warn, pixel.AccentLit, pixel.Good, 4, 10)},
	{ID: "Noon", Name: "Noon", Sprite: scene(pixel.Warn, pixel.Info, pixel.Good, 16, 3)},
	{ID: "Dusk", Name: "Dusk", Sprite: scene(pixel.Bad, pixel.Accent, pixel.Magic, 27, 11)},
	{ID: "Night", Name: "Night", Sprite: scene(pixel.Lit, pixel.Well, pixel.Shade, 22, 4)},
}

func demoGallery(log func(string)) {
	chosen := ui.NewSignal(views[0].ID)
	media.Gallery("Views", views, chosen, media.GalleryOptions{}).OnChange(func() { log("showing " + chosen.Peek()) })
}

var coin = pixel.MustSprite(`
	..eeee..
	.eyyyye.
	eyylyyye
	eyylyyye
	eyylyyye
	eyylyyye
	.eyyyye.
	..eeee..

	...ee...
	..eyye..
	..eyle..
	..eyle..
	..eyle..
	..eyle..
	..eyye..
	...ee...

	...ee...
	...ee...
	...ee...
	...ee...
	...ee...
	...ee...
	...ee...
	...ee...

	...ee...
	..eyye..
	..elye..
	..elye..
	..elye..
	..elye..
	..eyye..
	...ee...
`)

func demoFilmstrip(log func(string)) {
	media.Filmstrip("Coin spin", coin, media.FilmstripOptions{Scale: 3})
}

func demoRecordButton(log func(string)) {
	rec := ui.NewSignal(false)
	media.RecordButton("Record", rec).OnChange(func() { log(fmt.Sprintf("recording %v", rec.Peek())) })
}

var stations = map[float64]string{88.1: "PIXEL FM", 95.5: "CHIPTUNE RADIO", 101.1: "8-BIT HITS", 104.3: "BOSS BATTLE FM"}

func demoTuner(log func(string)) {
	k := pixel.K()
	mhz := ui.NewSignal(98.3)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		media.Tuner("Radio", mhz).OnChange(func() { log(fmt.Sprintf("%.1f MHz", mhz.Peek())) })
		pixel.Text(func() string {
			if name, ok := stations[mhz.Get()]; ok {
				return "♪ " + name
			}
			return "· · · static · · ·"
		}, pixel.TextOptions{Slot: pixel.Faint})
	})
}
