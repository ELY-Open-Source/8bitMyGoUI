package chat_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
)

func TestKeysInAVeilsFirstFrameTurnNothing(t *testing.T) {
	cases := map[string]func() (func(), func() bool){
		"Reactions": func() (func(), func() bool) {
			rs := ui.NewSignalFunc([]chat.Reaction{{ID: "l", Emoji: "love", Count: 1}}, nil)
			return func() { chat.Reactions("Reactions", rs, chat.ReactionsOptions{}) }, func() bool { return rs.Peek()[0].Count != 1 }
		},
		"CallControls": func() (func(), func() bool) {
			muted, camera := ui.NewSignal(false), ui.NewSignal(false)
			return func() { chat.CallControls("Call", muted, camera, func() {}) }, muted.Peek
		},
	}
	for name, make := range cases {
		for _, veil := range []bool{false, true} {
			build, turned := make()
			tt := view(t, 400, 200, uitest.Options{}, build)
			tt.Key(0, ui.KeyTab)
			tt.Inert.Set(veil)
			tt.Key(0, ui.KeySpace)
			if turned() == veil {
				t.Errorf("%s: veiled %v, Space turned %v", name, veil, turned())
			}
		}
	}
}

func TestComposerSendsNothingInAVeilsFirstFrame(t *testing.T) {
	for _, veil := range []bool{false, true} {
		draft, sent := ui.NewSignal(""), ""
		tt := view(t, 400, 200, uitest.Options{}, func() {
			chat.Composer("Say", draft, func(s string) { sent = s }, chat.ComposerOptions{})
		})
		tt.Key(0, ui.KeyTab)
		tt.Type("hi")
		tt.Inert.Set(veil)
		tt.Key(0, ui.KeyEnter)
		if (sent == "hi") == veil {
			t.Errorf("veiled %v, Enter sent %q", veil, sent)
		}
	}
}
