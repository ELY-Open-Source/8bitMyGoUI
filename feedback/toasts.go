package feedback

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Toast is a short message in the queue Toasts shows.
type Toast struct {
	// ID is unique in the queue, for the toast's life.
	ID      string
	Message string
	// Action labels an optional button.
	Action string
	// For is how long it shows; zero means three seconds.
	For time.Duration
}

func (t Toast) life() time.Duration {
	if t.For == 0 {
		return 3 * time.Second
	}
	return t.For
}

type ToastsOptions struct {
	// Width is each toast's in dots; zero means 200.
	Width    int
	Disabled func() bool
	// OnAction hears the toast whose action was clicked.
	OnAction func(id string)
	// OnClose hears the toast the user closed with Escape.
	OnClose func(id string)
}

// onScreen is a toast handed to MyGo, as it was.
type onScreen struct{ mygo, message, action string }

// toastQueue shows the queue's first three and times them.
type toastQueue struct {
	c     *ui.Context
	queue *ui.Signal[[]Toast]
	o     ToastsOptions
	// starts is when each first showed.
	starts map[string]time.Time
	live   map[string]onScreen
	// timed moves as a start is set.
	timed *ui.Signal[int]
}

// Toasts shows three timed messages at the bottom.
func Toasts(queue *ui.Signal[[]Toast], o ToastsOptions) {
	need("Toasts", "queue", queue)
	c, k, in := ui.Current(), pixel.K(), pixel.Keep()
	w := pixel.Or("Toasts Width", o.Width, 200)
	q := &toastQueue{c: c, queue: queue, o: o, starts: map[string]time.Time{}, live: map[string]onScreen{}, timed: ui.NewSignal(0)}
	off := pixel.Flag(o.Disabled)
	dead := ui.NewMemo(func() bool { return off.Get() || k.Inert().Get() })
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(style.Position(style.Absolute), style.Bottom(k.D(8)), style.Width(k.D(w)), style.Gap(k.D(4)),
			style.Left(func() float32 { return (c.Root().Size().Get().Width - k.D(w)) / 2 }))
	}, func(t ui.ToastParts) { in(func() { toast(k, t, dead) }) })
	now := pixel.At(q.next)
	type state struct {
		list []Toast
		now  time.Time
	}
	ui.WatchFunc(func() state { return state{queue.Get(), now.Get()} }, func(s, _ state) { q.update(s.list) },
		func(_, _ state) bool { return false })
	ui.OnCleanup(func() { q.close(nil) })
}

// next is when the first shown toast's time is over.
func (q *toastQueue) next(now time.Time) (next time.Time) {
	q.timed.Get()
	for _, t := range q.queue.Get() {
		at, ok := q.starts[t.ID]
		if end := at.Add(t.life()); ok && end.After(now) && (next.IsZero() || end.Before(next)) {
			next = end
		}
	}
	return next
}

// update drops what is over and shows the first three.
func (q *toastQueue) update(list []Toast) {
	now, seen, set := q.c.Now(), map[string]bool{}, false
	var kept []Toast
	for _, t := range list {
		if t.For < 0 {
			panic("feedback: Toast For is negative")
		}
		if seen[t.ID] {
			panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", "feedback: Toasts", t.ID))
		}
		seen[t.ID] = true
		was, ok := q.starts[t.ID]
		at, over := age(was, now, t.life())
		if ok && at != was {
			q.starts[t.ID], set = at, true
		}
		if !ok || !over {
			kept = append(kept, t)
		}
	}
	first := kept[:min(3, len(kept))]
	q.close(first)
	for id := range q.starts {
		if !slices.ContainsFunc(kept, func(t Toast) bool { return t.ID == id }) {
			delete(q.starts, id)
		}
	}
	if len(kept) < len(list) {
		q.queue.Set(kept)
		return
	}
	for _, t := range first {
		if _, ok := q.starts[t.ID]; !ok {
			q.starts[t.ID], set = now, true
		}
		q.show(t)
	}
	if set {
		q.timed.Set(q.timed.Peek() + 1)
	}
}

// age is a start not after now, and if over.
func age(at, now time.Time, life time.Duration) (time.Time, bool) {
	// A clock stepping back starts the time anew.
	if now.Before(at) {
		at = now
	}
	return at, now.Sub(at) >= life
}

// show hands t to MyGo, anew if its words changed.
func (q *toastQueue) show(t Toast) {
	was := q.live[t.ID]
	if was.mygo != "" && was.message == t.Message && was.action == t.Action {
		return
	}
	id, mygo := t.ID, ""
	mygo = q.c.AddToast(ui.Toast{ID: was.mygo, Title: t.Message, Action: t.Action, Timeout: -1,
		OnAction: func() {
			slog.Debug("8bit: toast action", "message", t.Message, "action", t.Action)
			q.drop(id)
			if q.o.OnAction != nil {
				q.o.OnAction(id)
			}
		},
		OnClose: func() {
			// Closes of our own left live first.
			if q.live[id].mygo != mygo {
				return
			}
			q.drop(id)
			if q.o.OnClose != nil {
				q.o.OnClose(id)
			}
		},
	})
	q.live[t.ID] = onScreen{mygo, t.Message, t.Action}
}

// drop takes the toast with id off the queue.
func (q *toastQueue) drop(id string) {
	delete(q.live, id)
	q.queue.Set(slices.DeleteFunc(slices.Clone(q.queue.Peek()), func(t Toast) bool { return t.ID == id }))
}

// close closes what MyGo shows and keep lacks.
func (q *toastQueue) close(keep []Toast) {
	for id, s := range q.live {
		if !slices.ContainsFunc(keep, func(t Toast) bool { return t.ID == id }) {
			delete(q.live, id)
			q.c.CloseToast(s.mygo)
		}
	}
}

// toast draws one of the window's toasts.
func toast(k pixel.Kit, t ui.ToastParts, dead *ui.Memo[bool]) {
	t.Root.Style(style.Direction(style.Horizontal), style.Padding(k.D(5), k.D(6)), style.Gap(k.D(6)), style.Align(style.Center))
	pixel.Paint(k, t.Root, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Face) }, nil)
	pixel.Text(t.Title, pixel.TextOptions{Wrap: true, MaxLines: 2}).Style(style.Grow(1))
	if t.Action == "" {
		return
	}
	b := input.Button(t.Action, func() {
		if t.OnAction != nil {
			t.OnAction()
		}
		t.Dismiss()
	}, input.ButtonOptions{Size: input.Small}).Disabled(dead)
	pixel.Park(b, dead.Get)
}
