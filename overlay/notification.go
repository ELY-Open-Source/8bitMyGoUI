package overlay

import (
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Notification is a card in the queue Notifications shows.
type Notification struct {
	// ID lasts as long as the card.
	ID          string
	Icon        *pixel.Sprite
	Title, Text string
	// For is how long it shows; zero means five seconds.
	For time.Duration
}

func (n Notification) life() time.Duration {
	if n.For == 0 {
		return 5 * time.Second
	}
	return n.For
}

type NotificationsOptions struct {
	// Width is each card's in dots; zero means 180.
	Width int
	// OnDismiss hears the card × closed.
	OnDismiss func(Notification)
}

// Notifications stacks timed cards at the top right; × dismisses.
func Notifications(queue *ui.Signal[[]Notification], o NotificationsOptions) ui.Element {
	need("Notifications", "queue", queue)
	k, c := pixel.K(), ui.Current()
	w := pixel.Or("Notifications Width", o.Width, 180)
	list := ui.NewMemoFunc(func() []Notification {
		q := queue.Get()
		ids := make([]string, len(q))
		for i, n := range q {
			if n.For < 0 {
				panic("overlay: Notification For is negative")
			}
			ids[i] = n.ID
		}
		checkIDs("Notifications", ids)
		return q
	}, nil)
	shown := ui.NewMemoFunc(func() []Notification { l := list.Get(); return l[:min(4, len(l))] }, nil)
	// since is when each card first showed.
	since := map[string]time.Time{}
	due := func(n Notification) time.Time {
		if _, ok := since[n.ID]; !ok {
			since[n.ID] = c.Now()
		}
		return since[n.ID].Add(n.life())
	}
	now := pixel.At(func(t time.Time) (next time.Time) {
		for _, n := range shown.Get() {
			if d := due(n); d.After(t) && (next.IsZero() || d.Before(next)) {
				next = d
			}
		}
		return next
	})
	var root ui.Element
	remove := func(gone func(Notification) bool) {
		queue.Set(slices.DeleteFunc(slices.Clone(queue.Peek()), gone))
		root.SetChanged()
	}
	expired := func(n Notification) bool {
		t, ok := since[n.ID]
		return ok && !t.Add(n.life()).After(c.Now())
	}
	// forget lets an expired ID be queued again.
	forget := func(n Notification) bool {
		if !expired(n) {
			return false
		}
		delete(since, n.ID)
		return true
	}
	pixel.Overlay(func() {
		root = ui.Column().Style(s.Position(s.Absolute), s.Right(k.D(8)), s.Top(k.D(8)), s.Width(k.D(w)), s.Gap(k.D(4)), s.Align(s.Stretch))
		root.Children(func() {
			pixel.For(shown, func(n Notification) string { return n.ID }, func(first Notification) {
				card := ui.NewMemo(func() Notification {
					for _, n := range shown.Get() {
						if n.ID == first.ID {
							return n
						}
					}
					return first
				})
				title := ui.NewMemo(func() string { return card.Get().Title })
				words := ui.NewMemo(func() string { return card.Get().Text })
				art := ui.NewMemo(func() *pixel.Sprite {
					if a := card.Get().Icon; a != nil {
						return a
					}
					return icon.Bell
				})
				row := ui.Row().Style(s.Padding(k.D(5), k.D(6)), s.Gap(k.D(6))).Role(ui.RoleStatus).Label(title).Description(words)
				frame(row)
				row.Children(func() {
					sign := ui.Box().Style(s.Width(func() s.Length { return s.Length(k.D(art.Get().W)) }),
						s.Height(func() s.Length { return s.Length(k.D(art.Get().H)) }), s.Shrink(0))
					pixel.Paint(k, sign, func(g pixel.Canvas) { g.Sprite(0, 0, art.Peek(), 0, pixel.Accent, 1) }, func() { art.Get() })
					ui.Column().Style(s.Grow(1)).Children(func() {
						pixel.Text(title, pixel.TextOptions{})
						text.Paragraph(words, text.ParagraphOptions{Slot: pixel.Faint})
					})
					input.IconButton(pixel.Fixed(icon.Close), k.Msg("close"), func() {
						n := card.Peek()
						delete(since, n.ID)
						slog.Debug("8bit: notification dismissed", "title", n.Title)
						remove(func(q Notification) bool { return q.ID == n.ID })
						if o.OnDismiss != nil {
							o.OnDismiss(n)
						}
					}, input.IconButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Ghost)})
				})
			})
		})
	})
	ui.Watch(func() bool {
		now.Get()
		return slices.ContainsFunc(shown.Get(), expired)
	}, func(any, _ bool) {
		if any {
			remove(forget)
		}
	})
	return root
}
