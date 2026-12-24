package tabletop_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestBadInputPanics(t *testing.T) {
	n := 0
	for name, build := range map[string]func(){
		"die 0":   func() { tabletop.Dice("D", pixel.Fixed(0), tabletop.DiceOptions{}) },
		"die 7":   func() { tabletop.Dice("D", pixel.Fixed(7), tabletop.DiceOptions{}) },
		"no dice": func() { tabletop.DiceTray("T", []int(nil), tabletop.DiceTrayOptions{}) },
		"rank 14": func() { tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 14}), tabletop.PlayingCardOptions{}) },
		"suit 4": func() {
			tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 1, Suit: 4}), tabletop.PlayingCardOptions{})
		},
		"twin cards": func() {
			tabletop.CardHand("H", []tabletop.Card{{Rank: 1}, {Rank: 1}}, tabletop.CardHandOptions{})
		},
		"minus deck": func() { tabletop.Deck("D", pixel.Fixed(-1), func() {}) },
		"kind 9": func() {
			var b [64]tabletop.Piece
			b[0].Kind = 9
			tabletop.Chessboard("B", ui.NewSignal(b), tabletop.ChessboardOptions{})
		},
		"go 10x10": func() {
			tabletop.GoBoard("G", ui.NewSignalFunc(make([]tabletop.Stone, 100), nil), tabletop.GoBoardOptions{})
		},
		"stone 3": func() {
			tabletop.GoBoard("G", ui.NewSignalFunc(append(make([]tabletop.Stone, 80), 3), nil), tabletop.GoBoardOptions{})
		},
		"dots 10": func() { tabletop.MahjongTile(tabletop.Tile{Rank: 10}, tabletop.MahjongTileOptions{}) },
		"wind 5": func() {
			tabletop.MahjongTile(tabletop.Tile{Family: tabletop.Winds, Rank: 5}, tabletop.MahjongTileOptions{})
		},
		"domino 7":  func() { tabletop.Domino(7, 0, tabletop.DominoOptions{}) },
		"one wedge": func() { tabletop.Roulette("R", []string{"A"}, pixel.Fixed(0), tabletop.RouletteOptions{}) },
		"past end":  func() { tabletop.Roulette("R", []string{"A", "B"}, pixel.Fixed(2), tabletop.RouletteOptions{}) },
		"blank":     func() { tabletop.Roulette("R", []string{"A", ""}, pixel.Fixed(0), tabletop.RouletteOptions{}) },
		"no players": func() {
			tabletop.ScoreTrack("S", []int(nil), tabletop.ScoreTrackOptions{})
		},
		"7 players":   func() { tabletop.ScoreTrack("S", make([]int, 7), tabletop.ScoreTrackOptions{}) },
		"minus score": func() { tabletop.ScoreTrack("S", []int{-1}, tabletop.ScoreTrackOptions{}) },
		"player 6":    func() { tabletop.Meeple("M", tabletop.MeepleOptions{Player: 6}) },
	} {
		n++
		// The panic must be the package's own, not a fault.
		func() {
			defer func() {
				if r := fmt.Sprint(recover()); !strings.HasPrefix(r, "tabletop:") {
					t.Errorf("%s panicked with %q", name, r)
				}
			}()
			view(t, 600, 300, build)
		}()
	}
	if n != 20 {
		t.Fatalf("%d cases", n)
	}
}

func TestExtremesStayInside(t *testing.T) {
	long := strings.Repeat("W", 40)
	for _, tc := range []struct {
		label string
		build func()
	}{
		{"R", func() { tabletop.Roulette("R", []string{long, "B"}, pixel.Fixed(0), tabletop.RouletteOptions{}) }},
		{"S", func() {
			tabletop.ScoreTrack("S", []int{9, 9, 9, 9, 9, 9}, tabletop.ScoreTrackOptions{Spaces: 10})
		}},
		{"T", func() {
			tabletop.DiceTray("T", []int{1, 2, 3, 4, 5, 6, 6, 6}, tabletop.DiceTrayOptions{})
		}},
	} {
		tt := view(t, 1400, 700, tc.build)
		x, y, w, h := dots(find(t, tt, tc.label))
		if n := spill(tt.Image(), x, y, w, h); n > 0 {
			t.Errorf("%s spills %d dots", tc.label, n)
		}
	}
}
