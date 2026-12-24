package desk

import (
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type RunDialogOptions struct {
	// Width is in dots; zero means 240.
	Width int
	// OnCancel hears CANCEL, the close box or Escape.
	OnCancel func()
}

// RunDialog asks for a program: OK runs, CANCEL quits.
func RunDialog(text string, value *ui.Signal[string], onSubmit func(text string), o RunDialogOptions) ui.Element {
	k := pixel.K()
	need(value != nil, "RunDialog", text, "non-nil value signal")
	need(onSubmit != nil, "RunDialog", text, "non-nil onSubmit")
	w := pixel.Or("RunDialog Width", o.Width, 240)
	open := k.Msg("open_label")
	win := ui.Column().Style(style.Width(k.D(w)), style.Padding(k.D(3)), style.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	blank := ui.NewMemo(func() bool { return strings.TrimSpace(value.Get()) == "" })
	log := func(submitted bool) {
		slog.Debug("8bit: run dialog", "label", text, "runes", utf8.RuneCountInString(value.Peek()), "submitted", submitted)
	}
	submit := func() {
		if strings.TrimSpace(value.Peek()) != "" {
			log(true)
			onSubmit(value.Peek())
		}
	}
	cancel := func() {
		log(false)
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}
	// Escape quits from anywhere inside, as CANCEL does.
	win.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyEscape || k.Inert().Get() {
			return false
		}
		cancel()
		return true
	})
	pixel.Paint(k, win, func(g pixel.Canvas) {
		g.Frame(0, 0, g.W, g.H, pixel.Raised, pixel.Face)
	}, nil)
	return win.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
			bar := ui.Box().Style(style.Grow(1), style.Height(k.D(pixel.LineHeight+2))).Role(ui.RoleNone)
			pixel.Paint(k, bar, func(g pixel.Canvas) {
				barLook(g, k.Msg("run"), win.FocusWithin())
			}, func() { win.FocusWithin() })
			input.IconButton(pixel.Fixed(icon.Close), k.Msg("close"), cancel, input.IconButtonOptions{Size: input.Small})
		})
		ui.Row().Style(style.Gap(k.D(6)), style.Padding(0, k.D(4)), style.Align(style.Center)).Children(func() {
			art := ui.Box().Style(style.Width(k.D(24)), style.Height(k.D(24))).Role(ui.RoleNone)
			pixel.Paint(k, art, func(g pixel.Canvas) { g.Sprite(0, 0, icon.Terminal, 0, pixel.Ink, 2) }, nil)
			ui.Box().Style(style.Width(k.D(w - 44))).Children(func() {
				pixel.Text(k.Msg("run_prompt"), pixel.TextOptions{Wrap: true, MaxLines: 2})
			})
		})
		ui.Row().Style(style.Gap(k.D(4)), style.Padding(0, k.D(4)), style.Align(style.Center)).Children(func() {
			// The field carries the name; this is for eyes.
			tag := ui.Box().Style(style.Width(k.D(pixel.Measure(open))), style.Height(k.D(pixel.LineHeight))).Role(ui.RoleNone)
			pixel.Paint(k, tag, func(g pixel.Canvas) { g.Text(0, 0, open, pixel.Ink, 1) }, nil)
			field, _ := input.TextInput(open, value, input.TextInputOptions{Width: w - 16 - pixel.Measure(open), OnSubmit: func(string) { submit() }})
			field.OnChange(func() {
				slog.Debug("8bit: run dialog typed", "label", text, "runes", utf8.RuneCountInString(value.Peek()))
				win.SetChanged()
			})
		})
		ui.Row().Style(style.Gap(k.D(6)), style.Padding(0, k.D(4), k.D(4), 0), style.AlignSelf(style.End)).Children(func() {
			ok := input.Button(k.Msg("ok"), submit, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
			ok.Disabled(blank)
			pixel.Park(ok, blank.Get)
			input.Button(k.Msg("cancel"), cancel, input.ButtonOptions{})
		})
	})
}
