package layout

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type SectionOptions struct {
	// Gap is between children; zero means 4.
	Gap int
}

// Section titles a group inside a dotted rule.
func Section[L ui.StringValue](title L, o SectionOptions, children func()) ui.Element {
	given("Section", "", "title", title)
	k, name := pixel.K(), pixel.Str(title)
	given("Section", name.Peek(), "children", children)
	root := ui.Column().Role(ui.RoleGroup).Label(name).Style(s.Gap(k.D(pixel.Or("Section Gap", o.Gap, 4))))
	return root.Children(func() {
		head := ui.Box().Style(s.Width(s.Fill), s.Height(k.D(pixel.LineHeight)))
		pixel.Paint(k, head, func(g pixel.Canvas) {
			up := strings.ToUpper(name.Peek())
			mid, tw := pixel.LineHeight/2, pixel.Measure(up)
			g.Checker(0, mid, 6, 1, pixel.Faint)
			g.Text(10, 0, up, pixel.Ink, 1)
			g.Checker(14+tw, mid, g.W-14-tw, 1, pixel.Faint)
		}, func() { name.Get() })
		children()
	})
}
