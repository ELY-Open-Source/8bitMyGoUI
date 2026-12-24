package code

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CrashScreenOptions struct {
	// Width is in dots; zero means 260.
	Width int
	// OnContinue hears CONTINUE.
	OnContinue func()
}

// CrashScreen frames an error and its stack; CONTINUE goes on.
func CrashScreen[E ui.StringValue, S ui.ListValue[string]](err E, stack S, o CrashScreenOptions) ui.Element {
	need("CrashScreen", "", "error", err)
	need("CrashScreen", "", "stack", stack)
	k, read, frames := pixel.K(), pixel.Str(err), list[string](stack)
	said := ui.NewMemo(func() string {
		s := read.Get()
		if s == "" {
			panic("code: CrashScreen needs an error")
		}
		return s
	})
	said.Peek()
	ink := func(p *pixel.Palette) pixel.Slot { _, ink, _ := dark(p); return ink }
	dim := func(p *pixel.Palette) pixel.Slot { _, _, dim := dark(p); return dim }
	root := ui.Column().Style(style.Width(k.D(pixel.Or("CrashScreen Width", o.Width, 260))), style.Padding(k.D(8)), style.Gap(k.D(4))).
		Role(ui.RoleGroup).Label(k.Msg("game_over"))
	pixel.Paint(k, root, func(g pixel.Canvas) {
		body, _, _ := dark(k.Palette().Peek())
		g.Rect(0, 0, g.W, g.H, body)
		// The red frame blinks each second, as the guru's did.
		if g.Step(4)%4 < 2 {
			g.Rect(0, 0, g.W, 3, pixel.Bad)
			g.Rect(0, g.H-3, g.W, 3, pixel.Bad)
			g.Rect(0, 0, 3, g.H, pixel.Bad)
			g.Rect(g.W-3, 0, 3, g.H, pixel.Bad)
		}
	}, func() { said.Get() })
	return root.Children(func() {
		pixel.Text(k.Msg("game_over"), pixel.TextOptions{Slot: pixel.Bad})
		pixel.Text(said, pixel.TextOptions{Pick: ink, Wrap: true})
		pixel.Dynamic(func() {
			for _, f := range frames() {
				pixel.Text("  "+f, pixel.TextOptions{Pick: dim, MaxLines: 1})
			}
		})
		ui.Row().Style(style.Padding(k.D(4), 0, 0, 0)).Children(func() {
			input.Button(k.Msg("continue"), func() {
				slog.Debug("8bit: crash screen continue", "error", said.Peek())
				if o.OnContinue != nil {
					o.OnContinue()
				}
			}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
		})
	})
}
