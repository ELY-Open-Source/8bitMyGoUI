package tabletop_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/tabletop"
)

func TestChessHoldsAreLoggedAndReported(t *testing.T) {
	var at0 [64]tabletop.Piece
	at0[0] = tabletop.Piece{Kind: tabletop.Rook}
	board := ui.NewSignal(at0)
	held := []int{}
	log := logged(func() {
		tt := view(t, 600, 400, func() {
			tabletop.Chessboard("B", board, tabletop.ChessboardOptions{OnHold: func(i int) { held = append(held, i) }})
		})
		cell(t, tt, "CHESSBOARD", 8, 16, 0)
		cell(t, tt, "CHESSBOARD", 8, 16, 0)
		// A move is a move, not a hold put down.
		cell(t, tt, "CHESSBOARD", 8, 16, 0)
		cell(t, tt, "CHESSBOARD", 8, 16, 8)
	})
	if len(held) != 3 || held[0] != 0 || held[1] != -1 || held[2] != 0 || strings.Count(log, "chess hold") != 3 {
		t.Fatalf("holds %v; log:\n%s", held, log)
	}
}

func TestMeepleSlotIsTheItemSlot(t *testing.T) {
	got := view(t, 200, 200, func() {
		tabletop.Meeple("M", tabletop.MeepleOptions{Empty: pixel.Fixed(true)})
	}).Image().Pix
	want := view(t, 200, 200, func() {
		k := pixel.K()
		ui.Box().Style(style.Width(k.D(data.SlotSize)), style.Height(k.D(data.SlotSize))).Draw(func(p *ui.Painter, r ui.Rect) {
			data.DrawSlot(k.Canvas(p, r), 0, 0, data.Item{}, data.ItemSlotOptions{})
		})
	}).Image().Pix
	if !bytes.Equal(got, want) {
		t.Fatal("an empty meeple slot is not data's item slot")
	}
}
