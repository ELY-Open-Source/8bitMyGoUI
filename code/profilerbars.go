package code

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Span is timed work, starting inside its parent's time.
type Span struct {
	Name          string
	Start, Length time.Duration
	Children      []Span
}

type ProfilerBarsOptions struct {
	// Width is in dots; zero means 240.
	Width int
}

var depths = []pixel.Slot{pixel.Accent, pixel.Info, pixel.Good, pixel.Warn, pixel.Magic}

// profile is a checked span tree, its rows and words.
type profile struct {
	root Span
	rows int
	said string
}

// ProfilerBars stacks spans under their parents, each bar its time.
func ProfilerBars(text string, root func() Span, o ProfilerBarsOptions) ui.Element {
	need("ProfilerBars", text, "root", root)
	k := pixel.K()
	w := pixel.Or("ProfilerBars Width", o.Width, 240)
	read := ui.NewMemoFunc(func() profile {
		s := root()
		if s.Length <= 0 {
			panic(fmt.Sprintf("code: ProfilerBars root %q lasts %v", s.Name, s.Length))
		}
		var said []string
		rows := check(s, &said)
		return profile{s, rows, strings.Join(said, "; ")}
	}, nil)
	read.Peek()
	el := ui.Box().Style(style.Width(k.D(w)), style.Height(func() float32 { return k.D(read.Get().rows * pixel.LineHeight) })).
		Role(ui.RoleImage).Label(text).Description(func() string { return read.Get().said })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		root := read.Peek().root
		x := func(d time.Duration) int { return int(int64(w) * int64(d-root.Start) / int64(root.Length)) }
		var bar func(s Span, depth int)
		bar = func(s Span, depth int) {
			x0, y := x(s.Start), depth*pixel.LineHeight
			bw := max(1, x(s.Start+s.Length)-x0)
			g.Rect(x0, y+1, bw, pixel.LineHeight-2, depths[depth%len(depths)])
			// Names show where they fit, times when they also fit.
			for _, s := range []string{fmt.Sprintf("%s %.1fms", s.Name, ms(s.Length)), s.Name} {
				if pixel.Measure(s)+4 <= bw {
					g.Text(x0+2, y, s, pixel.AccentInk, 1)
					break
				}
			}
			for _, ch := range s.Children {
				bar(ch, depth+1)
			}
		}
		bar(root, 0)
	}, func() { read.Get() })
	return el
}

// check counts rows; a child outside its parent panics.
func check(s Span, said *[]string) int {
	*said = append(*said, fmt.Sprintf("%s %.1f ms", s.Name, ms(s.Length)))
	rows := 1
	for _, ch := range s.Children {
		if ch.Length < 0 || ch.Start < s.Start || ch.Start+ch.Length > s.Start+s.Length {
			panic(fmt.Sprintf("code: ProfilerBars span %q is outside %q", ch.Name, s.Name))
		}
		rows = max(rows, 1+check(ch, said))
	}
	return rows
}
