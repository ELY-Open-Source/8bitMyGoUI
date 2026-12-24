package media

import (
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Player is what an AudioPlayer holds: play, place and volume.
type Player struct {
	Playing bool
	At      time.Duration
	// Level is 0–8 volume bars.
	Level int
	Muted bool
}

type AudioPlayerOptions struct {
	// OnStop, OnPrevious and OnNext hear ■, ⏮ and ⏭.
	OnStop, OnPrevious, OnNext func()
}

// AudioPlayer shows a track over transport, scrubber and volume.
func AudioPlayer(text string, t func() Track, pl *ui.Signal[Player], o AudioPlayerOptions) ui.Element {
	need("AudioPlayer", text, "t", t)
	need("AudioPlayer", text, "pl", pl)
	k, track := pixel.K(), ui.NewMemo(t)
	playing := part(pl, func(p Player) bool { return p.Playing })
	at := part(pl, func(p Player) time.Duration { return p.At })
	level := part(pl, func(p Player) int { return p.Level })
	muted := part(pl, func(p Player) bool { return p.Muted })
	var root ui.Element
	logged := func() {
		p := pl.Peek()
		slog.Debug("8bit: audio player", "label", text, "track", ui.Untrack(track.Get).Title, "playing", p.Playing, "at", p.At)
	}
	// put edits the player, once per change.
	put := func(edit func(p *Player)) {
		p := pl.Peek()
		edit(&p)
		if p != pl.Peek() {
			pl.Set(p)
			logged()
			root.SetChanged()
		}
	}
	skip := func(fn func()) func() {
		return func() {
			logged()
			if fn != nil {
				fn()
			}
		}
	}
	root = layout.Panel(layout.PanelOptions{Style: pixel.Raised}, func() {
		// An LCD shows what plays, ♪ while it does.
		lcd := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(2*pixel.LineHeight+6))).Role(ui.RoleText)
		lcd.Label(func() string { return track.Get().Title + ", " + track.Get().Artist })
		pixel.Paint(k, lcd, func(g pixel.Canvas) {
			now := ui.Untrack(track.Get)
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			x := 4
			if pl.Peek().Playing {
				g.Text(x, 3, "♪", pixel.Accent, 1)
				x += 10
			}
			g.Text(x, 3, pixel.Wrap(now.Title, g.W-x-4, 1)[0], pixel.Ink, 1)
			g.Text(4, 3+pixel.LineHeight, pixel.Wrap(now.Artist, g.W-8, 1)[0], pixel.Faint, 1)
		}, func() {
			track.Get()
			pl.Get()
		})
		seek := Scrubber(k.Msg("seek"), at, func() time.Duration { return track.Get().Length }, ScrubberOptions{})
		seek.OnChange(func() { put(func(p *Player) { p.At = at.Peek() }) })
		ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
			deck := Transport(text, playing, TransportOptions{
				// Stop goes back to the start.
				OnStop: func() {
					put(func(p *Player) { p.Playing, p.At = false, 0 })
					if o.OnStop != nil {
						o.OnStop()
					}
				},
				OnPrevious: skip(o.OnPrevious),
				OnNext:     skip(o.OnNext),
			})
			deck.OnChange(func() { put(func(p *Player) { p.Playing = playing.Peek() }) })
			vol := Volume(k.Msg("volume"), level, muted, VolumeOptions{})
			vol.OnChange(func() { put(func(p *Player) { p.Level, p.Muted = level.Peek(), muted.Peek() }) })
		})
	})
	return root.Style(style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
}
