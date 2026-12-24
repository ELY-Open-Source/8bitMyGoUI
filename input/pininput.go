package input

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PinInputOptions struct {
	// Length is the digit count; zero means 4.
	Length int
	// OnComplete hears the code as the last box fills.
	OnComplete func(code string)
}

const pinBox, pinGap = 12, 4

// pin takes what is typed and pasted into a PinInput.
type pin struct {
	value *ui.Signal[string]
	paste func() string
	put   func(s string)
	caret func() ui.Rect
}

func (p *pin) InsertText(s string, _ bool, _, _ int) { p.put(s) }

// Compose shows nothing: boxes hold typed digits only.
func (p *pin) Compose(string, int, bool, int, int) {}
func (p *pin) EndComposition()                     {}

func (p *pin) TextInputState() ui.TextInputState {
	v := p.value.Peek()
	return ui.TextInputState{Caret: p.caret(), Text: v, Start: len(v), End: len(v)}
}

// Command pastes for browsers, which send no key.
func (p *pin) Command(name string, run bool) bool {
	if name != "paste" {
		return false
	}
	if run {
		p.put(p.paste())
	}
	return true
}

// PinInput types digits into boxes; Backspace goes back, paste fills.
func PinInput(text string, value *ui.Signal[string], o PinInputOptions) ui.Element {
	needs("PinInput", text, "value signal", value)
	k, c := pixel.K(), ui.Current()
	n, h := pixel.Or("PinInput Length", o.Length, 4), pixel.LineHeight+4
	var el ui.Element
	p := &pin{value: value, paste: func() string { return c.Clipboard().Text() }}
	p.caret = func() ui.Rect {
		b := el.LayoutBounds()
		return ui.Rect{X: b.X + k.D(len(value.Peek())*(pinBox+pinGap)), Y: b.Y, W: k.D(1), H: k.D(h)}
	}
	p.put = func(s string) {
		was := value.Peek()
		v := was
		for _, r := range s {
			if r >= '0' && r <= '9' && len(v) < n {
				v += string(r)
			}
		}
		if v == was {
			return
		}
		value.Set(v)
		el.SetChanged()
		if len(v) == n {
			slog.Debug("8bit: pin complete", "label", text)
			if o.OnComplete != nil {
				o.OnComplete(v)
			}
		}
	}
	el = pixel.Shell(ui.Box().TextClient(p)).Role(ui.RoleTextField).Label(text).Description(value)
	el.Style(style.Size(k.D(n*(pinBox+pinGap)-pinGap), style.Length(k.D(h))))
	el.OnKey(func(ev ui.KeyEvent) bool {
		switch {
		case ev.Key == ui.KeyV && ev.Mods == ui.Cmd:
			p.put(p.paste())
		case ev.Key == ui.KeyBackspace && ev.Mods == 0:
			if v := value.Peek(); v != "" {
				value.Set(v[:len(v)-1])
				el.SetChanged()
			}
		default:
			return false
		}
		return true
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		v := value.Peek()
		for i := range n {
			x := i * (pinBox + pinGap)
			g.Frame(x, 0, pinBox, h, pixel.Sunken, pixel.Well)
			switch {
			case i < len(v):
				d := v[i : i+1]
				g.Text(x+(pinBox-pixel.Measure(d))/2, 2, d, pixel.Ink, 1)
			case i == len(v) && el.Focused():
				g.HLine(x+2, h-4, pinBox-4, pixel.Accent)
			}
		}
		g.Finish(g.State(el))
	}, func() { value.Get() })
	return el
}
