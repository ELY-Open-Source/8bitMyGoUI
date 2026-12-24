package tabletop_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestBoardsTellUserEditsAndShowTheApps(t *testing.T) {
	var start [64]tabletop.Piece
	start[0] = tabletop.Piece{Kind: tabletop.Rook}
	chess, stones, marks := ui.NewSignal(start), ui.NewSignalFunc(make([]tabletop.Stone, 81), nil), ui.NewSignal([25]bool{})
	var numbers [25]int
	for i := range numbers {
		numbers[i] = i + 1
	}
	moved, placed, marked := 0, 0, 0
	tt := view(t, 800, 700, func() {
		tabletop.Chessboard("B", chess, tabletop.ChessboardOptions{}).OnChange(func() { moved++ })
		tabletop.GoBoard("Goban", stones, tabletop.GoBoardOptions{}).OnChange(func() { placed++ })
		tabletop.BingoCard("Card", numbers, marks, tabletop.BingoCardOptions{}).OnChange(func() { marked++ })
	})
	same := func() []byte { return append([]byte(nil), tt.Image().Pix...) }
	before := same()
	start[9] = tabletop.Piece{Kind: tabletop.Pawn}
	uitest.Set(tt, chess, start)
	if bytes.Equal(before, same()) {
		t.Error("the chessboard did not follow")
	}
	before = same()
	next := make([]tabletop.Stone, 81)
	next[0] = tabletop.Black
	uitest.Set(tt, stones, next)
	if bytes.Equal(before, same()) {
		t.Error("the go board did not follow")
	}
	find(t, tt, "WHITE TO PLAY")
	before = same()
	uitest.Set(tt, marks, [25]bool{0: true})
	if bytes.Equal(before, same()) || !marks.Peek()[12] {
		t.Error("the bingo card did not follow")
	}
	if moved+placed+marked != 0 {
		t.Fatalf("the app's own sets told %d, %d, %d edits", moved, placed, marked)
	}
	// A hold and a cursor move are no edit.
	cell(t, tt, "CHESSBOARD", 8, 16, 0)
	tt.Key(0, ui.KeyRight)
	if moved != 0 {
		t.Fatal("a hold told an edit")
	}
	cell(t, tt, "CHESSBOARD", 8, 16, 1)
	cell(t, tt, "Goban", 9, 10, 40)
	cell(t, tt, "Card", 5, 18, 1)
	if moved != 1 || placed != 1 || marked != 1 {
		t.Fatalf("edits told %d, %d, %d", moved, placed, marked)
	}
}

func TestFollowedPiecesShowTheNewValue(t *testing.T) {
	card := ui.NewSignal(tabletop.Card{Rank: 2})
	back, scores := ui.NewSignal(false), ui.NewSignalFunc([]int{1}, nil)
	dice := ui.NewSignalFunc([]int{1, 2}, nil)
	cards := ui.NewSignalFunc([]tabletop.Card{{Rank: 2}, {Rank: 3}}, nil)
	played := -1
	tt := view(t, 900, 700, func() {
		tabletop.PlayingCard(card.Get, tabletop.PlayingCardOptions{Back: back.Get})
		tabletop.MahjongTile(tabletop.Tile{Rank: 1}, tabletop.MahjongTileOptions{Back: back.Get})
		tabletop.Meeple("M", tabletop.MeepleOptions{Empty: back.Get})
		tabletop.ScoreTrack("S", scores, tabletop.ScoreTrackOptions{})
		tabletop.DiceTray("T", dice, tabletop.DiceTrayOptions{})
		tabletop.CardHand("Hand", cards, tabletop.CardHandOptions{OnPlay: func(i int) { played = i }})
	})
	find(t, tt, "TOTAL 3")
	uitest.Set(tt, card, tabletop.Card{Rank: 1})
	find(t, tt, "ACE OF SPADES")
	uitest.Set(tt, back, true)
	find(t, tt, "CARD BACK")
	find(t, tt, "TILE BACK")
	before := append([]byte(nil), tt.Image().Pix...)
	uitest.Set(tt, scores, []int{1, 7})
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("the track did not follow")
	}
	uitest.Set(tt, dice, []int{6, 6, 6})
	find(t, tt, "TOTAL 18")
	find(t, tt, "T 3")
	uitest.Set(tt, dice, []int{4})
	find(t, tt, "TOTAL 4")
	tt.Click("Hand")
	tt.Key(0, ui.KeyEnd)
	uitest.Set(tt, cards, []tabletop.Card{{Rank: 3}})
	tt.Key(0, ui.KeyEnter)
	if played != 0 {
		t.Fatalf("a shrunk hand played %d", played)
	}
	uitest.Set(tt, cards, nil)
	played = -1
	tt.Key(0, ui.KeyEnter)
	if played != -1 {
		t.Fatalf("an empty hand played %d", played)
	}
	uitest.Set(tt, cards, []tabletop.Card{{Rank: 4}, {Rank: 5}, {Rank: 6}})
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if played != 2 {
		t.Fatalf("a dealt hand played %d", played)
	}
}

func TestLaterBadValuesPanic(t *testing.T) {
	die := ui.NewSignal(1)
	tt := view(t, 200, 200, func() { tabletop.Dice("D", die.Get, tabletop.DiceOptions{}) })
	uitest.MustPanic(t, "tabletop: Dice value 7", func() { uitest.Set(tt, die, 7) })
	uitest.MustPanic(t, `tabletop: Deck "D" requires non-nil onDraw`, func() { view(t, 200, 200, func() { tabletop.Deck("D", pixel.Fixed(1), nil) }) })
}
