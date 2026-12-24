package account

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Binding is an action and the key that does it.
type Binding struct {
	ID, Action string
	Key        ui.Key
}

// caps hold every key but Escape, which cancels.
var caps = map[ui.Key]string{
	ui.KeyA: "A", ui.KeyB: "B", ui.KeyC: "C", ui.KeyD: "D", ui.KeyE: "E", ui.KeyF: "F", ui.KeyG: "G", ui.KeyH: "H", ui.KeyI: "I",
	ui.KeyJ: "J", ui.KeyK: "K", ui.KeyL: "L", ui.KeyM: "M", ui.KeyN: "N", ui.KeyO: "O", ui.KeyP: "P", ui.KeyQ: "Q", ui.KeyR: "R",
	ui.KeyS: "S", ui.KeyT: "T", ui.KeyU: "U", ui.KeyV: "V", ui.KeyW: "W", ui.KeyX: "X", ui.KeyY: "Y", ui.KeyZ: "Z",
	ui.Key0: "0", ui.Key1: "1", ui.Key2: "2", ui.Key3: "3", ui.Key4: "4", ui.Key5: "5", ui.Key6: "6", ui.Key7: "7", ui.Key8: "8", ui.Key9: "9",
	ui.KeyUp: "↑", ui.KeyDown: "↓", ui.KeyLeft: "←", ui.KeyRight: "→",
	ui.KeySpace: "SPACE", ui.KeyEnter: "ENTER", ui.KeyTab: "TAB", ui.KeyBackspace: "BKSP",
	ui.KeyDelete: "DEL", ui.KeyInsert: "INS", ui.KeyHome: "HOME", ui.KeyEnd: "END", ui.KeyPageUp: "PGUP", ui.KeyPageDown: "PGDN",
	ui.KeyF1: "F1", ui.KeyF2: "F2", ui.KeyF3: "F3", ui.KeyF4: "F4", ui.KeyF5: "F5", ui.KeyF6: "F6",
	ui.KeyF7: "F7", ui.KeyF8: "F8", ui.KeyF9: "F9", ui.KeyF10: "F10", ui.KeyF11: "F11", ui.KeyF12: "F12",
	ui.KeyMinus: "-", ui.KeyEqual: "=", ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeySemicolon: ";",
	ui.KeyQuote: "'", ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]", ui.KeyBackslash: "\\", ui.KeyBackquote: "`",
	ui.KeyContextMenu: "MENU", ui.KeyBack: "BACK", ui.KeyForward: "FWD",
}

type KeyBindingsOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// KeyBindings lists actions with keys; Enter, then a key, rebinds.
func KeyBindings(text string, binds *ui.Signal[[]Binding], o KeyBindingsOptions) ui.Element {
	need("KeyBindings", text, "binds signal", binds)
	k := pixel.K()
	w, rh := pixel.Or("KeyBindings Width", o.Width, 200), pixel.LineHeight+4
	// cur is the row in hand, held its ID.
	cur, waiting := ui.NewSignal(0), ui.NewSignal(false)
	held, first := "", true
	ui.WatchFunc(binds.Get, func(list, _ []Binding) {
		seen := map[string]bool{}
		for _, b := range list {
			if _, ok := caps[b.Key]; !ok {
				panic(fmt.Sprintf("account: KeyBindings %q has a key without a cap", b.Action))
			}
			if seen[b.ID] {
				panic(fmt.Sprintf("account: KeyBindings %q duplicate key %v (keys must be unique)", text, b.ID))
			}
			seen[b.ID] = true
		}
		if first && len(list) == 0 {
			panic("account: KeyBindings has no bindings")
		}
		at := slices.IndexFunc(list, func(b Binding) bool { return b.ID == held })
		if first || at < 0 {
			at = max(0, min(cur.Peek(), len(list)-1))
		}
		first = false
		cur.Set(at)
		if at < len(list) {
			held = list[at].ID
		}
	}, nil)
	// hand is the row in hand, if any is left.
	hand := func() (Binding, bool) {
		list, i := binds.Get(), cur.Get()
		if i < 0 || i >= len(list) {
			return Binding{}, false
		}
		return list[i], true
	}
	used := func(key ui.Key) int {
		n := 0
		for _, b := range binds.Get() {
			if b.Key == key {
				n++
			}
		}
		return n
	}
	el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleList).Label(text))
	el.Description(func() string {
		b, ok := hand()
		switch {
		case !ok:
			return ""
		case waiting.Get():
			return b.Action + ", " + k.Msg("press_key")
		case used(b.Key) > 1:
			return b.Action + ", " + caps[b.Key] + ", " + k.Msg("conflict")
		}
		return b.Action + ", " + caps[b.Key]
	})
	el.Style(style.Width(k.D(w)), style.Height(func() float32 { return k.D(len(binds.Get()) * rh) }))
	move := func(to int) {
		if list := binds.Peek(); to >= 0 && to < len(list) {
			cur.Set(to)
			held = list[to].ID
		}
	}
	el.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 {
			return false
		}
		// Waiting, every key binds, arrows too; Escape gives up.
		if waiting.Peek() {
			if ev.Key == ui.KeyEscape {
				waiting.Set(false)
				return true
			}
			name, ok := caps[ev.Key]
			b, any := hand()
			if !ok || !any {
				return false
			}
			waiting.Set(false)
			if b.Key != ev.Key {
				list := slices.Clone(binds.Peek())
				list[cur.Peek()].Key = ev.Key
				binds.Set(list)
				slog.Debug("8bit: key bindings", "label", text, "action", b.Action, "key", name)
				el.SetChanged()
			}
			return true
		}
		switch ev.Key {
		case ui.KeyUp:
			move(cur.Peek() - 1)
		case ui.KeyDown:
			move(cur.Peek() + 1)
		case ui.KeyEnter, ui.KeySpace:
			_, any := hand()
			waiting.Set(any)
		default:
			return false
		}
		return true
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		b := el.Bounds()
		if waiting.Peek() || ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.X < 0 || ev.Y < 0 || ev.X >= b.W {
			return
		}
		if row := int(ev.Y/k.Dot()) / rh; row < len(binds.Peek()) {
			move(row)
			waiting.Set(true)
		}
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		st := g.State(el)
		// A list turned off gives up its wait.
		if st.Disabled && waiting.Peek() {
			waiting.Set(false)
		}
		for i, b := range binds.Peek() {
			y := i * rh
			if i == cur.Peek() && st.Focus {
				g.Cursor(0, y, w, rh)
			}
			g.Text(4, y+2, b.Action, pixel.Ink, 1)
			cap, ink, edge := caps[b.Key], pixel.Ink, pixel.Edge
			switch {
			case i == cur.Peek() && waiting.Peek():
				cap, ink = k.Msg("press_key"), pixel.Accent
			case used(b.Key) > 1:
				ink, edge = pixel.Bad, pixel.Bad
			}
			cw := pixel.Measure(cap) + 8
			g.Frame(w-cw-2, y+1, cw, rh-2, pixel.Raised, pixel.Face)
			if edge == pixel.Bad {
				g.Rect(w-cw-2, y+rh-2, cw, 1, pixel.Bad)
			}
			g.Text(w-cw+2, y+2, cap, ink, 1)
		}
		g.Finish(st)
	}, func() {
		binds.Get()
		cur.Get()
		waiting.Get()
	})
	return el
}
