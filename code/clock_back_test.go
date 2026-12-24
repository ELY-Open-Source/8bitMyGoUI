package code_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestSpriteSheetHoldsAFrameWhenTheClockStepsBack(t *testing.T) {
	frame, playing := ui.NewSignal(0), ui.NewSignal(true)
	sp := pixel.MustSprite("#\n\na")
	tt := view(t, 300, 200, func() { code.SpriteSheet("Frames", sp, frame, playing, code.SpriteSheetOptions{}) })
	tt.Advance(-200 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if frame.Peek() < 0 {
		t.Fatalf("frame %d", frame.Peek())
	}
}
