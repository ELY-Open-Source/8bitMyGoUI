package account

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var levels = []string{"easy", "normal", "hard", "nightmare"}

// DifficultySelect picks EASY to NIGHTMARE, a skull a step.
func DifficultySelect(text string, chosen *ui.Signal[int]) ui.Element {
	need("DifficultySelect", text, "chosen signal", chosen)
	k := pixel.K()
	watchChoice("DifficultySelect", func() (int, int) { return chosen.Get(), len(levels) })
	// Arrows choose at once; the cursor is the choice.
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 1, N: len(levels), W: 140, H: 16} }, chosen, nil)
	el.Description(func() string { return fmt.Sprintf("%s, %d", k.Msg(levels[chosen.Get()]), chosen.Get()+1) })
	el.OnChange(func() { slog.Debug("8bit: difficulty", "label", text, "level", levels[chosen.Peek()]) })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		at := chosen.Peek()
		for i, l := range levels {
			y, ink := i*16, pixel.Ink
			if i == len(levels)-1 {
				ink = pixel.Bad
			}
			if i == at {
				g.Text(2, y+2, "▶", pixel.Accent, 1)
			}
			g.Text(14, y+2, k.Msg(l), ink, 1)
			for s := range i + 1 {
				g.Sprite(140-14*(s+1), y+2, icon.Skull, 0, ink, 1)
			}
		}
		g.Finish(g.State(el))
	}, func() { chosen.Get() })
	return el
}
