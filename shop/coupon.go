package shop

import (
	"log/slog"
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CouponOptions struct {
	// OnCopy hears the code going to the clipboard.
	OnCopy func()
}

// Coupon is a notched ticket: a deal, a code, COPY.
func Coupon(title, code string, o CouponOptions) ui.Element {
	k := pixel.K()
	if code == "" || title == "" {
		panic("shop: Coupon needs a code and a title")
	}
	c := ui.Current()
	row := ui.Row().Role(ui.RoleGroup).Label(title)
	row.Style(style.Padding(k.D(6), k.D(14)), style.Gap(k.D(8)), style.Align(style.Center), style.AlignSelf(style.Start))
	pixel.Paint(k, row, func(g pixel.Canvas) {
		// Row by row, leaving round notches at both ends.
		for y := range g.H {
			in := 0
			if dy := y - g.H/2; dy*dy < 36 {
				in = int(math.Sqrt(float64(36 - dy*dy)))
			}
			g.Rect(in, y, g.W-2*in, 1, pixel.Face)
			g.Dot(in, y, pixel.Edge)
			g.Dot(g.W-1-in, y, pixel.Edge)
		}
		g.HLine(0, 0, g.W, pixel.Edge)
		g.HLine(0, g.H-1, g.W, pixel.Edge)
	}, nil)
	// The button says COPIED! for two seconds.
	const shown = 2 * time.Second
	at := ui.NewSignal(time.Time{})
	now := pixel.At(func(now time.Time) time.Time {
		if t := at.Get(); !t.IsZero() {
			return t.Add(shown)
		}
		return now
	})
	label := func() string {
		if t, n := at.Get(), now.Get(); !t.IsZero() && n.Sub(t) < shown {
			return k.Msg("copied")
		}
		return k.Msg("copy")
	}
	return row.Children(func() {
		deal := ui.Column()
		deal.Style(style.Gap(k.D(2)))
		deal.Children(func() {
			pixel.Text(title, pixel.TextOptions{Slot: pixel.Bad, Scale: 2})
			box := ui.Box().Role(ui.RoleText).Label(code)
			box.Style(style.Width(k.D(pixel.Measure(code)+10)), style.Height(k.D(pixel.LineHeight+4)))
			pixel.Paint(k, box, func(g pixel.Canvas) {
				for x := 0; x < g.W; x += 3 {
					g.Rect(x, 0, 2, 1, pixel.Edge)
					g.Rect(x, g.H-1, 2, 1, pixel.Edge)
				}
				for y := 0; y < g.H; y += 3 {
					g.Rect(0, y, 1, 2, pixel.Edge)
					g.Rect(g.W-1, y, 1, 2, pixel.Edge)
				}
				g.Text(5, 2, code, pixel.Ink, 1)
			}, nil)
		})
		// A torn-here line between the deal and the button.
		tear := ui.Box().Style(style.Width(k.D(1)), style.Height(k.D(36)))
		pixel.Paint(k, tear, func(g pixel.Canvas) {
			for y := 0; y < g.H; y += 4 {
				g.Rect(0, y, 1, 2, pixel.Shade)
			}
		}, nil)
		input.Button(label, func() {
			c.WriteClipboard(code)
			at.Set(c.Now())
			// The code is a key; logs never see it.
			slog.Debug("8bit: coupon copied", "title", title)
			if o.OnCopy != nil {
				o.OnCopy()
			}
		}, input.ButtonOptions{Size: input.Small})
	})
}
