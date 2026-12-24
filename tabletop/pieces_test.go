package tabletop_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestDiceTumbleThenLand(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		value, cue := ui.NewSignal(3), ui.NewSignal(0)
		tt := uitest.Open(t, 200, 200, uitest.Options{Reduce: reduce}, func() {
			tabletop.Dice("Die", value.Get, tabletop.DiceOptions{Cue: cue.Get})
		})
		landed := func(v int) []byte {
			return view(t, 200, 200, func() { tabletop.Dice("Die", pixel.Fixed(v), tabletop.DiceOptions{}) }).Image().Pix
		}
		if !bytes.Equal(tt.Image().Pix, landed(3)) {
			t.Fatal("a die shown first tumbled")
		}
		uitest.Set(tt, value, 5)
		uitest.Set(tt, cue, 1)
		if tumbling := !bytes.Equal(tt.Image().Pix, landed(5)); tumbling == reduce {
			t.Errorf("reduce %v: tumbling is %v", reduce, tumbling)
		}
		tt.Advance(time.Second)
		if !bytes.Equal(tt.Image().Pix, landed(5)) {
			t.Errorf("reduce %v: it never landed on 5", reduce)
		}
	}
}

func TestDiceTrayAddsUp(t *testing.T) {
	tt := view(t, 400, 200, func() { tabletop.DiceTray("Dice", []int{6, 6, 1}, tabletop.DiceTrayOptions{}) })
	find(t, tt, "TOTAL 13")
	find(t, tt, "Dice 3")
}

func TestCardsReadAndInk(t *testing.T) {
	tt := view(t, 400, 400, func() {
		tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 1, Suit: tabletop.Spades}), tabletop.PlayingCardOptions{})
		tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 12, Suit: tabletop.Hearts}), tabletop.PlayingCardOptions{})
		tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 9, Suit: tabletop.Clubs}), tabletop.PlayingCardOptions{Back: pixel.Fixed(true)})
	})
	img := tt.Image()
	x, y, w, h := dots(find(t, tt, "ACE OF SPADES"))
	if count(img, x, y, w, h, pixel.Bad) > 0 {
		t.Error("a spade is red")
	}
	x, y, w, h = dots(find(t, tt, "QUEEN OF HEARTS"))
	if count(img, x, y, w, h, pixel.Bad) == 0 {
		t.Error("a heart is not red")
	}
	x, y, w, h = dots(find(t, tt, "CARD BACK"))
	if count(img, x, y, w, h, pixel.Accent) == 0 {
		t.Error("the back shows no pattern")
	}
}

func TestCardHandLiftsAndPlays(t *testing.T) {
	cards := []tabletop.Card{{Rank: 2, Suit: tabletop.Clubs}, {Rank: 3, Suit: tabletop.Clubs}, {Rank: 4, Suit: tabletop.Clubs}}
	played, off := -1, ui.NewSignal(false)
	tt := view(t, 400, 300, func() {
		tabletop.CardHand("Hand", cards, tabletop.CardHandOptions{OnPlay: func(i int) { played = i }}).Disabled(off)
	})
	x, y, _, _ := dots(find(t, tt, "Hand"))
	// top is the first row of a card's outline.
	top := func(i int) int {
		for j := y; j < y+60; j++ {
			if at(tt.Image(), x+i*18+4, j) == pixel.Edge {
				return j - y
			}
		}
		return -1
	}
	rest := top(1)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Advance(time.Second)
	if top(1) != rest-6 || top(0) != rest {
		t.Fatalf("the chosen card rose to %d from %d", top(1), rest)
	}
	tt.Key(0, ui.KeyEnter)
	if played != 1 {
		t.Fatalf("Enter played %d", played)
	}
	r := find(t, tt, "Hand")
	tt.ClickAt(ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2})
	if played != 2 {
		t.Fatalf("a click on the last card played %d", played)
	}
	played = -1
	uitest.Set(tt, off, true)
	tt.Key(0, ui.KeyEnter)
	if played != -1 {
		t.Fatal("a disabled hand played")
	}
	tt.Advance(time.Second)
	flat := view(t, 400, 300, func() { tabletop.CardHand("Hand", cards, tabletop.CardHandOptions{}).Disabled(true) })
	if !bytes.Equal(tt.Image().Pix, flat.Image().Pix) {
		t.Fatal("a disabled hand keeps a card up")
	}
}

func TestDeckDrawsUntilEmpty(t *testing.T) {
	left, drawn := ui.NewSignal(2), 0
	tt := view(t, 300, 300, func() {
		tabletop.Deck("Deck", left.Get, func() {
			left.Set(left.Peek() - 1)
			drawn++
		})
	})
	// The count's badge is the only AccentInk on the pile.
	x, y, w, h := dots(find(t, tt, "Deck"))
	if count(tt.Image(), x, y, w, h, pixel.AccentInk) == 0 {
		t.Fatal("no count badge")
	}
	click(t, tt, "Deck")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Deck")
	if left.Peek() != 0 || drawn != 2 {
		t.Fatalf("drew %d, %d left", drawn, left.Peek())
	}
}

func TestDominoAndMahjongRead(t *testing.T) {
	tt := view(t, 600, 600, func() {
		tabletop.Domino(3, 5, tabletop.DominoOptions{Vertical: true})
		tabletop.MahjongTile(tabletop.Tile{Family: tabletop.Dots, Rank: 3}, tabletop.MahjongTileOptions{})
		tabletop.MahjongTile(tabletop.Tile{Family: tabletop.Winds, Rank: 1}, tabletop.MahjongTileOptions{})
		tabletop.MahjongTile(tabletop.Tile{Family: tabletop.Dragons, Rank: 1}, tabletop.MahjongTileOptions{})
		tabletop.MahjongTile(tabletop.Tile{Family: tabletop.Bamboo, Rank: 2}, tabletop.MahjongTileOptions{Back: pixel.Fixed(true)})
	})
	if _, _, w, h := dots(find(t, tt, "3 | 5")); w != 20 || h != 39 {
		t.Fatalf("a standing domino is %d×%d", w, h)
	}
	for _, label := range []string{"3 DOTS", "EAST WIND", "TILE BACK"} {
		find(t, tt, label)
	}
	x, y, w, h := dots(find(t, tt, "RED DRAGON"))
	if count(tt.Image(), x, y, w, h, pixel.Bad) == 0 {
		t.Fatal("the red dragon is not red")
	}
}

func TestDiceShowPips(t *testing.T) {
	for v := 2; v <= 6; v++ {
		tt := view(t, 200, 200, func() { tabletop.Dice("Die", pixel.Fixed(v), tabletop.DiceOptions{}) })
		x, y, w, h := dots(find(t, tt, "Die"))
		// Each pip is two dots square, in Ink.
		if n := count(tt.Image(), x, y, w, h, pixel.Ink); n != 4*v {
			t.Errorf("a %d shows %d Ink dots", v, n)
		}
	}
}

func TestWhitePiecesLookLight(t *testing.T) {
	var at0 [64]tabletop.Piece
	at0[1] = tabletop.Piece{Kind: tabletop.Pawn, White: true}
	at0[3] = tabletop.Piece{Kind: tabletop.Pawn}
	board := ui.NewSignal(at0)
	tt := view(t, 600, 400, func() { tabletop.Chessboard("B", board, tabletop.ChessboardOptions{}) })
	x, y, _, _ := dots(find(t, tt, "CHESSBOARD"))
	// On dark squares, a white pawn takes the lighter slot.
	white, black := count(tt.Image(), x+16, y, 16, 16, pixel.Lit), count(tt.Image(), x+48, y, 16, 16, pixel.Lit)
	if white <= black {
		t.Fatalf("the white pawn has %d Lit dots, the black %d", white, black)
	}
}

func TestEveryTileAndDominoLooksItsOwn(t *testing.T) {
	seen := map[string]tabletop.Tile{}
	for f, ranks := range []int{9, 9, 9, 4, 3} {
		for r := 1; r <= ranks; r++ {
			tile := tabletop.Tile{Family: tabletop.Family(f), Rank: r}
			pix := string(view(t, 100, 100, func() { tabletop.MahjongTile(tile, tabletop.MahjongTileOptions{}) }).Image().Pix)
			if other, ok := seen[pix]; ok {
				t.Errorf("%+v looks like %+v", tile, other)
			}
			seen[pix] = tile
		}
	}
	ink := func(a, b int) int {
		tt := view(t, 200, 100, func() { tabletop.Domino(a, b, tabletop.DominoOptions{}) })
		x, y, w, h := dots(find(t, tt, fmt.Sprintf("%d | %d", a, b)))
		return count(tt.Image(), x, y, w, h, pixel.Ink)
	}
	// Two dots square a pip, as on dice.
	if blank, two, six := ink(0, 0), ink(1, 1), ink(6, 6); blank != 0 || two != 8 || six != 48 {
		t.Errorf("0|0, 1|1 and 6|6 show %d, %d and %d Ink dots", blank, two, six)
	}
}
