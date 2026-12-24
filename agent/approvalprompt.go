package agent

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type ApprovalPromptOptions struct {
	// Danger follows: it inks the command and YES in Bad.
	Danger func() bool
	// Width is in dots; zero means 240.
	Width int
}

// ApprovalPrompt asks ALLOW SPELL? over a command: YES or NO.
func ApprovalPrompt[V ui.StringValue](text string, command V, onAllow, onDeny func(), o ApprovalPromptOptions) ui.Element {
	need("ApprovalPrompt", text, "command", command)
	need("ApprovalPrompt", text, "onAllow", onAllow)
	need("ApprovalPrompt", text, "onDeny", onDeny)
	k, read, danger := pixel.K(), pixel.Str(command), pixel.Flag(o.Danger)
	w := pixel.Or("ApprovalPrompt Width", o.Width, 240)
	ask, warn := k.Msg("allow_spell"), k.Msg("danger")
	// The command shows whole to readers, three lines to eyes.
	lines := ui.NewMemoFunc(func() []string {
		if read.Get() == "" {
			panic("agent: ApprovalPrompt has no command")
		}
		need := 28 + pixel.Measure(ask)
		if danger.Get() {
			need += 20 + pixel.Measure(warn)
		}
		if w < need {
			panic(fmt.Sprintf("agent: ApprovalPrompt Width %d is under %d", w, need))
		}
		return pixel.Wrap(read.Get(), w-20, 3)
	}, nil)
	answer := func(allowed bool, then func()) func() {
		return func() {
			slog.Debug("8bit: approval answered", "label", text, "allowed", allowed)
			then()
		}
	}
	panel := ui.Column().Style(style.Width(k.D(w)), style.Padding(k.D(6)), style.Gap(k.D(6))).Role(ui.RoleGroup).Label(text)
	pixel.Paint(k, panel, func(g pixel.Canvas) {
		g.Frame(0, 0, g.W, g.H, pixel.Double, pixel.Face)
	}, nil)
	panel.Children(func() {
		ui.Row().Style(style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
			sprite(k, icon.Robot, pixel.Ink)
			pixel.Text(ask, pixel.TextOptions{})
			pixel.Show(danger, func() {
				sprite(k, icon.Warning, pixel.Bad)
				pixel.Text(warn, pixel.TextOptions{Slot: pixel.Bad})
			})
		})
		well := sized(k, ui.Box(), func() int { return w - 12 }, func() int { return len(lines.Get())*pixel.LineHeight + 6 }).
			Role(ui.RoleText).Label(read)
		pixel.Paint(k, well, func(g pixel.Canvas) {
			ink := pixel.Ink
			if danger.Peek() {
				ink = pixel.Bad
			}
			g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
			for i, l := range lines.Peek() {
				g.Text(4, 3+i*pixel.LineHeight, l, ink, 1)
			}
		}, func() { lines.Get(); danger.Get() })
		ui.Row().Style(style.Gap(k.D(6))).Children(func() {
			yes := func() input.Variant {
				if danger.Get() {
					return input.Danger
				}
				return input.Primary
			}
			input.Button(k.Msg("yes"), answer(true, onAllow), input.ButtonOptions{Variant: yes})
			input.Button(k.Msg("no"), answer(false, onDeny), input.ButtonOptions{})
		})
	})
	return panel
}

// sprite is a 12-dot icon, unnamed, in ink.
func sprite(k pixel.Kit, sp *pixel.Sprite, ink pixel.Slot) {
	el := ui.Box().Style(style.Width(k.D(sp.W)), style.Height(k.D(sp.H))).Role(ui.RoleNone)
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Sprite(0, 0, sp, 0, ink, 1) }, nil)
}
