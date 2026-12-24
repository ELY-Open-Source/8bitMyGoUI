package input

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CheatCodeOptions struct {
	// Sequence is the code; nil means ↑↑↓↓←→←→BA.
	Sequence []ui.Key
}

var konami = []ui.Key{ui.KeyUp, ui.KeyUp, ui.KeyDown, ui.KeyDown, ui.KeyLeft, ui.KeyRight, ui.KeyLeft, ui.KeyRight, ui.KeyB, ui.KeyA}

// cheat is the key trail and whether it won.
type cheat struct {
	trail []ui.Key
	won   bool
}

// CheatCode watches keys for a sequence and shows the trail.
func CheatCode(text string, onUnlock func(), o CheatCodeOptions) ui.Element {
	needs("CheatCode", text, "onUnlock", onUnlock)
	k, c, seq := pixel.K(), ui.Current(), o.Sequence
	if seq == nil {
		seq = konami
	}
	at := ui.NewSignalFunc(cheat{}, func(a, b cheat) bool { return a.won == b.won && slices.Equal(a.trail, b.trail) })
	el := pixel.Shell(ui.Box().Focusable()).Role(ui.RoleGroup).Label(text)
	el.Description(func() string { return fmt.Sprintf("%d/%d", matched(at.Get().trail, seq), len(seq)) })
	el.Style(style.Size(k.D(len(seq)*10+4), style.Length(k.D(14+pixel.LineHeight))))
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key == ui.KeyUnknown {
			return false
		}
		trail := append(slices.Clone(at.Peek().trail), ev.Key)
		trail = trail[max(0, len(trail)-len(seq)):]
		if slices.Equal(trail, seq) {
			at.Set(cheat{won: true})
			slog.Debug("8bit: cheat unlocked", "label", text)
			onUnlock()
		} else {
			at.Set(cheat{trail: trail})
		}
		// Other keys break the code yet pass on, like Tab.
		return slices.Contains(seq, ev.Key)
	})
	// A veil or turning off forgets the trail.
	ui.Watch(k.Inert().Get, func(off, _ bool) {
		if off {
			at.Set(cheat{})
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		s, st := at.Peek(), g.State(el)
		if st.Disabled && (s.won || len(s.trail) > 0) {
			c.Post(func() { at.Set(cheat{}) })
		}
		g.Frame(0, 0, g.W, 14, pixel.Sunken, pixel.Well)
		// With no trail yet, the code itself waits in Shade.
		keys, ink, got := s.trail, pixel.Faint, matched(s.trail, seq)
		switch {
		case s.won:
			keys, ink = seq, pixel.Good
			g.Text(2, 14, k.Msg("lives"), pixel.Good, 1)
		case len(s.trail) == 0:
			keys, ink = seq, pixel.Shade
		}
		for i, key := range keys {
			kink := ink
			if len(s.trail) > 0 && i >= len(s.trail)-got {
				kink = pixel.Accent
			}
			glyph(g, 2+i*10, 4, key, kink)
		}
		g.Finish(st)
	}, func() { at.Get() })
	return el
}

// matched is the longest end of trail that starts seq.
func matched(trail, seq []ui.Key) int {
	for n := min(len(trail), len(seq)); n > 0; n-- {
		if slices.Equal(trail[len(trail)-n:], seq[:n]) {
			return n
		}
	}
	return 0
}

// glyph draws a key as an arrow or micro letter.
func glyph(g pixel.Canvas, x, y int, key ui.Key, ink pixel.Slot) {
	switch {
	case key == ui.KeyUp:
		g.Sprite(x+2, y+1, tinyUp, 0, ink, 1)
	case key == ui.KeyDown:
		g.Sprite(x+2, y+1, tinyDown, 0, ink, 1)
	case key == ui.KeyLeft:
		g.Sprite(x+3, y, tinyLeft, 0, ink, 1)
	case key == ui.KeyRight:
		g.Sprite(x+3, y, tinyRight, 0, ink, 1)
	case key >= ui.KeyA && key <= ui.KeyZ:
		g.Micro(x+2, y, string(rune('A'+key-ui.KeyA)), ink, 1)
	case key >= ui.Key0 && key <= ui.Key9:
		g.Micro(x+2, y, string(rune('0'+key-ui.Key0)), ink, 1)
	default:
		g.Rect(x+2, y+1, 3, 3, ink)
	}
}
