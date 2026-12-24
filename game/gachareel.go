package game

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type GachaReelOptions struct {
	// OnDone hears the last reel stop after a spin.
	OnDone func()
}

// reelStop staggers reel stops: 0.8 s, then 0.4 s more.
func reelStop(i int) time.Duration {
	return 800*time.Millisecond + time.Duration(i)*400*time.Millisecond
}

// reels are the faces and where they come to rest.
type reels struct {
	faces []data.Item
	stops [3]int
}

// GachaReel spins three reels per spin, stopping on stops.
func GachaReel[V ui.ListValue[data.Item]](text string, faces V, stops func() [3]int, spin func() int, o GachaReelOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	read := reader[data.Item]("GachaReel", text, faces)
	need("GachaReel", text, "non-nil stops", stops)
	need("GachaReel", text, "non-nil spin", spin)
	set := ui.NewMemoFunc(func() reels {
		now := reels{slices.Clone(read()), stops()}
		for _, f := range now.faces {
			if f.Sprite == nil {
				panic(fmt.Sprintf("game: GachaReel face %q has no sprite", f.Name))
			}
		}
		for _, s := range now.stops {
			if s < 0 || s >= len(now.faces) {
				panic(fmt.Sprintf("game: GachaReel stop %d of %d faces", s, len(now.faces)))
			}
		}
		return now
	}, nil)
	set.Peek()
	// First shown, the reels rest; each new spin spins once.
	at, spinning := ui.NewSignal(c.Now()), ui.NewSignal(false)
	cue, first := ui.NewMemo(spin), true
	el := ui.Box().Role(ui.RoleImage).Label(text).Description(func() string {
		if spinning.Get() {
			return ""
		}
		now := set.Get()
		names := make([]string, 3)
		for i, s := range now.stops {
			names[i] = now.faces[s].Name
		}
		return strings.Join(names, ", ")
	})
	ui.Watch(cue.Get, func(int, int) {
		if !first {
			at.Set(c.Now())
			spinning.Set(true)
			el.Repaint()
		}
		first = false
	})
	stopped := after(at, func() time.Duration { return reelStop(2) })
	ui.Watch(func() bool { return spinning.Get() && (k.Reduce().Get() || stopped.Get()) }, func(done, _ bool) {
		if done {
			spinning.Set(false)
			if o.OnDone != nil {
				o.OnDone()
			}
		}
	})
	sized(k, el, func() int { return 3*28 - 4 }, func() int { return 28 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		now := set.Peek()
		shown := now.stops
		if spinning.Peek() && !g.Reduce() {
			n, elapsed := g.Busy(12), g.Now().Sub(at.Peek())
			for i := range 3 {
				if elapsed < reelStop(i) {
					shown[i] = (n + 5*i) % len(now.faces)
				}
			}
		}
		for i, f := range shown {
			x := i * 28
			g.Frame(x, 0, 24, 28, pixel.Sunken, pixel.Well)
			sp := now.faces[f].Sprite
			g.Sprite(x+(24-sp.W)/2, (28-sp.H)/2, sp, 0, pixel.Ink, 1)
		}
	}, func() {
		set.Get()
		spinning.Get()
	})
	return el
}
