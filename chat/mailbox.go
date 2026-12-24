package chat

import (
	"log/slog"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Mail is a letter; Read opens its envelope.
type Mail struct {
	ID                  string
	From, Subject, Body string
	At                  time.Time
	Read                bool
}

type MailboxOptions struct {
	// Width and Height are dots; zeros mean 220 by 120.
	Width, Height int
	// OnOpen hears the mail opened.
	OnOpen func(id string)
}

// Mailbox lists envelopes; Enter or a double click opens.
func Mailbox(text string, mails *ui.Signal[[]Mail], selected *ui.Signal[string], o MailboxOptions) ui.Element {
	need("Mailbox", text, "mails signal", mails)
	need("Mailbox", text, "selected signal", selected)
	k := pixel.K()
	w := pixel.Or("Mailbox Width", o.Width, 220)
	room := w - 14 - 16 - 30
	name := func(m Mail) string {
		if !m.Read {
			return m.From + ": " + m.Subject + ", " + k.Msg("new_messages")
		}
		return m.From + ": " + m.Subject
	}
	id := func(m Mail) string { return m.ID }
	var root ui.Element
	lo := data.ListOptions[Mail]{Height: pixel.Or("Mailbox Height", o.Height, 120), OnSubmit: func(m Mail) {
		all := slices.Clone(mails.Peek())
		i := slices.IndexFunc(all, func(x Mail) bool { return x.ID == m.ID })
		if i < 0 {
			return
		}
		slog.Debug("8bit: mailbox opened", "label", text, "mail", m.ID)
		if !all[i].Read {
			all[i].Read = true
			mails.Set(all)
			root.SetChanged()
		}
		if o.OnOpen != nil {
			o.OnOpen(m.ID)
		}
	}}
	root = list(text, mails.Get, id, selected, w, lo, name, func(m Mail) {
		env, ink, from := icon.MailOpen, pixel.Faint, pixel.Faint
		if !m.Read {
			env, ink, from = icon.Mail, pixel.Accent, pixel.Ink
		}
		el := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(2*pixel.LineHeight)))
		pixel.Paint(k, el, func(g pixel.Canvas) {
			g.Sprite(0, 4, env, 0, ink, 1)
			g.Text(16, 0, line(m.From, room), from, 1)
			g.Text(16, pixel.LineHeight, line(m.Subject, room+28), pixel.Faint, 1)
			t := clock(m.At)
			g.Micro(g.W-pixel.MicroWidth(t)-2, 3, t, pixel.Faint, 1)
		}, nil)
	})
	return root
}
