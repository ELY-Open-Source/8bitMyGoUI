package chat

import (
	"log/slog"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// StickerPicker picks a big face sticker from a grid.
func StickerPicker(text string, onPick func(name string)) ui.Element {
	need("StickerPicker", text, "onPick", onPick)
	return grid(pixel.K(), text, pixel.Fixed(display.EmojiNames), 4, 3, ui.NewSignal(0), func(name string) {
		slog.Debug("8bit: sticker picked", "label", text, "sticker", name)
		onPick(name)
	})
}
