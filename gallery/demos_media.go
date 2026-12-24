package gallery

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mediaEntries = []Entry{
	{346, "AudioPlayer", "音乐播放器", "media", "A whole deck in one box. Stop rewinds to the top.", demoAudioPlayer},
	{347, "Transport", "播放控制", "media", "Back, play or pause, stop, skip: the four buttons every deck agrees on.", demoTransport},
	{348, "Scrubber", "进度定位", "media", "Drag to seek, or nudge with arrows. Time at both ends.", demoScrubber},
	{349, "Volume", "音量", "media", "Eight bars; click one or use arrows. The speaker mutes.", demoVolume},
	{350, "Equalizer", "均衡器", "media", "Five faders, ±12 dB. Bass boost at your own risk.", demoEqualizer},
	{351, "Visualizer", "频谱", "media", "Bars bounce out from the middle, hottest at the tips.", demoVisualizer},
	{352, "Playlist", "播放列表", "media", "♪ marks the track that plays. Enter plays the one you pick.", demoPlaylist},
	{353, "Cassette", "磁带", "media", "Reels turn while it plays; watch the tape cross over.", demoCassette},
	{354, "Cartridge", "卡带", "media", "A cart with a sticker. Blow on the contacts before use.", demoCartridge},
	{355, "Vinyl", "黑胶", "media", "Turns in eight frames; the arm swings onto the groove.", demoVinyl},
}

var tracks = []media.Track{
	{ID: "overworld", Title: "Overworld Theme", Artist: "The Square Waves", Length: 2*time.Minute + 47*time.Second},
	{ID: "boss", Title: "Boss Battle", Artist: "Chip Wizards", Length: 3*time.Minute + 12*time.Second},
	{ID: "lullaby", Title: "Save Point Lullaby", Artist: "Triangle Wave", Length: 1*time.Minute + 58*time.Second},
	{ID: "credits", Title: "Credits Roll", Artist: "Pulse & Noise", Length: 4*time.Minute + 5*time.Second},
}

// spin hands move the time played, like an audio engine.
func spin(playing func() bool, move func(d time.Duration)) {
	c := ui.Current()
	now := pixel.At(func(now time.Time) time.Time {
		if !playing() {
			return time.Time{}
		}
		return now.Add(time.Second / 4)
	})
	var last time.Time
	ui.Watch(now.Get, func(time.Time, time.Time) {
		if !last.IsZero() {
			// A clock stepping back plays nothing backward.
			move(max(0, c.Now().Sub(last)))
		}
		last = time.Time{}
		if ui.Untrack(playing) {
			last = c.Now()
		}
	})
}

func demoAudioPlayer(log func(string)) {
	k := pixel.K()
	player := ui.NewSignal(media.Player{Level: 6})
	track := ui.NewSignal(0)
	current := func() media.Track { return tracks[track.Get()] }
	spin(func() bool { return player.Get().Playing }, func(d time.Duration) {
		p := player.Peek()
		p.At = (p.At + d) % tracks[track.Peek()].Length
		player.Set(p)
	})
	turn := func(by int) func() {
		return func() {
			track.Set((track.Peek() + by) % len(tracks))
			p := player.Peek()
			p.At = 0
			player.Set(p)
			log("♪ " + tracks[track.Peek()].Title)
		}
	}
	ui.Box().Style(style.Width(k.D(240))).Children(func() {
		deck := media.AudioPlayer("Now playing", current, player, media.AudioPlayerOptions{OnPrevious: turn(len(tracks) - 1), OnNext: turn(1)})
		deck.OnChange(func() {
			p := player.Peek()
			log(fmt.Sprintf("playing %v at %s, volume %d, muted %v", p.Playing, p.At.Truncate(time.Second), p.Level, p.Muted))
		})
	})
}

func demoTransport(log func(string)) {
	k := pixel.K()
	playing, deck := ui.NewSignal(false), ui.NewSignal("STOPPED")
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		keys := media.Transport("Deck", playing, media.TransportOptions{
			OnStop: func() {
				deck.Set("STOPPED")
				log(deck.Peek())
			},
			OnPrevious: func() { log("PREVIOUS") },
			OnNext:     func() { log("NEXT") },
		})
		keys.OnChange(func() {
			switch {
			case playing.Peek():
				deck.Set("PLAYING")
			case deck.Peek() == "STOPPED":
				// OnStop has told it.
				return
			default:
				deck.Set("PAUSED")
			}
			log(deck.Peek())
		})
		pixel.Text(deck, pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoScrubber(log func(string)) {
	seek := ui.NewSignal(72 * time.Second)
	media.Scrubber("Seek", seek, pixel.Fixed(tracks[1].Length), media.ScrubberOptions{Width: 120}).OnChange(func() {
		log("seek " + seek.Peek().String())
	})
}

func demoVolume(log func(string)) {
	level, muted := ui.NewSignal(5), ui.NewSignal(false)
	media.Volume("Volume", level, muted, media.VolumeOptions{}).OnChange(func() {
		log(fmt.Sprintf("volume %d of 8, muted %v", level.Peek(), muted.Peek()))
	})
}

func demoEqualizer(log func(string)) {
	names := []string{"60", "250", "1K", "4K", "12K"}
	var bands []input.Option
	for _, n := range names {
		bands = append(bands, input.Option{ID: n, Label: n})
	}
	gains := ui.NewSignalFunc([]float64{6, 2, 0, 3, 5}, nil)
	media.Equalizer("Equalizer", bands, gains, media.EqualizerOptions{OnBand: func(id string) {
		log(fmt.Sprintf("%s Hz %+.1f dB", id, gains.Peek()[slices.Index(names, id)]))
	}})
}

func demoVisualizer(log func(string)) {
	k := pixel.K()
	tick := pixel.Tick(12)
	// A made-up song: each bar sways at its own pace.
	levels := func() []float64 {
		t := 0.0
		if !k.Reduce().Get() {
			t = float64(tick.Get()) / 12
		}
		out := make([]float64, 24)
		for i := range out {
			f := float64(i)
			out[i] = (0.55 + 0.45*math.Sin(t*(2+f/5)+f)) * (1 - f/32)
		}
		return out
	}
	media.Visualizer("Visualizer", levels, media.VisualizerOptions{Height: 40})
}

func demoPlaylist(log func(string)) {
	track, pick := ui.NewSignal(tracks[0].ID), ui.NewSignal(tracks[1].ID)
	title := func(id string) string {
		return tracks[slices.IndexFunc(tracks, func(t media.Track) bool { return t.ID == id })].Title
	}
	list := media.Playlist("Playlist", tracks, track.Get, pick, media.PlaylistOptions{Height: 80, OnSubmit: func(t media.Track) {
		track.Set(t.ID)
		log("♪ " + t.Title)
	}})
	list.OnChange(func() { log("picked " + title(pick.Peek())) })
}

func demoCassette(log func(string)) {
	k := pixel.K()
	const side = 45 * time.Second
	tape, at := ui.NewSignal(false), ui.NewSignal(time.Duration(0))
	spin(tape.Get, func(d time.Duration) { at.Set((at.Peek() + d) % side) })
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		media.Cassette("Mixtape, side A", media.CassetteOptions{Title: "Mixtape 86", Playing: tape.Get,
			Progress: func() float64 { return float64(at.Get()) / float64(side) }})
		input.Toggle("PLAY", tape, input.ToggleOptions{}).OnChange(func() { log(fmt.Sprintf("tape playing %v", tape.Peek())) })
	})
}

func demoCartridge(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(8))).Children(func() {
		media.Cartridge("Pixel Quest cartridge", media.CartridgeOptions{Title: "Pixel Quest", Art: scene(pixel.Warn, pixel.Info, pixel.Good, 8, 4)})
		media.Cartridge("Night Run cartridge", media.CartridgeOptions{Title: "Night Run 2", Art: scene(pixel.Lit, pixel.Magic, pixel.Shade, 26, 3)})
	})
}

func demoVinyl(log func(string)) {
	k := pixel.K()
	on := ui.NewSignal(false)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		media.Vinyl("Record", media.VinylOptions{Playing: on.Get})
		input.Toggle("PLAY", on, input.ToggleOptions{}).OnChange(func() { log(fmt.Sprintf("record playing %v", on.Peek())) })
	})
}

// scene is hills under a sky, sun at x, y.
func scene(sun, sky, hill pixel.Slot, x, y int) *pixel.Sprite {
	return pixel.SpriteOf(32, 18, func(i, j int) (pixel.Slot, bool) {
		switch {
		case (i-x)*(i-x)+(j-y)*(j-y) <= 5:
			return sun, true
		case float64(j) > 12+2*math.Sin(float64(i)/4):
			return hill, true
		}
		return sky, true
	})
}
