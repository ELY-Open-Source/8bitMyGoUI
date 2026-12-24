package feedback

import (
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type ContinuePromptOptions struct {
	// Seconds counts down; zero means 10.
	Seconds int
	// OnYes, OnNo and OnTimeout hear how it ended.
	OnYes, OnNo, OnTimeout func()
}

// ContinuePrompt asks CONTINUE? YES or NO, counting down.
func ContinuePrompt(o ContinuePromptOptions) ui.Element {
	k, c := pixel.K(), ui.Current()
	n := pixel.Or("ContinuePrompt Seconds", o.Seconds, 10)
	start, left := c.Now(), countdown(n)
	over := ui.NewSignal(false)
	// held is the number an answer stopped at.
	held := ui.NewSignal(-1)
	shown := func() string {
		if v := held.Get(); v >= 0 {
			return strconv.Itoa(v)
		}
		return strconv.Itoa(left.Get())
	}
	end := func(yes, no, timedOut bool, on func()) {
		held.Set(secondsLeft(n, start, c.Now()))
		over.Set(true)
		slog.Debug("8bit: continue prompt", "yes", yes, "no", no, "timed out", timedOut)
		if on != nil {
			on()
		}
	}
	timeout := func() {
		if !over.Peek() {
			end(false, false, true, o.OnTimeout)
		}
	}
	ui.Watch(left.Get, func(v, _ int) {
		if v == 0 {
			timeout()
		}
	})
	col := ui.Column().Role(ui.RoleGroup).Label(k.Msg("continue")).Style(style.Gap(k.D(6)), style.Align(style.Center))
	return col.Children(func() {
		text.ShadowText(k.Msg("continue"), text.ShadowTextOptions{Slot: pixel.Accent, Scale: 2})
		text.ShadowText(shown, text.ShadowTextOptions{Slot: pixel.Warn, Scale: 4})
		answers := []input.Option{{ID: "yes", Label: k.Msg("yes")}, {ID: "no", Label: k.Msg("no")}}
		input.ButtonGroup(answers, func(id string) {
			// An answer after the last second counts for nothing.
			if secondsLeft(n, start, c.Now()) == 0 {
				timeout()
			}
			switch {
			case over.Peek():
			case id == "yes":
				end(true, false, false, o.OnYes)
			default:
				end(false, true, false, o.OnNo)
			}
		}, input.ButtonGroupOptions{Label: k.Msg("continue")}).Disabled(over)
	})
}
