package overlay

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var more = pixel.MustSprite(`
	#####
	.###.
	..#..
`)

type DialogueBoxOptions struct {
	// Name labels the speaker's tab.
	Name string
	// Portrait draws the speaker; nil shows none.
	Portrait *pixel.Sprite
	// CPS is the typing speed; zero means 30.
	CPS int
	// OnDone runs as a press passes the last page.
	OnDone func()
}

// DialogueBox types pages; a press shows all, then turns.
func DialogueBox(pages []string, page *ui.Signal[int], o DialogueBoxOptions) ui.Element {
	who := named("DialogueBox", o.Name)
	need(who, "page", page)
	check := func(p int) int {
		if p < 0 || p >= len(pages) {
			panic(fmt.Sprintf("overlay: DialogueBox page %d of %d", p, len(pages)))
		}
		return p
	}
	check(page.Peek())
	k, c := pixel.K(), ui.Current()
	cps := pixel.Or("DialogueBox CPS", o.CPS, 30)
	if cps > 1000 {
		panic(fmt.Sprintf("overlay: DialogueBox CPS %d over 1000", cps))
	}
	// S5 steps at 4–15 fps; fast typing shows more.
	fps := max(4, min(cps, 15))
	at := ui.NewMemo(func() int { return check(page.Get()) })
	since, out, total := c.Now(), false, 0
	// shown is how many runes are typed at now.
	shown := func(now time.Time) int {
		if out || k.Reduce().Peek() {
			return total
		}
		steps := int(max(0, now.Sub(since)) / (time.Second / time.Duration(fps)))
		return min(total, min(steps, (total*fps+cps-1)/cps)*cps/fps)
	}
	box := pixel.Shell(ui.Box().Focusable()).Role(ui.RoleText).Label(func() string { return strings.TrimSpace(o.Name + " " + pages[at.Get()]) })
	// A press shows the whole page, then turns it.
	box.OnClick(func() {
		if k.Inert().Peek() {
			return
		}
		switch p := at.Peek(); {
		case shown(c.Now()) < total:
			out = true
			box.Repaint()
		case p < len(pages)-1:
			page.Set(p + 1)
			box.SetChanged()
			slog.Debug("8bit: dialogue", "name", o.Name, "page", p+1, "done", false)
		default:
			out = true
			slog.Debug("8bit: dialogue", "name", o.Name, "page", p, "done", true)
			if o.OnDone != nil {
				o.OnDone()
			}
		}
	})
	box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if box.FocusVisible() {
			g := k.Canvas(p, r)
			g.FocusMark(0, 0, g.W, g.H)
		}
	})
	// lines wrap the page to wide dots, counting runes.
	lines := func(wide int) []string {
		l := pixel.Wrap(pages[at.Peek()], max(0, wide-8), 0)
		total = 0
		for _, line := range l {
			total += len([]rune(line))
		}
		return l
	}
	box.Children(func() {
		layout.Window(layout.WindowOptions{Title: func() string { return o.Name }}, func() {
			ui.Row().Style(s.Gap(k.D(8))).Children(func() {
				if sp := o.Portrait; sp != nil {
					face := ui.Box().Style(s.Size(k.D(sp.W*2+6), s.Length(k.D(sp.H*2+6))), s.Shrink(0))
					pixel.Paint(k, face, func(g pixel.Canvas) {
						g.Frame(0, 0, g.W, g.H, pixel.Sunken, pixel.Well)
						g.Sprite(3, 3, sp, 0, pixel.Ink, 2)
					}, nil)
				}
				words := ui.Box().Style(s.Grow(1))
				words.Measure(func(maxW, _ float32) (float32, float32) {
					wide := min(maxW, 1e6)
					n := len(lines(int(wide / k.Dot())))
					return wide, k.D(max(2, n) * pixel.LineHeight)
				})
				pixel.Paint(k, words, func(g pixel.Canvas) {
					l := lines(g.W)
					typed := shown(g.Now())
					left, end := typed, 0
					for i, line := range l {
						lr := []rune(line)
						n := min(len(lr), max(0, left))
						g.Text(0, i*pixel.LineHeight, string(lr[:n]), pixel.Ink, 1)
						left -= len(lr)
						end = pixel.Measure(string(lr[:n]))
					}
					if typed < total {
						g.Busy(fps)
					} else if g.Step(4)%4 < 2 {
						g.Sprite(end+3, len(l)*pixel.LineHeight-6, more, 0, pixel.Accent, 1)
					}
				}, func() { at.Get() })
				ui.Watch(at.Get, func(int, int) {
					since, out = c.Now(), false
					words.Relayout()
					words.Repaint()
				})
			})
		})
	})
	return box
}
