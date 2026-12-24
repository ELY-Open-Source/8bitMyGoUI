package game

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// SkillButton shows a skill, its key and a cooldown wipe.
func SkillButton[V ui.FloatValue](text string, sprite *pixel.Sprite, key string, cooldown V, onClick func()) ui.Element {
	k := pixel.K()
	need("SkillButton", text, "non-nil cooldown", cooldown)
	need("SkillButton", text, "non-nil onClick", onClick)
	num := pixel.Num(cooldown)
	read := ui.NewMemo(func() float64 {
		v := num.Get()
		if sprite == nil || !(v >= 0 && v <= 1) || !pixel.MicroOK(key) {
			panic(fmt.Sprintf("game: SkillButton %q needs a sprite, a micro key %q, a cooldown in 0–1 (%v)", text, key, v))
		}
		return v
	})
	read.Peek()
	el := pixel.Shell(ui.ButtonBase().Label(text))
	el.OnClick(func() {
		if read.Peek() == 0 {
			slog.Debug("8bit: skill", "label", text)
			onClick()
		}
	})
	el.Description(func() string {
		if v := read.Get(); v > 0 {
			return strconv.Itoa(int(math.Ceil(v*100))) + "%"
		}
		return k.Msg("ready")
	})
	sized(k, el, func() int { return 24 }, func() int { return 24 })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st, cooldown := g.State(el), read.Peek()
		style := pixel.Raised
		if st.Press {
			style = pixel.Sunken
		}
		g.Frame(0, 0, 24, 24, style, pixel.Face)
		g.Sprite((24-sprite.W)/2, (24-sprite.H)/2, sprite, 0, pixel.Ink, 1)
		// The wipe clears from twelve, clockwise, as the cooldown ends.
		for y := 2; y < 22; y++ {
			for x := 2; x < 22; x++ {
				a := math.Atan2(float64(x)-11.5, 11.5-float64(y)) / (2 * math.Pi)
				if a < 0 {
					a++
				}
				if a >= 1-cooldown {
					g.Veil(x, y, 1, 1, pixel.Edge, 11)
				}
			}
		}
		kw := pixel.MicroWidth(key)
		g.Rect(1, 1, kw+3, 8, pixel.Lit)
		g.Micro(2, 2, key, pixel.Ink, 1)
		g.Finish(st)
	}, func() { read.Get() })
	return el
}
