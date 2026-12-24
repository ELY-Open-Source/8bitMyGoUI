package data

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CarouselOptions struct {
	// Every turns the page each that many seconds; zero never.
	Every int
}

// Carousel turns pages; auto-turning waits on hover, focus, reduce.
func Carousel[T any, K comparable, V ui.ListValue[T]](label string, pages V, key func(T) K, page *ui.Signal[K], o CarouselOptions, content func(T)) ui.Element {
	need("Carousel", label, "pages", pages)
	needKey("Carousel", label, key)
	need("Carousel", label, "page signal", page)
	need("Carousel", label, "content", content)
	k, c, all := pixel.K(), ui.Current(), reader[T](pages)
	at := ui.NewMemo(func() int {
		p := page.Get()
		return slices.IndexFunc(all(), func(it T) bool { return key(it) == p })
	})
	if n := len(ui.Untrack(all)); n < 1 || ui.Untrack(at.Get) < 0 {
		panic(fmt.Sprintf("data: Carousel page %v of %d", page.Peek(), n))
	}
	// shown is the current page, or nothing.
	shown := ui.NewMemoFunc(func() []T {
		if i := at.Get(); i >= 0 {
			return all()[i : i+1]
		}
		return nil
	}, nil)
	ui.Effect(func() {
		if n := len(all()); n > 0 && at.Get() < 0 {
			panic(fmt.Sprintf("data: Carousel page %v of %d", page.Peek(), n))
		}
	})
	every := time.Duration(pixel.Or("Carousel Every", o.Every, 0)) * time.Second
	col := ui.Column().Style(s.Align(s.Center), s.Gap(k.D(4))).Role(ui.RoleGroup).Label(label)
	hover, off, since := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(c.Now())
	col.OnHover(func(in bool) { hover.Set(in) })
	wait := ui.NewMemo(func() bool {
		return every == 0 || off.Get() || hover.Get() || k.Inert().Get() || k.Reduce().Get() || col.FocusWithin()
	})
	// Only Draw learns that the caller turned it off.
	col.Draw(func(p *ui.Painter, r ui.Rect) {
		if now := k.Canvas(p, r).State(col).Disabled; now != off.Peek() {
			c.Post(func() { off.Set(now) })
		}
	})
	turn := func(d int) {
		list, i := ui.Untrack(all), ui.Untrack(at.Get)
		if len(list) == 0 {
			return
		}
		page.Set(key(list[(max(i, 0)+d+len(list))%len(list)]))
		since.Set(c.Now())
		slog.Debug("8bit: carousel", "label", label, "page", ui.Untrack(at.Get))
		col.SetChanged()
	}
	ui.Watch(wait.Get, func(_, _ bool) { since.Set(c.Now()) })
	ui.Watch(page.Get, func(_, _ K) { since.Set(c.Now()) })
	now := pixel.At(func(time.Time) time.Time {
		if wait.Get() {
			return time.Time{}
		}
		return since.Get().Add(every)
	})
	ui.Watch(now.Get, func(t, _ time.Time) {
		if !wait.Peek() && t.Sub(since.Peek()) >= every {
			turn(1)
		}
	})
	col.Children(func() {
		ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			input.IconButton(pixel.Fixed(icon.ChevronLeft), k.Msg("prev"), func() { turn(-1) }, input.IconButtonOptions{})
			ui.Box().Children(func() { pixel.For(shown, key, content) })
			input.IconButton(pixel.Fixed(icon.ChevronRight), k.Msg("next"), func() { turn(1) }, input.IconButtonOptions{})
		})
		dots := ui.Box().Style(s.Width(func() float32 { return k.D(max(0, len(all())*6-2)) }), s.Height(k.D(4))).Role(ui.RoleNone)
		pixel.Paint(k, dots, func(g pixel.Canvas) {
			for i := range (g.W + 2) / 6 {
				if i == at.Peek() {
					g.Rect(i*6, 0, 4, 4, pixel.Accent)
				} else {
					g.Rect(i*6, 0, 4, 4, pixel.Edge)
					g.Rect(i*6+1, 1, 2, 2, pixel.Well)
				}
			}
		}, func() { at.Get() })
	})
	col.Description(func() string { return fmt.Sprintf("%d/%d", at.Get()+1, len(all())) })
	return col
}
