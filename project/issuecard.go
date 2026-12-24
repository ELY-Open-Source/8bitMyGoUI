package project

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Issue is a bug or a wish, under an id.
type Issue struct {
	ID       string
	Title    string
	Labels   []Label
	Assignee string
	Priority Level
}

type IssueCardOptions struct {
	// Width is in dots; zero means 160.
	Width int
}

type card struct {
	Issue
	lines []string
	said  string
}

// IssueCard shows an issue's id, title, labels and assignee.
func IssueCard(issue func() Issue, onClick func(), o IssueCardOptions) ui.Element {
	need("IssueCard", "", "issue", issue)
	need("IssueCard", "", "onClick", onClick)
	k := pixel.K()
	w := pixel.Or("IssueCard Width", o.Width, 160)
	read := ui.NewMemoFunc(func() card {
		is := issue()
		if is.ID == "" || is.Title == "" {
			panic("project: IssueCard needs an id and a title")
		}
		said := make([]string, 0, len(is.Labels)+2)
		for _, l := range is.Labels {
			if l.Name == "" {
				panic("project: IssueCard has a label with no name")
			}
			said = append(said, l.Name)
		}
		who := is.Assignee
		if who == "" {
			who = k.Msg("nobody")
		}
		said = append(said, is.Priority.word(k), who)
		return card{is, pixel.Wrap(is.Title, w-8, 2), strings.Join(said, ", ")}
	}, nil)
	high := func() int { return 3 + pixel.LineHeight*(len(read.Get().lines)+2) + 6 }
	el := pixel.Shell(ui.ButtonBase().Label(func() string { return read.Get().ID + " " + read.Get().Title }))
	el.Description(func() string { return read.Get().said })
	el.Style(s.Width(k.D(w)), s.Height(func() float32 { return k.D(high()) }))
	el.OnClick(func() {
		slog.Debug("8bit: issue card", "id", read.Peek().ID)
		onClick()
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		is, st := read.Peek(), g.State(el)
		fill := pixel.Face
		if st.Hover {
			fill = pixel.Lit
		}
		g.Frame(0, 0, w, g.H, pixel.Raised, fill)
		g.Text(4, 3, is.ID, pixel.Faint, 1)
		mark(g, w-16, 5, is.Priority, 1)
		for i, l := range is.lines {
			g.Text(4, 3+pixel.LineHeight*(i+1), l, pixel.Ink, 1)
		}
		// Labels run until the assignee's seat; the rest wait.
		y, x := 3+pixel.LineHeight*(len(is.lines)+1)+2, 4
		for _, l := range is.Labels {
			cw := 10 + pixel.Measure(l.Name)
			if x+cw > w-24 {
				break
			}
			g.Rect(x, y+5, 7, 7, pixel.Edge)
			g.Rect(x+1, y+6, 5, 5, l.Slot)
			g.Text(x+10, y, l.Name, pixel.Faint, 1)
			x += cw + 6
		}
		if is.Assignee == "" {
			g.Veil(w-20, y, 16, 16, pixel.Shade, 8)
		} else {
			display.Face(g, w-20, y, is.Assignee, 1)
		}
		g.Finish(st)
	}, func() { read.Get() })
	return el
}
