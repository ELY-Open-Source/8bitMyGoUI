package tabletop_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestTicTacToeReportsEachMove(t *testing.T) {
	played := []int{}
	log := logged(func() {
		tt := view(t, 400, 400, func() {
			tabletop.TicTacToe("Grid", tabletop.TicTacToeOptions{OnPlay: func(i int) { played = append(played, i) }})
		})
		cell(t, tt, "Grid", 3, 22, 0)
	})
	if len(played) != 1 || played[0] != 0 || !strings.Contains(log, "tic-tac-toe move") {
		t.Fatalf("played %v; log:\n%s", played, log)
	}
}

func TestTooWideNumbersPanic(t *testing.T) {
	for want, build := range map[string]func(){
		"tabletop: ScoreTrack for 1 players on 1000 spaces": func() { tabletop.ScoreTrack("S", []int{1}, tabletop.ScoreTrackOptions{Spaces: 1000}) },
		"tabletop: BingoCard number 1000 at 0": func() {
			var n [25]int
			m := ui.NewSignal([25]bool{})
			for i := range n {
				n[i] = 1000 + i
			}
			tabletop.BingoCard("B", n, m, tabletop.BingoCardOptions{})
		},
	} {
		uitest.MustPanic(t, want, func() { view(t, 600, 400, build) })
	}
}
