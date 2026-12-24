package code

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Level is how loud a log line is.
type Level int

const (
	Debug Level = iota
	Info
	Warn
	Error
)

var levels = []struct {
	name string
	slot pixel.Slot
}{{"DEBUG", pixel.Faint}, {"INFO", pixel.Ink}, {"WARN", pixel.Warn}, {"ERROR", pixel.Bad}}

// LogLine is a log line; ID stays with it.
type LogLine struct {
	ID    string
	At    time.Time
	Level Level
	Text  string
}

type LogViewerOptions struct {
	// Width and Height are dots; zeros mean 260 by 120.
	Width, Height int
}

// LogViewer colors lines by level, hides those under least, follows.
func LogViewer[V ui.ListValue[LogLine]](text string, lines V, least *ui.Signal[Level], o LogViewerOptions) ui.Element {
	need("LogViewer", text, "lines", lines)
	need("LogViewer", text, "least signal", least)
	k, read := pixel.K(), list[LogLine](lines)
	lowest := ui.NewMemo(func() Level {
		v := least.Get()
		if v < Debug || v > Error {
			panic(fmt.Sprintf("code: LogViewer level %d", v))
		}
		return v
	})
	shown := ui.NewMemoFunc(func() []LogLine {
		var out []LogLine
		for _, l := range read() {
			if l.Level < Debug || l.Level > Error {
				panic(fmt.Sprintf("code: LogViewer line %q has level %d", l.Text, l.Level))
			}
			if l.Level >= lowest.Get() {
				out = append(out, l)
			}
		}
		return out
	}, nil)
	shown.Peek()
	w, h := pixel.Or("LogViewer Width", o.Width, 260), pixel.Or("LogViewer Height", o.Height, 120)
	options := make([]input.Option, len(levels))
	for i, l := range levels {
		options[i] = input.Option{ID: l.name, Label: l.name}
	}
	chosen := ui.NewSignal(levels[lowest.Peek()].name)
	ui.Watch(lowest.Get, func(v, _ Level) { chosen.Set(levels[v].name) })
	scroll := ui.NewScrollState()
	root := ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(3)))
	return root.Children(func() {
		filter := input.Segmented(text, options, chosen)
		filter.OnChange(func() {
			for i, l := range levels {
				if l.name == chosen.Peek() {
					least.Set(Level(i))
				}
			}
			slog.Debug("8bit: log viewer", "label", text, "least", chosen.Peek())
			root.SetChanged()
		})
		layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well, Padding: 2}, func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(k.D(h))).Children(func() {
				layout.ScrollArea(scroll, layout.ScrollAreaOptions{Label: text, Follow: true}, func() {
					ui.Column().Style(style.Width(style.Fill)).Children(func() {
						pixel.For(shown, func(l LogLine) string { return l.ID }, func(l LogLine) { row(k, l) })
					})
				}).Style(style.Width(style.Fill), style.Height(style.Fill))
			})
		})
	})
}

// row is a line: time, level, words in its slot.
func row(k pixel.Kit, l LogLine) {
	lv, at := levels[l.Level], l.At.Format("15:04:05")
	ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(4))).Role(ui.RoleText).Label(at + " " + lv.name + " " + l.Text).Children(func() {
		head := ui.Box().Style(style.Size(k.D(56), style.Length(k.D(pixel.LineHeight))))
		pixel.Paint(k, head, func(g pixel.Canvas) {
			g.Micro(0, 4, at, pixel.Faint, 1)
			g.Micro(34, 4, lv.name, lv.slot, 1)
		}, nil)
		pixel.Text(l.Text, pixel.TextOptions{Slot: lv.slot, Wrap: true}).Style(style.Grow(1))
	})
}
