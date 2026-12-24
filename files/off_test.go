package files_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/files"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// offPalette counts dots no palette color matches.
func offPalette(img *image.RGBA) int {
	b := img.Bounds()
	return count(img, 0, 0, b.Dx()/2, b.Dy()/2, none)
}

func TestFilesStayOnThePaletteWhenOff(t *testing.T) {
	list := []files.File{{ID: "a", Name: "A.TXT", Kind: files.Text, Size: 1, Modified: newWorld().now}}
	builds := map[string]func() ui.Element{
		"explorer": func() ui.Element {
			return files.FileExplorer("X", pixel.Fixed(drive), ui.NewSignal("quest"), ui.NewSignal("save"), files.FileExplorerOptions{})
		},
		"grid": func() ui.Element {
			return files.FileGrid("X", list, ui.NewSignal("a"), files.FileGridOptions{})
		},
		"path": func() ui.Element {
			return files.PathBar("X", []input.Option{{ID: "c", Label: "C:"}, {ID: "a", Label: "A"}}, files.PathBarOptions{})
		},
		"card": func() ui.Element {
			return files.MemoryCard("X", []files.Save{{ID: "a", Title: "A", Icon: icon.Sword}}, ui.NewSignal(0), files.MemoryCardOptions{})
		},
		"uploads": func() ui.Element {
			return files.UploadQueue("X", []files.Upload{{ID: "a", Name: "A", Sent: 1, Size: 2}}, files.UploadQueueOptions{})
		},
		"trash": func() ui.Element {
			return files.Trash("X", pixel.Fixed(2), func() {})
		},
		"recent": func() ui.Element {
			return files.RecentFiles("X", list, ui.NewSignal("a"), files.RecentFilesOptions{})
		},
		"archive": func() ui.Element {
			return files.ArchiveViewer("X", []files.Entry{{ID: "a", Path: "A", Size: 2, Packed: 1}}, ui.NewSignal("a"), files.ArchiveViewerOptions{})
		},
		"share": func() ui.Element {
			return files.SharePanel("X", "https://x.example", ui.NewSignal(files.CanView), files.SharePanelOptions{})
		},
	}
	ran := 0
	for name, build := range builds {
		for _, inert := range []bool{false, true} {
			wd := newWorld()
			wd.inert = inert
			tt := view(t, 700, 400, wd, func() { build().Disabled(!inert) })
			tt.Frame()
			ran++
			if n := offPalette(tt.Image()); n != 0 {
				t.Errorf("%s, inert %v: %d pixels off the palette", name, inert, n)
			}
		}
	}
	if ran != 18 {
		t.Fatalf("%d cases ran", ran)
	}
}
