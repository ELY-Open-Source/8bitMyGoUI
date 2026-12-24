package account

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type PlayerSelectOptions struct {
	// OnChoose hears Enter, Space or a click on a row.
	OnChoose func()
}

// PlayerSelect points ▶ at 1 or 2 players.
func PlayerSelect(text string, players *ui.Signal[int], o PlayerSelectOptions) ui.Element {
	need("PlayerSelect", text, "players signal", players)
	k := pixel.K()
	cur := ui.NewSignal(0)
	ui.Watch(players.Get, func(n, _ int) {
		if n != 1 && n != 2 {
			panic(fmt.Sprintf("account: PlayerSelect of %d players", n))
		}
		cur.Set(n - 1)
	})
	rows := []string{k.Msg("one_player"), k.Msg("two_players")}
	// Two-scale text after a two-scale pointer and a gap.
	gap := pixel.Measure("▶")*2 + 6
	w := 0
	for _, r := range rows {
		w = max(w, pixel.Measure(r)*2+gap)
	}
	el := pixel.Pad(text, func() pixel.Cells { return pixel.Cells{Cols: 1, N: 2, W: w, H: 2*pixel.LineHeight + 4} }, cur, func(i int) {
		slog.Debug("8bit: player select", "label", text, "players", i+1, "chosen", true)
		if o.OnChoose != nil {
			o.OnChoose()
		}
	})
	el.Description(func() string { return rows[cur.Get()] })
	// This runs before the caller's OnChange and OnChoose.
	el.OnChange(func() {
		players.Set(cur.Peek() + 1)
		slog.Debug("8bit: player select", "label", text, "players", players.Peek(), "chosen", false)
	})
	pixel.Paint(k, el, func(g pixel.Canvas) {
		for i, s := range rows {
			y := i * (2*pixel.LineHeight + 4)
			if i == cur.Peek() {
				g.Text(0, y+2, "▶", pixel.Accent, 2)
			}
			g.Text(gap, y+2, s, pixel.Ink, 2)
		}
		g.Finish(g.State(el))
	}, func() { cur.Get() })
	return el
}
