package media_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestStepSequencerTempoStaysUnderS5(t *testing.T) {
	defer func() {
		if r := fmt.Sprint(recover()); !strings.HasPrefix(r, "media: StepSequencer Tempo") {
			t.Fatalf("Tempo 300 gave %q", r)
		}
	}()
	// 225 BPM is fifteen steps a second; 300 is twenty.
	view(t, 400, 300, newWorld(), func() {
		media.StepSequencer("Seq", opts("Kick"), stepSignal(make([][16]bool, 1)), media.StepSequencerOptions{Tempo: pixel.Fixed(300)})
	})
}
