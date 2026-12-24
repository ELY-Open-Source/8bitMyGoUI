package account

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// symbols are what an old cartridge password is spelled with.
const symbols = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!?-."

type PasswordGridOptions struct {
	// Length is the password's symbols, 4–24; zero means 12.
	Length int
	// OnSubmit hears END on a full password.
	OnSubmit func(password string)
}

// PasswordGrid spells password by picking symbols from a grid.
func PasswordGrid(text string, password *ui.Signal[string], o PasswordGridOptions) ui.Element {
	need("PasswordGrid", text, "password signal", password)
	k := pixel.K()
	n := pixel.Or("PasswordGrid Length", o.Length, 12)
	bad := func(s string) {
		if n < 4 || n > 24 || len(s) > n || strings.Trim(s, symbols) != "" {
			panic(fmt.Sprintf("account: PasswordGrid of %d symbols holds %d bad or extra", n, len(s)))
		}
	}
	bad("")
	ui.Watch(password.Get, func(s, _ string) { bad(s) })
	root := ui.Column().Style(style.Gap(k.D(5))).Role(ui.RoleGroup).Label(text)
	// Lengths only: the password stays off the log.
	edit := func(s string) {
		password.Set(s)
		slog.Debug("8bit: password grid", "label", text, "length", len(s), "submitted", false)
		root.SetChanged()
	}
	back := func() {
		if s := password.Peek(); s != "" {
			edit(s[:len(s)-1])
		}
	}
	cur := ui.NewSignal(0)
	root.Children(func() {
		count := func() string { return fmt.Sprintf("%s %d/%d", text, len(password.Get()), n) }
		blanks := ui.Box().Style(style.Width(k.D(n*9+(n-1)/4*4)), style.Height(k.D(13))).Role(ui.RoleText).Label(count).Description(password)
		pixel.Paint(k, blanks, func(g pixel.Canvas) {
			typed := password.Peek()
			// Blanks in fours, as the old screens printed them.
			for i := range n {
				x, line := i*9+i/4*4, pixel.Faint
				if i < len(typed) {
					g.Micro(x+2, 4, typed[i:i+1], pixel.Ink, 1)
				}
				if i == len(typed) {
					line = pixel.Accent
				}
				g.HLine(x+1, 11, 6, line)
			}
		}, func() { password.Get() })
		grid := pixel.Pad(k.Msg("symbols"), func() pixel.Cells { return pixel.Cells{Cols: 8, N: len(symbols), W: 11, H: 11} }, cur, func(i int) {
			if s := password.Peek(); len(s) < n {
				edit(s + symbols[i:i+1])
			}
		})
		grid.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != ui.KeyBackspace || ev.Mods != 0 {
				return false
			}
			back()
			return true
		})
		grid.Description(func() string { return symbols[cur.Get() : cur.Get()+1] })
		pixel.Paint(k, grid, func(g pixel.Canvas) {
			for i := range len(symbols) {
				x, y, ink := i%8*11, i/8*11, pixel.Ink
				if i == cur.Peek() {
					g.Rect(x, y, 11, 11, pixel.Accent)
					ink = pixel.AccentInk
				}
				g.Micro(x+4, y+3, symbols[i:i+1], ink, 1)
			}
			g.Finish(g.State(grid))
		}, func() { cur.Get() })
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			input.Button(k.Msg("back"), back, input.ButtonOptions{Size: input.Small}).Disabled(func() bool { return password.Get() == "" })
			input.Button(k.Msg("end"), func() {
				s := password.Peek()
				slog.Debug("8bit: password grid", "label", text, "length", len(s), "submitted", true)
				if o.OnSubmit != nil {
					o.OnSubmit(s)
				}
			}, input.ButtonOptions{Size: input.Small, Variant: pixel.Fixed(input.Primary)}).Disabled(func() bool { return len(password.Get()) < n })
		})
	})
	return root
}
