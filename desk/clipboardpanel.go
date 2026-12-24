package desk

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ClipboardPanelOptions struct {
	// Width is in dots; zero means 200.
	Width int
	// OnCopy hears the clip copied back.
	OnCopy func(id string)
}

// Clip is a copied text.
type Clip struct{ ID, Text string }

// copied is the clip last copied and when.
type copied struct {
	id string
	at time.Time
}

// ClipboardPanel lists recent clips; a click copies one back.
func ClipboardPanel[V ui.ListValue[Clip]](text string, clips V, o ClipboardPanelOptions) ui.Element {
	k := pixel.K()
	id := func(c Clip) string { return c.ID }
	all := listed("ClipboardPanel", text, clips, id, func(list []Clip) {
		seen := map[string]bool{}
		for i, s := range list {
			if s.Text == "" || seen[s.Text] {
				panic(fmt.Sprintf("desk: ClipboardPanel clip %d is blank or twice", i))
			}
			seen[s.Text] = true
		}
	})
	w := pixel.Or("ClipboardPanel Width", o.Width, 200)
	last := ui.NewSignal(copied{})
	// COPIED! shows for two seconds on the clip copied.
	now := pixel.At(func(now time.Time) time.Time {
		if until := last.Get().at.Add(2 * time.Second); now.Before(until) {
			return until
		}
		return now
	})
	shown := ui.NewMemo(func() string {
		if now.Get().Before(last.Get().at.Add(2 * time.Second)) {
			return last.Get().id
		}
		return ""
	})
	return ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(2))).Role(ui.RoleList).Label(text).Children(func() {
		pixel.Show(func() bool { return len(all.Get()) == 0 }, func() {
			pixel.Text(k.Msg("empty"), pixel.TextOptions{Slot: pixel.Faint})
		})
		// Keyed by ID: new ones come in on top.
		pixel.For(all, id, func(clip Clip) {
			el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleButton).Label(clip.Text).Description(k.Msg("copy")))
			el.OnClick(func() {
				c := ui.Current()
				c.WriteClipboard(clip.Text)
				last.Set(copied{clip.ID, c.Now()})
				slog.Debug("8bit: clip copied", "label", text, "clip", clip.ID)
				if o.OnCopy != nil {
					o.OnCopy(clip.ID)
				}
			})
			line := strings.Join(strings.Fields(clip.Text), " ")
			el.Style(style.Width(style.Fill), style.Height(k.D(pixel.LineHeight+6)))
			pixel.Paint(k, el, func(g pixel.Canvas) {
				g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
				mark := ""
				if clip.ID == shown.Peek() {
					mark = k.Msg("copied")
					g.Text(g.W-4-pixel.Measure(mark), 3, mark, pixel.Good, 1)
				}
				g.Text(4, 3, pixel.Wrap(line, g.W-12-pixel.Measure(mark), 1)[0], pixel.Ink, 1)
				g.Finish(g.State(el))
			}, func() { shown.Get() })
		})
	})
}
