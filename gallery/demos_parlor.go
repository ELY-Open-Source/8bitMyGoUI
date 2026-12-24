package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

var parlorEntries = []Entry{
	{494, "Domino", "多米诺", "tabletop", "Two halves, zero to six pips. Lay them flat or on end.", demoDomino},
	{495, "Roulette", "轮盘", "tabletop", "SPIN and the wheel runs a lap before it stops. The house is green.", demoRoulette},
	{496, "CoinFlip", "抛硬币", "tabletop", "Heads or tails, turned in the air frame by frame.", demoCoinFlip},
	{497, "BingoCard", "宾果卡", "tabletop", "Mark your numbers; five in a line shouts BINGO!", demoBingoCard},
	{498, "TicTacToe", "井字棋", "tabletop", "You are X. The computer is a decent O, not a genius.", demoTicTacToe},
	{499, "ScoreTrack", "计分轨道", "tabletop", "A winding track of spaces; each player's meeple marks the score.", demoScoreTrack},
	{500, "Meeple", "棋子", "tabletop", "A player's token in its slot. Number five hundred: thank you for scrolling!", demoMeeple},
}

// prizes ring the demo wheel; the house takes the first.
var prizes = []string{"HOUSE", "50", "100", "1UP", "200", "LOSE", "500", "x2", "300", "BOMB", "1000", "?"}

func demoDomino(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
		tabletop.Domino(6, 6, tabletop.DominoOptions{})
		tabletop.Domino(3, 5, tabletop.DominoOptions{})
		tabletop.Domino(0, 1, tabletop.DominoOptions{Vertical: true})
		tabletop.Domino(2, 4, tabletop.DominoOptions{Vertical: true})
	})
}

func demoRoulette(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	result, spins := ui.NewSignal(3), ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		tabletop.Roulette("Wheel", prizes, result.Get, tabletop.RouletteOptions{Cue: spins.Get})
		small("SPIN", func() {
			result.Set(rng.IntN(len(prizes)))
			spins.Set(spins.Peek() + 1)
			log("landed on " + prizes[result.Peek()])
		}, nil)
	})
}

func demoCoinFlip(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	heads, flips := ui.NewSignal(true), ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		tabletop.CoinFlip("Coin", heads, tabletop.CoinFlipOptions{Cue: flips.Get})
		small("FLIP", func() {
			heads.Set(rng.IntN(2) == 0)
			flips.Set(flips.Peek() + 1)
			log(fmt.Sprintf("heads %v", heads.Peek()))
		}, nil)
	})
}

func demoBingoCard(log func(string)) {
	marked := ui.NewSignal([25]bool{})
	numbers := [25]int{}
	for i := range numbers {
		numbers[i] = i%5*15 + 1 + (i/5*7)%15
	}
	tabletop.BingoCard("Card", numbers, marked, tabletop.BingoCardOptions{OnBingo: func() { log("BINGO!") }}).
		OnChange(func() { log("marked") })
}

func demoTicTacToe(log func(string)) {
	tabletop.TicTacToe("Grid", tabletop.TicTacToeOptions{
		OnPlay:    func(cell int) { log(fmt.Sprintf("X takes %d", cell)) },
		OnOver:    func(winner int) { log([]string{"a draw", "you won", "the computer won"}[winner]) },
		OnRestart: func() { log("a new game") },
	})
}

func demoScoreTrack(log func(string)) {
	k := pixel.K()
	rng := tableDice()
	scores := ui.NewSignalFunc([]int{12, 7, 12}, nil)
	turn := 0
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		tabletop.ScoreTrack("Scores", scores, tabletop.ScoreTrackOptions{})
		small("TAKE A TURN", func() {
			gain := rng.IntN(6) + 1
			next := slices.Clone(scores.Peek())
			next[turn] += gain
			scores.Set(next)
			log(fmt.Sprintf("player %d +%d", turn+1, gain))
			turn = (turn + 1) % len(next)
		}, nil)
	})
}

func demoMeeple(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(4))).Children(func() {
		for i := range 6 {
			tabletop.Meeple(fmt.Sprintf("Player %d", i+1), tabletop.MeepleOptions{Player: i})
		}
		tabletop.Meeple("Open seat", tabletop.MeepleOptions{Empty: pixel.Fixed(true)})
	})
}
