package files

import (
	"fmt"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FileIconOptions struct {
	// Scale is 1–4; zero means 1.
	Scale int
}

// FileIcon draws a kind: a folder or a dog-eared page.
func FileIcon(kind Kind, o FileIconOptions) ui.Element {
	k := pixel.K()
	ka := look(kind)
	s := pixel.Or("FileIcon Scale", o.Scale, 1)
	if s > 4 {
		panic(fmt.Sprintf("files: FileIcon Scale %d is past 4", s))
	}
	el := ui.Box().Style(sty.Width(k.D(12*s)), sty.Height(k.D(12*s))).Role(ui.RoleImage).Label(k.Msg(ka.msg))
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Sprite(0, 0, ka.art, 0, pixel.Ink, s) }, nil)
	return el
}
