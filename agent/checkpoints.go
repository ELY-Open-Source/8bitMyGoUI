package agent

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Checkpoint is a save point to go back to.
type Checkpoint struct {
	ID, Name string
	At       time.Time
}

type CheckpointsOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

// Checkpoints lists save points, the newest aglow; RESTORE goes back.
func Checkpoints[V ui.ListValue[Checkpoint]](text string, points V, onRestore func(id string), o CheckpointsOptions) ui.Element {
	need("Checkpoints", text, "points", points)
	need("Checkpoints", text, "onRestore", onRestore)
	k := pixel.K()
	read, _ := listed[Checkpoint](points)
	list := ui.NewMemoFunc(func() []Checkpoint {
		list, seen := read(), map[string]bool{}
		for i, p := range list {
			if p.Name == "" || p.At.IsZero() || seen[p.Name] {
				panic(fmt.Sprintf("agent: Checkpoints point %d %q is blank, undated or twice", i, p.Name))
			}
			seen[p.Name] = true
		}
		return list
	}, nil)
	newest := ui.NewMemo(func() (id string) {
		var at time.Time
		for _, p := range list.Get() {
			if at.Before(p.At) {
				id, at = p.ID, p.At
			}
		}
		return id
	})
	w := pixel.Or("Checkpoints Width", o.Width, 240)
	// Names and times need room beside the crystal and RESTORE.
	if need := 12 + 4 + 96 + 4 + pixel.Measure(k.Msg("restore")) + 8; w < need {
		panic(fmt.Sprintf("agent: Checkpoints Width %d is under %d", w, need))
	}
	col := ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	col.Children(func() {
		pixel.Show(func() bool { return len(list.Get()) == 0 }, func() {
			pixel.Text(k.Msg("empty"), pixel.TextOptions{Slot: pixel.Faint})
		})
		// Keyed by ID: points come and go.
		pixel.For(list, func(p Checkpoint) string { return p.ID }, func(p Checkpoint) {
			ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(4)), style.Align(style.Center)).Children(func() {
				glow := ui.NewMemo(func() bool { return newest.Get() == p.ID })
				crystal := ui.Box().Style(style.Width(k.D(12)), style.Height(k.D(12))).Role(ui.RoleNone)
				pixel.Paint(k, crystal, func(g pixel.Canvas) {
					if !glow.Peek() {
						g.Sprite(0, 0, icon.Crystal, 0, pixel.Info, 1)
						return
					}
					// The newest save point shimmers in Magic and Accent.
					g.Sprite(0, 0, icon.Crystal, 0, pixel.Cycle([]pixel.Slot{pixel.Magic, pixel.Accent}, g.Step(4))[0], 1)
				}, func() { glow.Get() })
				ui.Column().Style(style.Grow(1)).Children(func() {
					pixel.Text(p.Name, pixel.TextOptions{Wrap: true, MaxLines: 1})
					datetime.RelativeTime(p.At, datetime.RelativeTimeOptions{})
				})
				input.Button(k.Msg("restore"), func() {
					slog.Debug("8bit: checkpoint restored", "label", text, "name", p.Name)
					onRestore(p.ID)
				}, input.ButtonOptions{Size: input.Small, Label: k.Msg("restore") + " " + p.Name})
			})
		})
	})
	return col
}
