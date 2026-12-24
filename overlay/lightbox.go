package overlay

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LightboxOptions struct {
	// Disabled follows; Escape and a press outside still close.
	Disabled func() bool
	// OnChange runs as the user turns the picture.
	OnChange func()
	// OnClose runs after ×, Escape or a press outside.
	OnClose func()
}

// Lightbox shows pictures over a dark veil, with ◀ ▶.
func Lightbox[T any, K comparable, V ui.ListValue[T]](text string, pictures V, key func(T) K, at *ui.Signal[K], open *ui.Signal[bool], o LightboxOptions, picture func(T)) {
	who := named("Lightbox", text)
	need(who, "pictures", pictures)
	need(who, "key", key)
	need(who, "at", at)
	need(who, "open", open)
	need(who, "picture", picture)
	read := listOf[T](pictures)
	list := ui.NewMemoFunc(func() []T {
		l := read()
		var seen []K
		for _, it := range l {
			id := key(it)
			if id != id {
				panic(fmt.Sprintf("overlay: %s invalid key %v (key must equal itself)", who, id))
			}
			if slices.Contains(seen, id) {
				panic(fmt.Sprintf("overlay: %s duplicate key %v (keys must be unique)", who, id))
			}
			seen = append(seen, id)
		}
		return l
	}, nil)
	index := func(l []T, id K) int { return slices.IndexFunc(l, func(it T) bool { return key(it) == id }) }
	// pos is the shown picture's place, -1 with none.
	pos := ui.NewMemo(func() int {
		l, id := list.Get(), at.Get()
		if len(l) == 0 {
			return -1
		}
		i := index(l, id)
		if i < 0 {
			panic(fmt.Sprintf("overlay: Lightbox picture %d of %d", i, len(l)))
		}
		return i
	})
	if l, fixed := any(pictures).([]T); fixed && (len(l) == 0 || index(l, at.Peek()) < 0) {
		panic(fmt.Sprintf("overlay: Lightbox picture %d of %d", -1, len(l)))
	}
	k, disabled := pixel.K(), pixel.Flag(o.Disabled)
	shown := pixel.Dismissed(open, func() {
		slog.Debug("8bit: lightbox", "label", text, "closed", true)
		if o.OnClose != nil {
			o.OnClose()
		}
	})
	turn := func(d int) {
		l, i := list.Peek(), pos.Peek()
		if i < 0 || disabled.Peek() || k.Inert().Peek() {
			return
		}
		n := len(l)
		if next := key(l[(i+d+n)%n]); next != at.Peek() {
			at.Set(next)
			slog.Debug("8bit: lightbox", "label", text, "at", (i+d+n)%n)
			if o.OnChange != nil {
				o.OnChange()
			}
		}
	}
	pixel.DialogBase(shown, func(back, panel ui.Element) {
		dim(back, func() pixel.Slot {
			deep, _ := dark(k.Palette().Peek())
			return deep
		}, 13)
		panel.Label(text).Style(s.Align(s.Center), s.Gap(k.D(6)))
		panel.OnKey(func(ev ui.KeyEvent) bool {
			switch {
			case ev.Mods == 0 && ev.Key == ui.KeyLeft:
				turn(-1)
			case ev.Mods == 0 && ev.Key == ui.KeyRight:
				turn(1)
			default:
				return false
			}
			return true
		})
		veiled(disabled.Get, func() {
			ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
				input.IconButton(pixel.Fixed(icon.ChevronLeft), k.Msg("prev"), func() { turn(-1) }, input.IconButtonOptions{})
				type shot struct {
					id    K
					found bool
				}
				ui.Box().Children(func() {
					pixel.DynamicOn(func() shot { return shot{at.Get(), pos.Get() >= 0} }, func(now shot) {
						if now.found {
							l := list.Peek()
							picture(l[index(l, now.id)])
						}
					})
				})
				input.IconButton(pixel.Fixed(icon.ChevronRight), k.Msg("next"), func() { turn(1) }, input.IconButtonOptions{})
			})
			ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
				pixel.Text(func() string { return fmt.Sprintf("%d / %d", pos.Get()+1, len(list.Get())) }, pixel.TextOptions{Pick: func(p *pixel.Palette) pixel.Slot {
					_, light := dark(p)
					return light
				}})
				input.IconButton(pixel.Fixed(icon.Close), k.Msg("close"), func() { shown.Set(false) }, input.IconButtonOptions{Size: input.Small})
			})
		}, s.Align(s.Center), s.Gap(k.D(6)))
	})
}
