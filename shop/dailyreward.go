package shop

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// An open chest, its lid up and its gold showing.
var openChest = pixel.MustSprite(`
		..eeeeeeee..
		.esslsslsse.
		.esssssssse.
		.eeeeeeeeee.
		.eyyyyylyye.
		.eylyyyyyye.
		.eeeeyyeeee.
		.essseyesse.
		.esssssssse.
		.esssssssse.
		.eeeeeeeeee.
		............`)

const dayW, dayH = 44, 2*pixel.LineHeight + 28

// DailyReward lines up seven chests; today's can be claimed.
func DailyReward(text string, today int, claimed *ui.Signal[[]bool]) ui.Element {
	need("DailyReward", text, claimed != nil, "claimed")
	k := pixel.K()
	if today < 1 || today > 7 {
		panic(fmt.Sprintf("shop: DailyReward day %d of %d marks", today, len(claimed.Peek())))
	}
	marks := ui.NewMemo(func() (marks [7]bool) {
		got := claimed.Get()
		if len(got) != 7 {
			panic(fmt.Sprintf("shop: DailyReward day %d of %d marks", today, len(got)))
		}
		for i := today; i < 7; i++ {
			if got[i] {
				panic(fmt.Sprintf("shop: DailyReward day %d is claimed before it came", i+1))
			}
		}
		copy(marks[:], got)
		return marks
	})
	said := func() string {
		out := make([]string, 7)
		for i, got := range marks.Get() {
			state := k.Msg("locked")
			switch {
			case got:
				state = k.Msg("claimed")
			case i < today-1:
				state = k.Msg("missed")
			case i == today-1:
				state = k.Msg("today")
			}
			out[i] = fmt.Sprintf(k.Msg("day_n"), i+1) + " " + state
		}
		return strings.Join(out, ", ")
	}
	done := func() bool { return marks.Get()[today-1] }
	root := ui.Column().Role(ui.RoleGroup).Label(text).Description(said)
	root.Style(style.Gap(k.D(6)), style.Align(style.Center))
	return root.Children(func() {
		week := ui.Box().Style(style.Width(k.D(7*dayW+6*4)), style.Height(k.D(dayH)))
		pixel.Paint(k, week, func(g pixel.Canvas) {
			marks := marks.Peek()
			for i := range 7 {
				x, day := i*(dayW+4), fmt.Sprintf(k.Msg("day_n"), i+1)
				g.Frame(x, 0, dayW, dayH, pixel.Raised, pixel.Face)
				g.Text(x+(dayW-pixel.Measure(day))/2, 3, day, pixel.Faint, 1)
				cx, cy := x+(dayW-24)/2, pixel.LineHeight+6
				switch {
				case marks[i]:
					g.Sprite(cx, cy, openChest, 0, pixel.Ink, 2)
					g.Sprite(x+dayW-14, dayH-14, icon.Check, 0, pixel.Good, 1)
				case i == today-1:
					// Today's chest glows, ringing on 4 fps steps.
					ring := pixel.Accent
					if g.Step(4)%2 == 1 {
						ring = pixel.AccentLit
					}
					g.Rect(x, 0, dayW, 2, ring)
					g.Rect(x, dayH-2, dayW, 2, ring)
					g.Sprite(cx, cy, icon.Chest, 0, pixel.Ink, 2)
				default:
					// Missed and later days stand in shadow.
					g.Silhouette(cx, cy, icon.Chest, 0, pixel.Shade, 2)
					if i >= today {
						g.Sprite(x+dayW-14, dayH-14, icon.Lock, 0, pixel.Faint, 1)
					}
				}
			}
		}, func() { marks.Get() })
		claim := input.Button(k.Msg("claim"), func() {
			if marks.Peek()[today-1] {
				return
			}
			next := slices.Clone(claimed.Peek())
			next[today-1] = true
			claimed.Set(next)
			slog.Debug("8bit: daily reward", "label", text, "day", today)
			root.SetChanged()
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)}).Disabled(done)
		pixel.Park(claim, done)
		pixel.Show(done, func() {
			pixel.Text(k.Msg("see_you"), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
