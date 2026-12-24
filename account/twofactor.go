package account

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type TwoFactorOptions struct {
	// Period is a code's life; zero means 30 s.
	Period time.Duration
	// OnSubmit hears the code as the sixth box fills.
	OnSubmit func(code string)
}

// TwoFactor takes a six-digit code; a bar drains its period.
func TwoFactor(text string, code *ui.Signal[string], o TwoFactorOptions) ui.Element {
	need("TwoFactor", text, "code signal", code)
	k := pixel.K()
	period := o.Period
	if period == 0 {
		period = 30 * time.Second
	}
	bad := func(s string) {
		if period < time.Second || len(s) > 6 || strings.Trim(s, "0123456789") != "" {
			panic(fmt.Sprintf("account: TwoFactor code of %d runes, period %v", len(s), period))
		}
	}
	bad("")
	ui.Watch(code.Get, func(s, _ string) { bad(s) })
	// The bar spans the boxes, not the parent.
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Gap(k.D(4)))
	// The code never reaches the log, only its length.
	log := func(submitted bool) {
		slog.Debug("8bit: two factor", "label", text, "length", len(code.Peek()), "submitted", submitted)
	}
	root.Children(func() {
		// PinInput takes typing, paste and Backspace.
		pin := input.PinInput(text, code, input.PinInputOptions{Length: 6, OnComplete: func(s string) {
			log(true)
			if o.OnSubmit != nil {
				o.OnSubmit(s)
			}
		}})
		pin.OnChange(func() {
			log(false)
			root.SetChanged()
		})
		now := pixel.At(func(now time.Time) time.Time { return now.Truncate(time.Second).Add(time.Second) })
		left := func() string { return fmt.Sprintf("%d s", secondsLeft(now.Get(), period)) }
		bar := ui.Box().Style(style.Width(style.Fill), style.Height(k.D(6))).Role(ui.RoleProgress).Label(k.Msg("time_left")).Description(left)
		pixel.Paint(k, bar, func(g pixel.Canvas) {
			// The bar drains on 4 fps steps of the clock.
			rest := period - time.Duration(g.Busy(4))*(time.Second/4)%period
			fill := pixel.Good
			switch {
			case rest <= 5*time.Second:
				fill = pixel.Bad
			case rest <= 10*time.Second:
				fill = pixel.Warn
			}
			g.Frame(0, 0, g.W, 6, pixel.Sunken, pixel.Well)
			// Floats, so long periods cannot overflow.
			g.Rect(2, 2, int(float64(g.W-4)*float64(rest)/float64(period)), 2, fill)
		}, func() { now.Get() })
	})
	return root
}

// secondsLeft rounds up the time left in now's period, epoch-aligned.
func secondsLeft(now time.Time, period time.Duration) int64 {
	left := period - time.Duration(now.UnixNano()%int64(period))
	// left is at least 1 ns; this form cannot overflow.
	return int64(1 + (left-1)/time.Second)
}
