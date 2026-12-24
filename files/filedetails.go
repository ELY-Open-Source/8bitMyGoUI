package files

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FileDetailsOptions struct {
	// Width is in dots; zero means 220.
	Width int
}

// FileDetails shows a file's icon, name, kind, size and dates.
func FileDetails(f func() File, o FileDetailsOptions) ui.Element {
	needPart("FileDetails", "file", f)
	k := pixel.K()
	file := ui.NewMemo(func() File {
		v := f()
		check("FileDetails", v)
		return v
	})
	ui.Effect(func() { file.Get() })
	file.Peek()
	col := ui.Column().Style(s.Width(k.D(pixel.Or("FileDetails Width", o.Width, 220))), s.Gap(k.D(6))).
		Role(ui.RoleGroup).Label(func() string { return file.Get().Name })
	col.Children(func() {
		pixel.Dynamic(func() {
			v := file.Get()
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
				FileIcon(v.Kind, FileIconOptions{Scale: 3})
				pixel.Text(v.Name, pixel.TextOptions{Wrap: true, MaxLines: 2}).Style(s.Grow(1))
			})
			data.DescriptionList([][2]string{
				{k.Msg("kind"), k.Msg(look(v.Kind).msg)},
				{k.Msg("size"), size(v.Size) + " (" + grouped(v.Size) + " B)"},
				{k.Msg("created"), when(v.Created)},
				{k.Msg("modified"), when(v.Modified)},
			}, func(p [2]string) string { return p[0] }, data.DescriptionListOptions{TermWidth: 64})
		})
	})
	return col
}

// when is a date and time, or a dash.
func when(t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format("2006-01-02 15:04")
}

// grouped writes n with commas between thousands.
func grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
