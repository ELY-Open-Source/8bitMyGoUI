package gallery

import (
	"fmt"
	"math/rand/v2"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

var tabletopEntries = []Entry{
	{486, "Dice", "色子", "tabletop", "A d6 with pips. ROLL and it tumbles before it lands.", demoDice},
	{487, "DiceTray", "色子盘", "tabletop", "Several dice on felt, and what they add up to.", demoDiceTray},
	{488, "PlayingCard", "扑克牌", "tabletop", "Rank and suit, court cards with their pieces, or the back.", demoPlayingCard},
	{489, "CardHand", "手牌", "tabletop", "A fanned hand. The card you point at or choose lifts; a click plays it.", demoCardHand},
	{490, "Deck", "牌堆", "tabletop", "A face-down pile with its count. Click to draw.", demoDeck},
	{491, "Chessboard", "棋盘", "tabletop", "Click a piece, then a square. The rules are on the honor system.", demoChessboard},
	{492, "GoBoard", "围棋盘", "tabletop", "Black, then White, a stone a click. 9, 13 or 19 lines.", demoGoBoard},
	{493, "MahjongTile", "麻将牌", "tabletop", "Dots, bamboo, characters, the four winds and three dragons.", demoMahjongTile},
}

// deal is the demo's five-card hand.
func deal() []tabletop.Card {
	return []tabletop.Card{{Rank: 1, Suit: tabletop.Spades}, {Rank: 10, Suit: tabletop.Hearts}, {Rank: 7, Suit: tabletop.Clubs},
		{Rank: 12, Suit: tabletop.Diamonds}, {Rank: 13, Suit: tabletop.Hearts}}
}

// chessStart is the opening position, Black at the top.
func chessStart() (b [64]tabletop.Piece) {
	back := []tabletop.Kind{tabletop.Rook, tabletop.Knight, tabletop.Bishop, tabletop.Queen, tabletop.King, tabletop.Bishop, tabletop.Knight, tabletop.Rook}
	for i, kind := range back {
		b[i], b[56+i] = tabletop.Piece{Kind: kind}, tabletop.Piece{Kind: kind, White: true}
		b[8+i], b[48+i] = tabletop.Piece{Kind: tabletop.Pawn}, tabletop.Piece{Kind: tabletop.Pawn, White: true}
	}
	return b
}

// tableDice rolls for the tabletop and parlor demos.
func tableDice() *rand.Rand {
	return rand.New(rand.NewPCG(8, 16))
}

func demoDice(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	die, rolls := ui.NewSignal(6), ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		tabletop.Dice("Die", die.Get, tabletop.DiceOptions{Cue: rolls.Get})
		small("ROLL", func() {
			die.Set(rng.IntN(6) + 1)
			rolls.Set(rolls.Peek() + 1)
			log(fmt.Sprintf("rolled a %d", die.Peek()))
		}, nil)
	})
}

func demoDiceTray(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	tray, rolls := ui.NewSignalFunc([]int{3, 5, 2}, nil), ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		tabletop.DiceTray("Dice", tray, tabletop.DiceTrayOptions{Cue: rolls.Get})
		small("ROLL ALL", func() {
			next, total := make([]int, len(tray.Peek())), 0
			for i := range next {
				next[i] = rng.IntN(6) + 1
				total += next[i]
			}
			tray.Set(next)
			rolls.Set(rolls.Peek() + 1)
			log(fmt.Sprintf("rolled %d", total))
		}, nil)
	})
}

func demoPlayingCard(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(4))).Children(func() {
		for _, cd := range deal()[:4] {
			tabletop.PlayingCard(pixel.Fixed(cd), tabletop.PlayingCardOptions{})
		}
		tabletop.PlayingCard(pixel.Fixed(tabletop.Card{Rank: 1}), tabletop.PlayingCardOptions{Back: pixel.Fixed(true)})
	})
}

func demoCardHand(log func(string)) {
	k := pixel.K()
	hand := ui.NewSignalFunc(deal(), nil)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		tabletop.CardHand("Hand", hand, tabletop.CardHandOptions{OnPlay: func(i int) {
			held := hand.Peek()
			log(fmt.Sprintf("played the %d of suit %d", held[i].Rank, held[i].Suit))
			hand.Set(append(held[:i:i], held[i+1:]...))
		}})
		small("DEAL", func() {
			hand.Set(deal())
			log("a fresh hand")
		}, nil)
	})
}

func demoDeck(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	left, drawn := ui.NewSignal(52), ui.NewSignal(tabletop.Card{})
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.End)).Children(func() {
		tabletop.Deck("Draw pile", left.Get, func() {
			left.Set(left.Peek() - 1)
			drawn.Set(tabletop.Card{Rank: rng.IntN(13) + 1, Suit: tabletop.Suit(rng.IntN(4))})
			log(fmt.Sprintf("drew a card, %d left", left.Peek()))
		})
		pixel.Show(func() bool { return drawn.Get().Rank > 0 }, func() {
			tabletop.PlayingCard(drawn.Get, tabletop.PlayingCardOptions{})
		})
	})
}

func demoChessboard(log func(string)) {
	k := pixel.K()
	board := ui.NewSignal(chessStart())
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		tabletop.Chessboard("Board", board, tabletop.ChessboardOptions{
			OnHold: func(square int) { log(fmt.Sprintf("holding square %d", square)) },
			OnMove: func(from, to int) { log(fmt.Sprintf("moved from square %d to %d", from, to)) },
		})
		small("NEW GAME", func() {
			board.Set(chessStart())
			log("pieces reset")
		}, nil)
	})
}

func demoGoBoard(log func(string)) {
	stones := ui.NewSignalFunc(make([]tabletop.Stone, 81), nil)
	tabletop.GoBoard("Goban", stones, tabletop.GoBoardOptions{OnPlace: func(i int) { log(fmt.Sprintf("stone at %d", i)) }})
}

func demoMahjongTile(log func(string)) {
	k := pixel.K()
	tiles := []tabletop.Tile{
		{Family: tabletop.Dots, Rank: 1}, {Family: tabletop.Dots, Rank: 5}, {Family: tabletop.Dots, Rank: 9},
		{Family: tabletop.Bamboo, Rank: 3}, {Family: tabletop.Bamboo, Rank: 8}, {Family: tabletop.Characters, Rank: 7},
		{Family: tabletop.Winds, Rank: 1}, {Family: tabletop.Winds, Rank: 4}, {Family: tabletop.Dragons, Rank: 1},
		{Family: tabletop.Dragons, Rank: 2}, {Family: tabletop.Dragons, Rank: 3},
	}
	ui.Row().Style(style.Gap(k.D(2)), style.Wrap(true), style.Width(k.D(300))).Children(func() {
		for _, t := range tiles {
			tabletop.MahjongTile(t, tabletop.MahjongTileOptions{})
		}
		tabletop.MahjongTile(tiles[0], tabletop.MahjongTileOptions{Back: pixel.Fixed(true)})
	})
}
