package chat

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type LinkPreviewOptions struct {
	// Width is in dots; zero means 200.
	Width int
	// OnClick runs once the url is opened.
	OnClick func()
}

// LinkPreview: thumbnail, title and site; a click opens url.
func LinkPreview(url, title, site string, o LinkPreviewOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	w := pixel.Or("LinkPreview Width", o.Width, 200)
	if w < 100 {
		panic("chat: a LinkPreview needs 100 dots")
	}
	lines := pixel.Wrap(title, w-56, 2)
	// The site sits under the title; the card fits both.
	sy := 4 + len(lines)*pixel.LineHeight
	h := max(40, sy+12)
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleLink).Label(title).Description(url))
	el.Style(style.Width(k.D(w)), style.Height(k.D(h)), style.Cursor(style.CursorPointer))
	el.OnClick(func() {
		c.OpenURL(url)
		slog.Debug("8bit: link opened", "url", url)
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		fill := pixel.Face
		if st.Hover {
			fill = pixel.Lit
		}
		g.Frame(0, 0, w, h, pixel.Window, fill)
		// The thumbnail is a placeholder: dithered, with a picture icon.
		g.Frame(4, 4, 40, 32, pixel.Sunken, pixel.Well)
		g.Dither(6, 6, 36, 28, pixel.Well, pixel.Shade, 4)
		g.Sprite(18, 14, icon.Image, 0, pixel.Faint, 1)
		for i, l := range lines {
			g.Text(50, 3+i*pixel.LineHeight, l, pixel.Ink, 1)
		}
		tag(g, 50, sy, line(site, w-56), pixel.Faint)
		g.Finish(st)
	}, nil)
	return el
}
