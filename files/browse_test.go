package files_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/files"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var drive = files.Dir{ID: "c", Name: "C:", Files: []files.File{{ID: "boot", Name: "BOOT.INI", Kind: files.Text, Size: 10}}, Dirs: []files.Dir{
	{ID: "games", Name: "GAMES", Files: []files.File{{ID: "readme", Name: "README.TXT", Kind: files.Text, Size: 2048}}, Dirs: []files.Dir{
		{ID: "quest", Name: "QUEST", Files: []files.File{{ID: "save", Name: "SAVE.SAV", Kind: files.Archive, Size: 8192}, {ID: "map", Name: "MAP.PNG", Kind: files.Image, Size: 4096}}},
	}},
	{ID: "music", Name: "MUSIC"},
}}

func TestFileExplorerOpensAtThePathAndWalksFolders(t *testing.T) {
	path, file := ui.NewSignal("quest"), ui.NewSignal("map")
	opened, changed := 0, 0
	tt := view(t, 600, 400, newWorld(), func() {
		files.FileExplorer("Explorer", pixel.Fixed(drive), path, file, files.FileExplorerOptions{OnOpen: func(string) { opened++ }}).
			OnChange(func() { changed++ })
	})
	// The tree opens to QUEST; the list shows its files.
	if find(t, tt, "QUEST"); !tt.HasText("8.0 KB") {
		t.Fatalf("no sizes in %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	if path.Peek() != "games" || file.Peek() != "" || changed != 1 {
		t.Fatalf("Up chose %q, file %q, changed %d", path.Peek(), file.Peek(), changed)
	}
	find(t, tt, "GAMES")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if file.Peek() != "readme" || opened != 1 || changed != 2 {
		t.Fatalf("Down, Enter in the list chose %q, opened %d, changed %d", file.Peek(), opened, changed)
	}
	uitest.Set(tt, path, "quest")
	if !tt.HasText("8.0 KB") || changed != 2 {
		t.Fatalf("an outside Set: changed %d, texts %q", changed, tt.Texts())
	}
	for _, bad := range []string{"0/7", "1", ""} {
		mustPanic(t, "the folder "+bad, func() {
			view(t, 600, 400, newWorld(), func() {
				files.FileExplorer("E", pixel.Fixed(drive), ui.NewSignal(bad), ui.NewSignal(""), files.FileExplorerOptions{})
			})
		})
	}
}

func TestFileGridMovesByRowsAndOpens(t *testing.T) {
	grid := make([]files.File, 7)
	for i := range grid {
		n := string(rune('A' + i))
		grid[i] = files.File{ID: n, Name: n, Kind: files.Kind(i % 6), Size: 1}
	}
	sel := ui.NewSignal("")
	opened, changed := 0, 0
	// 400 pixels is 200 dots: three 64-dot cells a row.
	tt := view(t, 400, 400, newWorld(), func() {
		files.FileGrid("Files", grid, sel, files.FileGridOptions{OnOpen: func(string) { opened++ }}).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "E" || opened != 1 || changed != 3 {
		t.Fatalf("Right, Right, Down, Enter chose %q, opened %d, changed %d", sel.Peek(), opened, changed)
	}
	find(t, tt, "E")
	before := tt.Image()
	uitest.Set(tt, sel, "B")
	if changed != 3 || bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatalf("an outside Set: changed %d or the frame stayed", changed)
	}
	mustPanic(t, "a negative size", func() {
		view(t, 400, 400, newWorld(), func() {
			files.FileGrid("F", []files.File{{Name: "A", Size: -1}}, ui.NewSignal(""), files.FileGridOptions{})
		})
	})
}

func TestRecentFilesSayWhenAndOpen(t *testing.T) {
	wd := newWorld()
	recent := []files.File{
		{ID: "notes", Name: "NOTES.TXT", Kind: files.Text, Modified: wd.now.Add(-12 * time.Minute)},
		{ID: "song", Name: "SONG.MID", Kind: files.Audio, Modified: wd.now.Add(-30 * time.Hour)},
	}
	sel, opened, changed := ui.NewSignal(""), false, 0
	tt := view(t, 500, 300, wd, func() {
		files.RecentFiles("Recent", recent, sel, files.RecentFilesOptions{OnOpen: func(string) { opened = true }}).OnChange(func() { changed++ })
	})
	if !tt.HasText("12 MIN AGO") || !tt.HasText("YESTERDAY") {
		t.Fatalf("no times in %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "song" || !opened || changed != 2 {
		t.Fatalf("Down, Down, Enter chose %q, opened %v, changed %d", sel.Peek(), opened, changed)
	}
	before := tt.Image()
	uitest.Set(tt, sel, "notes")
	if changed != 2 || bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatalf("an outside Set: changed %d or the frame stayed", changed)
	}
}

func TestArchiveViewerSortsAndKeepsTheChoice(t *testing.T) {
	entries := []files.Entry{{ID: "b", Path: "B.TXT", Size: 300, Packed: 100}, {ID: "a", Path: "A.TXT", Size: 100, Packed: 50}, {ID: "c", Path: "C.TXT", Size: 200, Packed: 90}}
	sel, sorted, changed := ui.NewSignal("b"), false, 0
	tt := view(t, 600, 400, newWorld(), func() {
		files.ArchiveViewer("Zip", entries, sel, files.ArchiveViewerOptions{OnSort: func() { sorted = true }}).OnChange(func() { changed++ })
	})
	// By name B is the second row; Down reaches C.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "c" || changed != 1 {
		t.Fatalf("Down from B chose entry %q, want C; changed %d", sel.Peek(), changed)
	}
	// By size C sits in the middle; Down reaches B.
	sorted = false
	click(t, tt, "SIZE")
	if !sorted {
		t.Fatal("a header click did not report Sorted")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "b" || !tt.HasText("3 FILES: 600 B → 240 B") {
		t.Fatalf("by size, Down from C chose %q; texts %q", sel.Peek(), tt.Texts())
	}
	// Biggest first, B leads; Down reaches C.
	click(t, tt, "SIZE")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != "c" {
		t.Fatalf("by size falling, Down from B chose %q", sel.Peek())
	}
	before := tt.Image()
	uitest.Set(tt, sel, "a")
	if changed != 3 || bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatalf("an outside Set: changed %d or the frame stayed", changed)
	}
	mustPanic(t, "sizes past int64", func() {
		view(t, 600, 400, newWorld(), func() {
			files.ArchiveViewer("Z", []files.Entry{{ID: "a", Path: "A", Size: 1 << 62}, {ID: "b", Path: "B", Size: 1 << 62}, {ID: "c", Path: "C", Size: 1 << 62}}, ui.NewSignal(""), files.ArchiveViewerOptions{})
		})
	})
}

func TestPathBarClimbsToParents(t *testing.T) {
	got := ""
	parts := []input.Option{{ID: "c", Label: "C:"}, {ID: "games", Label: "GAMES"}, {ID: "quest", Label: "QUEST"}}
	tt := view(t, 600, 200, newWorld(), func() {
		files.PathBar("Path", parts, files.PathBarOptions{OnClick: func(id string) { got = id }})
	})
	click(t, tt, "GAMES")
	if got != "games" {
		t.Fatalf("clicking GAMES gave %q", got)
	}
	// The folders are one Tab stop; arrows walk them.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if got != "c" || !tt.Focused("C:") {
		t.Fatalf("Left, Enter gave %q", got)
	}
	got = ""
	click(t, tt, "QUEST")
	if got != "" {
		t.Fatalf("the folder you are in clicked as %q", got)
	}
}

func TestBrowsersRefuseNamelessThings(t *testing.T) {
	cases := map[string]func(){
		"twin folder IDs": func() {
			root := files.Dir{ID: "c", Name: "C:", Dirs: []files.Dir{{ID: "c", Name: "X"}}}
			files.FileExplorer("E", pixel.Fixed(root), ui.NewSignal("c"), ui.NewSignal(""), files.FileExplorerOptions{})
		},
		"a nameless folder": func() {
			root := files.Dir{ID: "c", Name: "C:", Dirs: []files.Dir{{ID: "x"}}}
			files.FileExplorer("E", pixel.Fixed(root), ui.NewSignal("c"), ui.NewSignal(""), files.FileExplorerOptions{})
		},
		"an empty path part": func() {
			files.PathBar("P", []input.Option{{ID: "c", Label: "C:"}, {ID: "e"}}, files.PathBarOptions{})
		},
		"a recent file with no time": func() {
			files.RecentFiles("R", []files.File{{Name: "A", Kind: files.Text}}, ui.NewSignal(""), files.RecentFilesOptions{})
		},
	}
	for name, build := range cases {
		mustPanic(t, name, func() { view(t, 600, 300, newWorld(), build) })
	}
}

func TestFileExplorerTreeFitsLongNames(t *testing.T) {
	root := files.Dir{ID: "c", Name: "C:", Dirs: []files.Dir{{ID: "g", Name: "GAMES", Dirs: []files.Dir{{ID: "q", Name: "THE VERY LONG QUEST"}}}}}
	path, file := ui.NewSignal("q"), ui.NewSignal("")
	tt := view(t, 900, 300, newWorld(), func() {
		files.FileExplorer("E", pixel.Fixed(root), path, file, files.FileExplorerOptions{})
	})
	// Depth 2 indents 20 dots; the arrow takes 12.
	if w := find(t, tt, "FOLDERS").W / 2; int(w) < 20+12+pixel.Measure("THE VERY LONG QUEST") {
		t.Fatalf("the tree is %v dots for a %d-dot name", w, pixel.Measure("THE VERY LONG QUEST"))
	}
}
