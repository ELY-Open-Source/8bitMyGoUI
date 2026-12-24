package chat

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// PollOption is a choice and its votes.
type PollOption struct {
	ID    string
	Text  string
	Votes int
}

type PollOptions struct {
	// Width is in dots; zero means 180.
	Width int
	// OnVote hears the option voted for.
	OnVote func(id string)
}

func pollID(op PollOption) string { return op.ID }

// Poll shows vote bars; a click moves your vote there.
func Poll(question string, opts *ui.Signal[[]PollOption], mine *ui.Signal[string], o PollOptions) ui.Element {
	need("Poll", question, "opts signal", opts)
	need("Poll", question, "mine signal", mine)
	k := pixel.K()
	w := pixel.Or("Poll Width", o.Width, 180)
	total := ui.NewMemo(func() (sum int) {
		all, my := opts.Get(), mine.Get()
		at := slices.IndexFunc(all, func(op PollOption) bool { return op.ID == my })
		if len(all) < 2 || at < 0 && my != "" {
			panic(fmt.Sprintf("chat: Poll %q has %d options and vote %d", question, len(all), at))
		}
		for i, op := range all {
			if op.Votes < 0 || i == at && op.Votes == 0 {
				panic(fmt.Sprintf("chat: Poll option %q has %d votes", op.Text, op.Votes))
			}
			sum += op.Votes
		}
		return sum
	})
	root := ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(3)))
	vote := func(id string) {
		old := mine.Peek()
		if id == old {
			return
		}
		all := slices.Clone(opts.Peek())
		for i := range all {
			switch all[i].ID {
			case old:
				all[i].Votes--
			case id:
				all[i].Votes++
				slog.Debug("8bit: poll vote", "poll", question, "option", all[i].Text)
			}
		}
		opts.Set(all)
		mine.Set(id)
		root.SetChanged()
		if o.OnVote != nil {
			o.OnVote(id)
		}
	}
	return root.Children(func() {
		para(k, question, w, 0, pixel.Ink)
		ui.Column().Style(style.Gap(k.D(2))).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(question).Children(func() {
			pixel.For(func() []string { return unique("Poll", question, opts.Get(), pollID) }, same, func(id string) {
				op := ui.NewMemo(func() PollOption { return find(opts.Get(), pollID, id) })
				bar(k, op, total, ui.NewMemo(func() bool { return mine.Get() == id }), w, func() { vote(id) })
			})
		})
		pixel.Text(func() string { return fmt.Sprintf(k.Msg("votes"), total.Get()) }, pixel.TextOptions{Slot: pixel.Faint})
	})
}

// bar fills an option's share; ▶ marks your vote.
func bar(k pixel.Kit, option *ui.Memo[PollOption], total *ui.Memo[int], mine *ui.Memo[bool], w int, onClick func()) {
	el := pixel.Shell(ui.ButtonBase().Label(ui.NewMemo(func() string { return fmt.Sprintf("%s, %d", option.Get().Text, option.Get().Votes) })))
	el.Style(style.Width(k.D(w)), style.Height(k.D(pixel.LineHeight+4)))
	el.OnClick(onClick)
	pixel.Paint(k, el, func(g pixel.Canvas) {
		op, sum := option.Peek(), total.Peek()
		n := strconv.Itoa(op.Votes)
		g.Frame(0, 0, w, g.H, pixel.Sunken, pixel.Well)
		fill := 0
		if sum > 0 {
			fill = (w - 4) * op.Votes / sum
		}
		g.Rect(2, 2, fill, g.H-4, pixel.Accent)
		// Over the bar the words take the bar's own ink.
		words := func(ink, mark pixel.Slot) {
			if mine.Peek() {
				g.Text(3, 2, "▶", mark, 1)
			}
			g.Text(14, 2, line(op.Text, w-30), ink, 1)
			g.Micro(w-4-pixel.MicroWidth(n), 7, n, ink, 1)
		}
		g.Clip(2, 0, fill, g.H, func() { words(pixel.AccentInk, pixel.AccentInk) })
		g.Clip(2+fill, 0, w-4-fill, g.H, func() { words(pixel.Ink, pixel.Accent) })
		g.Finish(g.State(el))
	}, func() {
		option.Get()
		total.Get()
		mine.Get()
	})
}
