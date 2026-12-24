package agent

import (
	"fmt"
	"math"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Kind is what a log step did.
type Kind int

const (
	Thought Kind = iota
	Cast
	Hit
	Miss
	Said
)

var kinds = [...]struct {
	msg  string
	slot pixel.Slot
}{{"log_thought", pixel.Faint}, {"log_cast", pixel.Info}, {"log_hit", pixel.Good}, {"log_miss", pixel.Bad}, {"log_said", pixel.Ink}}

// LogStep is a line of the transcript.
type LogStep struct {
	ID   string
	Kind Kind
	Text string
}

type AgentLogOptions struct {
	// Width and Height are dots; zeros mean 240 by 120.
	Width, Height int
}

// logLine is a step as the log tells it.
type logLine struct {
	id, text string
	ink      pixel.Slot
}

// AgentLog tells steps as a battle log, the newest typed.
func AgentLog[V ui.ListValue[LogStep]](text, agent string, steps V, o AgentLogOptions) ui.Element {
	need("AgentLog", text, "steps", steps)
	k := pixel.K()
	if agent == "" {
		panic("agent: AgentLog has no agent")
	}
	read, _ := listed[LogStep](steps)
	lines := ui.NewMemoFunc(func() []logLine {
		list := read()
		out := make([]logLine, len(list))
		for i, s := range list {
			if s.Kind < Thought || s.Kind > Said || s.Text == "" {
				panic(fmt.Sprintf("agent: AgentLog step %d is kind %d with %q", i, s.Kind, s.Text))
			}
			// Hits and misses tell the outcome, not who.
			args := []any{agent, s.Text}
			if s.Kind == Hit || s.Kind == Miss {
				args = args[1:]
			}
			out[i] = logLine{s.ID, fmt.Sprintf(k.Msg(kinds[s.Kind].msg), args...), kinds[s.Kind].slot}
		}
		return out
	}, nil)
	w, h := pixel.Or("AgentLog Width", o.Width, 240), pixel.Or("AgentLog Height", o.Height, 120)
	box := ui.Box().Style(style.Width(k.D(w)), style.Height(k.D(h)))
	state := ui.NewScrollState()
	box.Children(func() {
		layout.ScrollArea(state, layout.ScrollAreaOptions{Label: text, Follow: true}, func() {
			col := ui.Column().Style(style.Width(style.Fill), style.Padding(k.D(4)), style.Gap(k.D(2)))
			// A new line types out, three glyphs a step.
			count := func() int { return len(lines.Get()) }
			shot := pixel.Cued(col, count, 15, math.MaxInt32)
			col.Children(func() {
				pixel.For(lines, func(l logLine) string { return l.id }, func(l logLine) {
					typed(k, l, lines, shot)
				})
			})
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	})
	return box
}

// typed draws l wrapped; the newest types out.
func typed(k pixel.Kit, l logLine, lines *ui.Memo[[]logLine], shot *pixel.Shot) {
	e := ui.Box().Style(style.Width(style.Fill)).Role(ui.RoleText).Label(l.text)
	e.Measure(func(maxW, _ float32) (w, h float32) {
		// Unbounded room overflows an int; no text is this wide.
		w = min(maxW, 1e6)
		return w, k.D(len(pixel.Wrap(l.text, int(w/k.Dot()), 0)) * pixel.LineHeight)
	})
	newest := ui.NewMemo(func() bool {
		all := lines.Get()
		return len(all) > 0 && all[len(all)-1].id == l.id
	})
	// out is the line count at which this typed out.
	out := -1
	pixel.Paint(k, e, func(g pixel.Canvas) {
		left := math.MaxInt
		if at := len(lines.Peek()); newest.Peek() && out != at {
			if n := g.Shot(shot); n < (utf8.RuneCountInString(l.text)+2)/3 {
				left = 3 * n
			} else {
				out = at
			}
		}
		for i, s := range pixel.Wrap(l.text, g.W, 0) {
			rs := []rune(s)
			g.Text(0, i*pixel.LineHeight, string(rs[:min(left, len(rs))]), l.ink, 1)
			if left -= len(rs); left <= 0 {
				return
			}
		}
	}, func() { lines.Get(); newest.Get() })
}
