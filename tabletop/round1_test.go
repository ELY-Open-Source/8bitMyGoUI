package tabletop_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestGoBoardShrinksUnderItsCursor(t *testing.T) {
	board := ui.NewSignalFunc(make([]tabletop.Stone, 361), nil)
	tt := view(t, 600, 600, func() { tabletop.GoBoard("Goban", board, tabletop.GoBoardOptions{}) })
	uitest.Set(tt, board, make([]tabletop.Stone, 81))
	find(t, tt, "Goban")
}

func TestCourtCardsShowTheirSuit(t *testing.T) {
	shot := func(cd tabletop.Card) []byte {
		return view(t, 200, 200, func() { tabletop.PlayingCard(pixel.Fixed(cd), tabletop.PlayingCardOptions{}) }).Image().Pix
	}
	for _, rank := range []int{11, 12, 13} {
		if bytes.Equal(shot(tabletop.Card{Rank: rank, Suit: tabletop.Hearts}), shot(tabletop.Card{Rank: rank, Suit: tabletop.Diamonds})) ||
			bytes.Equal(shot(tabletop.Card{Rank: rank, Suit: tabletop.Spades}), shot(tabletop.Card{Rank: rank, Suit: tabletop.Clubs})) {
			t.Errorf("rank %d hides its suit", rank)
		}
	}
}

func TestCardHandHitsTheCardDrawn(t *testing.T) {
	cards := []tabletop.Card{{Rank: 2, Suit: tabletop.Clubs}, {Rank: 3, Suit: tabletop.Clubs}}
	played := -1
	tt := view(t, 400, 300, func() {
		tabletop.CardHand("Hand", cards, tabletop.CardHandOptions{OnPlay: func(i int) { played = i }})
	})
	r := find(t, tt, "Hand")
	// Above the cards is felt, not a card.
	tt.ClickAt(ui.Point{X: r.X + 44, Y: r.Y + 2})
	if played != -1 {
		t.Fatalf("a click above the cards played %d", played)
	}
	// Lifted, the first card shows above; clicking there takes it.
	tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + 40})
	tt.Advance(time.Second)
	tt.ClickAt(ui.Point{X: r.X + 44, Y: r.Y + 8})
	if played != 0 {
		t.Fatalf("a click on the lifted first card played %d", played)
	}
}

func TestDeckAndBingoStayInTheirCells(t *testing.T) {
	uitest.MustPanic(t, "tabletop: Deck of 1000", func() {
		view(t, 300, 300, func() { tabletop.Deck("D", pixel.Fixed(1000), func() {}) })
	})
	var numbers [25]int
	for i := range numbers {
		numbers[i] = i + 1
	}
	card := func(l pixel.Locale) []byte {
		m := ui.NewSignal([25]bool{})
		return uitest.Open(t, 400, 400, uitest.Options{Locale: l}, func() {
			tabletop.BingoCard("B", numbers, m, tabletop.BingoCardOptions{})
		}).Image().Pix
	}
	// FREE is a star, alike in every locale.
	if !bytes.Equal(card(pixel.En), card(pixel.Zh)) {
		t.Fatal("the FREE cell differs by locale")
	}
	m := ui.NewSignal([25]bool{})
	tt := view(t, 400, 400, func() { tabletop.BingoCard("B", numbers, m, tabletop.BingoCardOptions{}) })
	x, y, _, _ := dots(find(t, tt, "B"))
	if count(tt.Image(), x+36, y+32, 18, 16, pixel.Accent) == 0 {
		t.Fatal("no star on FREE")
	}
}

func TestMeepleStandsInTheItemSlot(t *testing.T) {
	tt := view(t, 200, 200, func() { tabletop.Meeple("M", tabletop.MeepleOptions{}) })
	x, y, w, h := dots(find(t, tt, "M"))
	if w != data.SlotSize || h != data.SlotSize || count(tt.Image(), x, y, w, h, pixel.Well) == 0 {
		t.Fatalf("a meeple slot is %d×%d, or not an item slot", w, h)
	}
}

func TestHoldsAndRestartsAreLogged(t *testing.T) {
	var at0 [64]tabletop.Piece
	at0[0] = tabletop.Piece{Kind: tabletop.Rook}
	board := ui.NewSignal(at0)
	restarts := 0
	log := logged(func() {
		tt := view(t, 600, 700, func() {
			tabletop.Chessboard("B", board, tabletop.ChessboardOptions{})
			tabletop.TicTacToe("Grid", tabletop.TicTacToeOptions{OnRestart: func() { restarts++ }})
		})
		cell(t, tt, "CHESSBOARD", 8, 16, 0)
		for _, i := range []int{0, 8, 1, 4} {
			cell(t, tt, "Grid", 3, 22, i)
		}
	})
	if !strings.Contains(log, "chess hold") || !strings.Contains(log, "tic-tac-toe restart") || restarts != 1 {
		t.Fatalf("%d restarts; log:\n%s", restarts, log)
	}
}
