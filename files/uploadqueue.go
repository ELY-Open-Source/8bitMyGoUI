package files

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/feedback"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Upload is a file on its way up.
type Upload struct {
	// ID is unique in the queue; it keys the row.
	ID string
	// Name is unique in the queue.
	Name string
	Kind Kind
	// Sent and Size are bytes; Sent reaches Size when done.
	Sent, Size int64
	Failed     bool
}

type UploadQueueOptions struct {
	// Width is in dots; zero means 240.
	Width int
	// OnCancel hears the ID whose ✕ was pressed.
	OnCancel func(id string)
}

// UploadQueue lists uploads with progress; ✕ cancels one.
func UploadQueue[V ui.ListValue[Upload]](text string, ups V, o UploadQueueOptions) ui.Element {
	need("UploadQueue", text, "uploads", ups)
	k := pixel.K()
	w := pixel.Or("UploadQueue Width", o.Width, 240)
	// ✕, icon and gaps take 40 dots, plus the percent.
	bar := w - 44 - pixel.MicroWidth("100%")
	if bar < 8 {
		panic(fmt.Sprintf("files: UploadQueue Width %d leaves a %d-dot bar", w, bar))
	}
	list := checked(reader[Upload](ups), func(all []Upload) {
		names := map[string]bool{}
		for _, u := range all {
			look(u.Kind)
			if u.Name == "" || names[u.Name] || u.Size <= 0 || u.Sent < 0 || u.Sent > u.Size {
				panic(fmt.Sprintf("files: UploadQueue %q, twice %v, sent %d of %d", u.Name, names[u.Name], u.Sent, u.Size))
			}
			names[u.Name] = true
		}
	})
	col := ui.Column().Style(s.Width(k.D(w)), s.Gap(k.D(4))).Role(ui.RoleList).Label(text)
	col.Children(func() {
		id := func(u Upload) string { return u.ID }
		// Rows go by ID, so progress keeps the focus.
		ids := ui.NewMemoFunc(func() []string {
			var out []string
			for _, u := range list.Get() {
				out = append(out, u.ID)
			}
			return out
		}, slices.Equal[[]string])
		pixel.For(ids, func(v string) string { return v }, func(v string) {
			uploadRow(k, byID(list, id, v), bar, func() {
				at := slices.IndexFunc(list.Peek(), func(u Upload) bool { return u.ID == v })
				slog.Debug("8bit: upload canceled", "label", text, "upload", at)
				if o.OnCancel != nil {
					o.OnCancel(v)
				}
			})
		})
	})
	return col
}

// uploadRow is one upload: icon, name, bar and ✕.
func uploadRow(k pixel.Kit, u *ui.Memo[Upload], bar int, cancel func()) {
	done := ui.NewMemo(func() bool { return u.Get().Sent == u.Get().Size && !u.Get().Failed })
	name := ui.NewMemo(func() string { return u.Get().Name })
	ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Role(ui.RoleListItem).Children(func() {
		pixel.DynamicOn(func() Kind { return u.Get().Kind }, func(kind Kind) { FileIcon(kind, FileIconOptions{}) })
		ui.Column().Style(s.Grow(1), s.Gap(k.D(1))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Children(func() {
				pixel.Text(name, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(s.Grow(1))
				pixel.Show(func() bool { return u.Get().Failed }, func() {
					pixel.Text(k.Msg("failed"), pixel.TextOptions{Slot: pixel.Bad})
				})
				pixel.Show(done, func() { pixel.Text(k.Msg("done"), pixel.TextOptions{Slot: pixel.Good}) })
			})
			type look struct {
				name    string
				percent bool
			}
			pixel.DynamicOn(func() look { return look{name.Get(), !done.Get() && !u.Get().Failed} }, func(l look) {
				sent := func() float64 { return float64(u.Get().Sent) / float64(u.Get().Size) }
				feedback.Progress(l.name, sent, feedback.ProgressOptions{Width: bar, Percent: l.percent})
			})
		})
		// A finished upload has nothing left to cancel.
		pixel.Show(done, func() {
			check := ui.Box().Style(s.Width(k.D(16)), s.Height(k.D(16)))
			pixel.Paint(k, check, func(g pixel.Canvas) { g.Sprite(2, 2, icon.Check, 0, pixel.Good, 1) }, nil)
		}, func() {
			input.IconButton(func() *pixel.Sprite { return icon.Close }, func() string { return k.Msg("cancel") + " " + name.Get() },
				cancel, input.IconButtonOptions{Size: input.Small})
		})
	})
}
