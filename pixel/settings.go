package pixel

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Locale uint8

const (
	En Locale = iota + 1
	Zh
)

// Settings rule a view; in Scope, unset fields inherit.
type Settings struct {
	// Palette follows.
	Palette func() *Palette
	// Dot is DIPs per dot, 1–4, read once; default 2.
	Dot int
	// Locale is read once; unset means En.
	Locale Locale
	// Inert follows: controls keep their look and park the focus.
	Inert func() bool
	// Reduce follows: it stills motion, as the system preference does.
	Reduce func() bool
}

// env is the settings of a part of a view.
type env struct {
	palette       *ui.Memo[*Palette]
	inert, reduce *ui.Memo[bool]
	dot           float32
	locale        Locale
}

// scopes hold each window's settings; the last ones rule.
var scopes = map[*ui.Context][]*env{}

// Use runs once in a view, before any component.
func Use(s Settings) {
	if s.Palette == nil {
		panic("pixel: Use requires non-nil Settings.Palette")
	}
	s.check("Use")
	c := ui.Current()
	e := &env{palette: followed("Use", s.Palette), inert: Flag(s.Inert), dot: 2, locale: En}
	e.reduce = ui.NewMemo(func() bool { return c.Preferences().ReduceMotion || s.Reduce != nil && s.Reduce() })
	e.fix(s)
	scopes[c] = append(scopes[c], e)
	// A remade view calls Use before the old one goes.
	ui.OnCleanup(func() {
		e.leave(c)
		// After a failed remake, the view kept rules again.
		if in := scopes[c]; len(in) > 0 {
			c.SetTheme(theme(in[len(in)-1].palette.Peek()))
		}
	})
	ui.Watch(e.palette.Get, func(p, _ *Palette) {
		slog.Debug("8bit: palette", "name", p.Name)
		c.SetTheme(theme(p))
	})
}

// Scope makes fn under other settings.
func Scope(s Settings, fn func()) {
	if fn == nil {
		panic("pixel: Scope requires non-nil fn")
	}
	s.check("Scope")
	up := current()
	e := *up
	if s.Palette != nil {
		e.palette = followed("Scope", s.Palette)
	}
	if s.Inert != nil {
		e.inert = ui.NewMemo(func() bool { return up.inert.Get() || s.Inert() })
	}
	if s.Reduce != nil {
		e.reduce = ui.NewMemo(func() bool { return up.reduce.Get() || s.Reduce() })
	}
	e.fix(s)
	e.enter(fn)
}

// Keep returns a func that enters today's settings later.
func Keep() func(fn func()) { return current().enter }

func (e *env) enter(fn func()) {
	c := ui.Current()
	scopes[c] = append(scopes[c], e)
	defer e.leave(c)
	fn()
}

func (e *env) leave(c *ui.Context) {
	in := scopes[c]
	i := len(in) - 1
	for in[i] != e {
		i--
	}
	if scopes[c] = slices.Delete(in, i, i+1); len(in) == 1 {
		delete(scopes, c)
	}
}

// fix takes the settings that are read once.
func (e *env) fix(s Settings) {
	if s.Dot != 0 {
		e.dot = float32(s.Dot)
	}
	if s.Locale != 0 {
		e.locale = s.Locale
	}
}

// check panics in the name of Use or Scope.
func (s Settings) check(name string) {
	if s.Dot < 0 || s.Dot > 4 {
		panic(fmt.Sprintf("pixel: %s invalid Settings.Dot %d (0 to 4)", name, s.Dot))
	}
	if s.Locale > Zh {
		panic(fmt.Sprintf("pixel: %s invalid Settings.Locale %d (0 to 2)", name, s.Locale))
	}
}

func followed(name string, read func() *Palette) *ui.Memo[*Palette] {
	return ui.NewMemo(func() *Palette {
		p := read()
		if p == nil {
			panic(fmt.Sprintf("pixel: %s Settings.Palette returned nil palette", name))
		}
		return p
	})
}

func current() *env {
	in := scopes[ui.Current()]
	if len(in) == 0 {
		panic("pixel: Use was not called in this window")
	}
	return in[len(in)-1]
}

// Kit is a component's settings, taken once in its body.
type Kit struct{ e *env }

func K() Kit { return Kit{current()} }

// Palette is for Peek in Draw, Get in bindings.
func (k Kit) Palette() ui.Reader[*Palette] { return k.e.palette }
func (k Kit) Inert() ui.Reader[bool]       { return k.e.inert }
func (k Kit) Reduce() ui.Reader[bool]      { return k.e.reduce }
func (k Kit) Dot() float32                 { return k.e.dot }
func (k Kit) D(n int) float32              { return float32(n) * k.e.dot }
func (k Kit) Locale() Locale               { return k.e.locale }

// Follow repaints el as its settings or reads' signals change.
func (k Kit) Follow(el ui.Element, reads func()) {
	if !el.Valid() {
		panic("pixel: Follow requires live el element")
	}
	ui.Effect(func() {
		k.e.palette.Get()
		k.e.inert.Get()
		k.e.reduce.Get()
		if reads != nil {
			reads()
		}
		el.Repaint()
	})
}

// Paint draws el by fn once reads ran through.
func Paint(k Kit, el ui.Element, fn func(g Canvas), reads func()) {
	switch {
	case !el.Valid():
		panic("pixel: Paint requires live el element")
	case fn == nil:
		panic("pixel: Paint requires non-nil fn")
	}
	ready := false
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if ready {
			fn(k.Canvas(p, r))
		}
	})
	k.Follow(el, func() {
		if reads != nil {
			reads()
		}
		ready = true
	})
}

// theme keeps MyGo's drawing in the palette; row highlights clear.
func theme(p *Palette) *ui.Theme {
	t := ui.LightTheme()
	c := p.Colors
	t.Dark, t.DisableAutoDimming = p.Night, true
	t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = c[Back], c[Face], style.Transparent, c[Shade]
	t.Border, t.Text, t.TextMuted = c[Edge], c[Ink], c[Faint]
	t.Accent, t.AccentHover, t.AccentPressed, t.AccentText = style.Transparent, c[AccentLit], c[Accent], c[AccentInk]
	t.Danger, t.Warning, t.Success = c[Bad], c[Warn], c[Good]
	t.Selection, t.Scrollbar, t.Radius = c[AccentLit], style.Transparent, 0
	// Controls mark their focus; ui.Split's ring cannot be turned off.
	t.Focus = style.Transparent
	return t
}

// Or is v, or def for zero; negatives panic.
func Or(name string, v, def int) int {
	if v < 0 {
		panic(fmt.Sprintf("pixel: %s %d is negative", name, v))
	}
	if v == 0 {
		return def
	}
	return v
}
