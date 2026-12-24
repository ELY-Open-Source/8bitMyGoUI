package chat

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type AttachmentChipOptions struct {
	// Width caps the name in dots; zero means 100.
	Width int
	// OnRemove hears the ×.
	OnRemove func()
}

// kinds pick a file's icon by its extension.
var kinds = map[string]*pixel.Sprite{
	".png": icon.Image, ".jpg": icon.Image, ".gif": icon.Image, ".mp3": icon.Music, ".wav": icon.Music, ".ogg": icon.Music,
	".mp4": icon.Video, ".mov": icon.Video, ".go": icon.Code, ".js": icon.Code, ".py": icon.Code,
	".txt": icon.FileText, ".md": icon.FileText, ".pdf": icon.FileText,
}

// AttachmentChip shows a file's icon, name, size and ×.
func AttachmentChip(name string, size int64, o AttachmentChipOptions) ui.Element {
	k := pixel.K()
	if size < 0 {
		panic(fmt.Sprintf("chat: attachment %q has size %d", name, size))
	}
	sp, ok := kinds[strings.ToLower(filepath.Ext(name))]
	if !ok {
		sp = icon.File
	}
	shown := line(name, pixel.Or("AttachmentChip Width", o.Width, 100))
	el := ui.Row().Style(style.Gap(k.D(3)), style.Padding(k.D(2), k.D(2), k.D(2), k.D(4)), style.Align(style.Center))
	pixel.Paint(k, el, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Notched, pixel.Face) }, nil)
	return el.Children(func() {
		display.Icon(sp, display.IconOptions{Slot: pixel.Faint})
		pixel.Text(shown, pixel.TextOptions{})
		pixel.Text(bytes(size), pixel.TextOptions{Slot: pixel.Faint})
		input.IconButton(pixel.Fixed(icon.Close), k.Msg("remove")+" "+name, func() {
			slog.Debug("8bit: attachment removed", "name", name)
			if o.OnRemove != nil {
				o.OnRemove()
			}
		}, input.IconButtonOptions{Variant: pixel.Fixed(input.Ghost), Size: input.Small})
	})
}

// bytes prints n in binary units, tenths below ten.
func bytes(n int64) string {
	v, units := float64(n), []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for v >= 1024 && i < len(units)-1 {
		v, i = v/1024, i+1
	}
	if i > 0 && v < 10 {
		return fmt.Sprintf("%.1f %s", v, units[i])
	}
	return fmt.Sprintf("%.0f %s", v, units[i])
}
