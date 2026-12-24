package agent

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Agent is a party member; its context window is HP.
type Agent struct {
	Name, Class string
	Level       int
	// Used and Window count context tokens.
	Used, Window int
}

type AgentCardOptions struct {
	// Portrait fits 12 dots square; zero means a robot.
	Portrait *pixel.Sprite
}

const cardW, cardH = 136, 48

// AgentCard is a party card: class, level, context as HP.
func AgentCard(a func() Agent, o AgentCardOptions) ui.Element {
	need("AgentCard", "", "a", a)
	k := pixel.K()
	face := portrait("AgentCard", o.Portrait)
	type card struct {
		Agent
		lv, hp string
	}
	now := ui.NewMemo(func() card {
		a := a()
		if a.Name == "" || a.Class == "" || a.Level < 1 || a.Window < 1 || a.Used < 0 || a.Used > a.Window {
			panic(fmt.Sprintf("agent: AgentCard %q, %q, LV %d, %d of %d tokens", a.Name, a.Class, a.Level, a.Used, a.Window))
		}
		lv := fmt.Sprintf(k.Msg("level"), a.Level)
		if pixel.Measure(lv) > cardW-40-28 {
			panic(fmt.Sprintf("agent: AgentCard level %d is too wide", a.Level))
		}
		return card{a, lv, tokens(a.Window-a.Used) + "/" + tokens(a.Window)}
	})
	el := ui.Box().Style(style.Width(k.D(cardW)), style.Height(k.D(cardH))).Role(ui.RoleImage).
		Label(func() string { return now.Get().Name }).
		Description(func() string {
			c := now.Get()
			return c.lv + " " + c.Class + ", " + k.Msg("hp") + " " + c.hp
		})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		a := now.Peek()
		left := a.Window - a.Used
		g.Frame(0, 0, cardW, cardH, pixel.Raised, pixel.Face)
		g.Frame(4, 10, 28, 28, pixel.Sunken, pixel.Well)
		g.Sprite(18-face.W, 24-face.H, face, 0, pixel.Ink, 2)
		x, tw := 36, cardW-40
		g.Text(x, 1, pixel.Wrap(a.Name, tw, 1)[0], pixel.Ink, 1)
		lvW := pixel.Measure(a.lv)
		g.Text(x, 15, pixel.Wrap(a.Class, tw-lvW-4, 1)[0], pixel.Faint, 1)
		g.Text(cardW-4-lvW, 15, a.lv, pixel.Ink, 1)
		g.Micro(x, 32, k.Msg("hp"), pixel.Ink, 1)
		g.Micro(cardW-4-pixel.MicroWidth(a.hp), 32, a.hp, pixel.Ink, 1)
		gauge(g, x, 38, tw, float64(left)/float64(a.Window), health(left, a.Window))
	}, func() { now.Get() })
	return el
}
