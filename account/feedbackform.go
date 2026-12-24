package account

import (
	"log/slog"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FeedbackFormOptions struct {
	// Width is in dots; zero means 200.
	Width int
}

// FeedbackForm takes stars and words; SEND waits for a rating.
func FeedbackForm(text string, rating *ui.Signal[int], message *ui.Signal[string], onSend func(), o FeedbackFormOptions) ui.Element {
	need("FeedbackForm", text, "rating signal", rating)
	need("FeedbackForm", text, "message signal", message)
	need("FeedbackForm", text, "onSend", onSend)
	k := pixel.K()
	w := pixel.Or("FeedbackForm Width", o.Width, 200)
	root := ui.Column().Style(style.Width(k.D(w)), style.Gap(k.D(5))).Role(ui.RoleGroup).Label(text)
	forward := func() { root.SetChanged() }
	root.Children(func() {
		input.Rating(k.Msg("rating"), rating, input.RatingOptions{}).OnChange(forward)
		words, _ := input.TextArea(k.Msg("message"), message, input.TextAreaOptions{Width: w})
		words.OnChange(forward)
		// The words stay private: the log counts them.
		input.Button(k.Msg("send"), func() {
			slog.Debug("8bit: feedback sent", "label", text, "rating", rating.Peek(), "runes", utf8.RuneCountInString(message.Peek()))
			onSend()
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)}).Disabled(func() bool { return rating.Get() == 0 })
	})
	return root
}
