package account

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

// Stat is a number out of its most, as HP.
type Stat struct {
	Name       string
	Value, Max int
}

// Profile is a player as their card shows them.
type Profile struct {
	Name, Title string
	Level       int
	Stats       []Stat
}

type ProfileCardOptions struct {
	// Width is in dots; zero means 180.
	Width int
}

// ProfileCard shows a player: face, name, level, title and stats.
func ProfileCard(p Profile, o ProfileCardOptions) ui.Element {
	k := pixel.K()
	if p.Level < 1 {
		panic(fmt.Sprintf("account: ProfileCard level %d", p.Level))
	}
	w := pixel.Or("ProfileCard Width", o.Width, 180)
	// Columns fit the widest name and value, so bars align.
	nw, vw := 0, 0
	for _, s := range p.Stats {
		if s.Max < 1 || s.Value < 0 || s.Value > s.Max {
			panic(fmt.Sprintf("account: ProfileCard stat %+v", s))
		}
		nw, vw = max(nw, pixel.MicroWidth(s.Name)), max(vw, pixel.MicroWidth(fmt.Sprintf("%d/%d", s.Value, s.Max)))
	}
	bx, bw := nw+4, w-12-nw-vw-8
	card := layout.Panel(layout.PanelOptions{Style: pixel.Raised, Padding: 6}, func() {
		ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
			display.Avatar(p.Name, display.AvatarOptions{Scale: 2})
			ui.Column().Style(style.Gap(k.D(2))).Children(func() {
				text.ShadowText(p.Name, text.ShadowTextOptions{})
				caption(k, ui.NewMemo(func() string { return fmt.Sprintf("LV %d", p.Level) }), pixel.Accent)
				pixel.Text(p.Title, pixel.TextOptions{Slot: pixel.Faint})
			})
		})
		for _, s := range p.Stats {
			v := fmt.Sprintf("%d/%d", s.Value, s.Max)
			meter := ui.Box().Style(style.Width(k.D(w-12)), style.Height(k.D(9))).Role(ui.RoleMeter).Label(s.Name).Description(v)
			pixel.Paint(k, meter, func(g pixel.Canvas) {
				g.Micro(0, 2, s.Name, pixel.Faint, 1)
				g.Frame(bx, 1, bw, 7, pixel.Sunken, pixel.Well)
				// Floats, so huge stats cannot overflow.
				if n := int(float64(bw-4) * float64(s.Value) / float64(s.Max)); n > 0 {
					g.Rect(bx+2, 3, n, 3, pixel.Good)
				}
				g.Micro(g.W-pixel.MicroWidth(v), 2, v, pixel.Ink, 1)
			}, nil)
		}
	})
	return card.Style(style.Width(k.D(w)), style.Gap(k.D(4))).Role(ui.RoleGroup).Label(p.Name)
}
