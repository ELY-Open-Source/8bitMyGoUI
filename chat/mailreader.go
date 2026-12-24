package chat

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type MailReaderOptions struct {
	// Width is in dots; zero means 220.
	Width int
}

// MailReader shows a mail's headers, a rule, its body.
func MailReader(m Mail, o MailReaderOptions) ui.Element {
	k := pixel.K()
	w := pixel.Or("MailReader Width", o.Width, 220)
	return ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(4))).Children(func() {
		head := [][2]string{{k.Msg("from"), m.From}, {k.Msg("subject"), m.Subject}, {k.Msg("date"), m.At.Format("2006-01-02 15:04")}}
		data.DescriptionList(head, func(p [2]string) string { return p[0] }, data.DescriptionListOptions{TermWidth: 50})
		sep := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(3)))
		pixel.Paint(k, sep, func(g pixel.Canvas) { g.HLine(0, 1, g.W, pixel.Edge) }, nil)
		para(k, m.Body, w, 0, pixel.Ink)
	})
}
