package files

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Access is what a link lets its holder do.
type Access int

const (
	CanView Access = iota
	CanComment
	CanEdit
)

type SharePanelOptions struct {
	// Width is in dots; zero means 220.
	Width int
	// OnCopy hears that the link was copied.
	OnCopy func()
}

// SharePanel shows a link to copy and its access.
func SharePanel[L ui.StringValue](text string, link L, access *ui.Signal[Access], o SharePanelOptions) ui.Element {
	need("SharePanel", text, "link", link)
	need("SharePanel", text, "access signal", access)
	k, raw := pixel.K(), pixel.Str(link)
	url := ui.NewMemo(func() string {
		v, a := raw.Get(), access.Get()
		if v == "" || a < CanView || a > CanEdit {
			panic(fmt.Sprintf("files: SharePanel link of %d bytes, access %d", len(v), a))
		}
		return v
	})
	ui.Effect(func() { url.Get() })
	url.Peek()
	// Segmented chooses by ID: an access's number.
	choice := ui.NewSignal(strconv.Itoa(int(access.Peek())))
	ui.Watch(access.Get, func(a, _ Access) { choice.Set(strconv.Itoa(int(a))) })
	var levels []input.Option
	for i, l := range strings.Fields(k.Msg("access_levels")) {
		levels = append(levels, input.Option{ID: strconv.Itoa(i), Label: l})
	}
	// The button says COPIED! for two seconds.
	at := ui.NewSignal(time.Time{})
	clock := pixel.At(func(time.Time) time.Time { return at.Get().Add(2 * time.Second) })
	col := ui.Column().Style(s.Width(k.D(pixel.Or("SharePanel Width", o.Width, 220))), s.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	col.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			// The link is cut to fit; readers hear it whole.
			field := ui.Box().Style(s.Grow(1), s.Height(k.D(pixel.LineHeight+4))).Role(ui.RoleText).Label(k.Msg("link")).Description(url.Get)
			pixel.Paint(k, field, func(g pixel.Canvas) {
				shown := pixel.Wrap(url.Peek(), max(0, g.W-6), 1)[0]
				g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
				g.Clip(2, 0, g.W-4, g.H, func() { g.Text(3, 2, shown, pixel.Ink, 1) })
			}, func() { url.Get() })
			label := func() string {
				now, from := clock.Get(), at.Get()
				if !from.IsZero() && now.Sub(from) < 2*time.Second {
					return k.Msg("copied")
				}
				return k.Msg("copy")
			}
			input.Button(label, func() {
				c := ui.Current()
				c.WriteClipboard(url.Peek())
				at.Set(c.Now())
				// A share link is a key; it never reaches logs.
				slog.Debug("8bit: share panel", "label", text, "copied", true, "access", access.Peek())
				if o.OnCopy != nil {
					o.OnCopy()
				}
			}, input.ButtonOptions{Size: input.Small})
		})
		seg := input.Segmented(k.Msg("access"), levels, choice)
		seg.OnChange(func() {
			i := slices.IndexFunc(levels, func(l input.Option) bool { return l.ID == choice.Peek() })
			if i < 0 {
				return
			}
			access.Set(Access(i))
			slog.Debug("8bit: share panel", "label", text, "copied", false, "access", Access(i))
			col.SetChanged()
		})
	})
	return col
}
