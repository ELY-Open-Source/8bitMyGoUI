package account

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

type LoginFormOptions struct {
	// Failures counts wrong tries; each new one shakes the form.
	Failures func() int
}

// shakes are the steps of a head shake, in dots.
var shakes = []int{-4, 4, -3, 3, -2, 2, -1, 1}

// shakeStep is how long one step of a shake shows.
const shakeStep = time.Second / 12

// LoginForm asks a name and password; the caller checks them.
func LoginForm(title string, name, password *ui.Signal[string], onSubmit func(), o LoginFormOptions) ui.Element {
	need("LoginForm", title, "name signal", name)
	need("LoginForm", title, "password signal", password)
	need("LoginForm", title, "onSubmit", onSubmit)
	k, c := pixel.K(), ui.Current()
	failures, failed := pixel.Flag(o.Failures), ui.NewSignal(false)
	// A shake starts at since; cue asks the clock again.
	var since time.Time
	cue := ui.NewSignal(0)
	now := pixel.At(func(now time.Time) time.Time {
		cue.Get()
		if n := now.Sub(since) / shakeStep; !since.IsZero() && int(n) < len(shakes) {
			return since.Add((n + 1) * shakeStep)
		}
		return now
	})
	dx := func() int {
		cue.Get()
		at := now.Get()
		if since.IsZero() || k.Reduce().Get() {
			return 0
		}
		if n := int(at.Sub(since) / shakeStep); n >= 0 && n < len(shakes) {
			return shakes[n]
		}
		return 0
	}
	box := ui.Box().Style(style.PaddingLeft(func() float32 { return k.D(4 - dx()) }), style.PaddingRight(func() float32 { return k.D(4 + dx()) }))
	// Never the name or password: only that someone tried.
	submit := func() {
		if name.Peek() != "" && password.Peek() != "" {
			slog.Debug("8bit: login form submitted", "label", title)
			onSubmit()
		}
	}
	edited := func() {
		failed.Set(false)
		box.SetChanged()
	}
	var editor ui.Element
	box.Children(func() {
		layout.Panel(layout.PanelOptions{Style: pixel.Raised, Padding: 6}, func() {
			text.ShadowText(title, text.ShadowTextOptions{})
			nm, _ := input.TextInput(k.Msg("name"), name, input.TextInputOptions{Placeholder: k.Msg("name"), Width: 140})
			nm.OnChange(edited)
			pw, ed := input.PasswordInput(k.Msg("password"), password, input.PasswordInputOptions{Placeholder: k.Msg("password"), Width: 140, OnSubmit: func(string) { submit() }})
			pw.OnChange(edited)
			editor = ed
			pixel.Show(failed, func() { pixel.Text(k.Msg("login_failed"), pixel.TextOptions{Slot: pixel.Bad}) })
			input.Button(k.Msg("login"), submit, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)}).
				Disabled(func() bool { return name.Get() == "" || password.Get() == "" })
		}).Style(style.Gap(k.D(5))).Role(ui.RoleGroup).Label(title)
	})
	seen, first := 0, true
	ui.Watch(failures.Get, func(n, _ int) {
		if n < 0 {
			panic(fmt.Sprintf("account: LoginForm %q has %d failures", title, n))
		}
		if !first {
			since = c.Now()
			cue.Set(cue.Peek() + 1)
		}
		if !first && n > seen {
			// A wrong try clears the password, naming no field.
			seen = n
			failed.Set(true)
			password.Set("")
			if !k.Inert().Peek() {
				editor.Focus()
			}
		}
		if first {
			seen, first = n, false
		}
	})
	return box
}
