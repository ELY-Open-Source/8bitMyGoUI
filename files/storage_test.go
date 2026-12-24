package files_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/files"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestMemoryCardChoosesAndDeletes(t *testing.T) {
	saves := []files.Save{{ID: "q", Title: "QUEST", Icon: icon.Sword}, {ID: "r", Title: "RACE", Icon: icon.Star, Slot: pixel.Magic}}
	block, deleted, changed := ui.NewSignal(0), "", 0
	tt := view(t, 400, 400, newWorld(), func() {
		files.MemoryCard("Card", saves, block, files.MemoryCardOptions{OnDelete: func(id string) { deleted = id }}).
			OnChange(func() { changed++ })
	})
	x, y, _, _ := dots(find(t, tt, "Card"))
	// The sword keeps its colors; Slot inks the star.
	if count(tt.Image(), x+1, y+1, 24, 24, pixel.Warn) == 0 || count(tt.Image(), x+27, y+1, 24, 24, pixel.Magic) == 0 {
		t.Fatal("the sword or the Magic star is missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	click(t, tt, "DELETE RACE")
	if block.Peek() != 1 || deleted != "r" || changed != 1 {
		t.Fatalf("Right, DELETE chose %d, deleted %q, changed %d", block.Peek(), deleted, changed)
	}
	// A free block has nothing to delete.
	deleted = ""
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	click(t, tt, "DELETE FREE")
	if block.Peek() != 6 || deleted != "" || !tt.HasText("2/15 BLOCKS") {
		t.Fatalf("on a free block DELETE gave %q at %d", deleted, block.Peek())
	}
	uitest.Set(tt, block, 0)
	if _, ok := tt.Tester.Find("DELETE QUEST"); !ok || changed != 2 {
		t.Fatalf("an outside Set: changed %d, texts %q", changed, tt.Texts())
	}
	mustPanic(t, "sixteen saves", func() {
		b, full := ui.NewSignal(0), make([]files.Save, 16)
		for i := range full {
			full[i] = files.Save{Title: "S", Icon: icon.Star}
		}
		view(t, 400, 400, newWorld(), func() { files.MemoryCard("C", full, b, files.MemoryCardOptions{}) })
	})
	mustPanic(t, "twin save IDs", func() {
		twins := []files.Save{{ID: "q", Title: "A", Icon: icon.Star}, {ID: "q", Title: "B", Icon: icon.Star}}
		view(t, 400, 400, newWorld(), func() { files.MemoryCard("C", twins, ui.NewSignal(0), files.MemoryCardOptions{}) })
	})
}

func TestDiskUsageSharesTheBar(t *testing.T) {
	tt := view(t, 500, 400, newWorld(), func() {
		files.DiskUsage("Disk", []files.Use{{ID: "g", Name: "GAMES", Bytes: 1 << 30}, {ID: "m", Name: "MUSIC", Bytes: 1 << 30, Slot: pixel.Magic}}, pixel.Fixed[int64](4<<30), files.DiskUsageOptions{Width: 204})
	})
	x, y, w, _ := dots(find(t, tt, "Disk"))
	img := tt.Image()
	// A quarter each, out of a 200-dot inside.
	if g, m := count(img, x, y+5, w, 1, pixel.Info), count(img, x, y+5, w, 1, pixel.Magic); g != 50 || m != 50 {
		t.Fatalf("GAMES fills %d, MUSIC %d, want 50 each", g, m)
	}
	for _, s := range []string{"GAMES", "1.0 GB", "FREE", "2.0 GB"} {
		find(t, tt, s)
	}
	mustPanic(t, "more than the disk", func() {
		view(t, 500, 400, newWorld(), func() {
			files.DiskUsage("D", []files.Use{{ID: "a", Name: "A", Bytes: 3}, {ID: "b", Name: "B", Bytes: 2}}, pixel.Fixed[int64](4), files.DiskUsageOptions{})
		})
	})
}

func TestUploadQueueCancelsAndFinishes(t *testing.T) {
	ups := []files.Upload{{ID: "a", Name: "A.ZIP", Kind: files.Archive, Sent: 5, Size: 10}, {ID: "b", Name: "B.PNG", Kind: files.Image, Sent: 10, Size: 10}, {ID: "c", Name: "C.GO", Kind: files.Code, Sent: 1, Size: 10, Failed: true}}
	canceled := ""
	tt := view(t, 600, 400, newWorld(), func() {
		files.UploadQueue("Up", ups, files.UploadQueueOptions{OnCancel: func(id string) { canceled = id }})
	})
	click(t, tt, "CANCEL C.GO")
	if canceled != "c" {
		t.Fatalf("CANCEL C.GO gave %q", canceled)
	}
	// Done has no cancel; failed says so.
	if _, ok := tt.Tester.Find("CANCEL B.PNG"); ok || !tt.HasText("DONE") || !tt.HasText("FAILED") {
		t.Fatalf("texts %q", tt.Texts())
	}
	mustPanic(t, "more sent than the size", func() {
		view(t, 600, 400, newWorld(), func() {
			files.UploadQueue("U", []files.Upload{{Name: "A", Sent: 11, Size: 10}}, files.UploadQueueOptions{})
		})
	})
}

func TestTrashEmptiesOnlyWhenFull(t *testing.T) {
	n, emptied := ui.NewSignal(3), 0
	tt := view(t, 400, 200, newWorld(), func() {
		files.Trash("Bin", n.Get, func() {
			emptied++
			n.Set(0)
		})
	})
	x, y, _, h := dots(find(t, tt, "Bin"))
	// The bin sits mid-row; paper adds Lit dots while full.
	y += (h - 32) / 2
	full := count(tt.Image(), x, y, 32, 32, pixel.Lit)
	click(t, tt, "EMPTY")
	// Off now, so Tester.Click does nothing.
	click(t, tt, "EMPTY")
	if bare := count(tt.Image(), x, y, 32, 32, pixel.Lit); emptied != 1 || !tt.HasText("NO ITEMS") || full != bare+8 {
		t.Fatalf("emptied %d times; Lit %d full, %d bare; texts %q", emptied, full, bare, tt.Texts())
	}
	mustPanic(t, "-1 in the bin", func() {
		view(t, 400, 200, newWorld(), func() { files.Trash("B", pixel.Fixed(-1), func() {}) })
	})
}

func TestFilePreviewShowsPictureTextOrNothing(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	img.SetRGBA(0, 0, color.RGBA{A: 255})
	pv := ui.NewSignal(files.Preview{Picture: img})
	tt := view(t, 600, 400, newWorld(), func() {
		files.FilePreview("A.PNG", pv.Get, files.FilePreviewOptions{W: 100, H: 60})
	})
	// 40×20 fits 100×60 twice over, by whole steps.
	if r := find(t, tt, "PREVIEW"); r.W != 2*80 || r.H != 2*40 {
		t.Fatalf("the picture is %v, want 80×40 dots", r)
	}
	uitest.Set(tt, pv, files.Preview{Text: "LINE ONE"})
	// The text scrolls in the pane's full height.
	if !tt.HasText("LINE ONE") || find(t, tt, "PREVIEW").H != 2*60 {
		t.Fatalf("the text pane %v: %q", find(t, tt, "PREVIEW"), tt.Texts())
	}
	// New text keeps the pane, so the focus stays.
	tt.Key(0, ui.KeyTab)
	uitest.Set(tt, pv, files.Preview{Text: "LINE TWO"})
	if !tt.HasText("LINE TWO") || !tt.Focused("PREVIEW") {
		t.Fatalf("after new text: focused %v, texts %q", tt.Focused("PREVIEW"), tt.Texts())
	}
	uitest.Set(tt, pv, files.Preview{Picture: img})
	uitest.Set(tt, pv, files.Preview{})
	if !tt.HasText("NO PREVIEW") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestFileDetailsReadsEveryField(t *testing.T) {
	f := files.File{Name: "BOSS.PNG", Kind: files.Image, Size: 1_234_567, Modified: time.Date(2026, 4, 1, 23, 59, 0, 0, time.UTC)}
	tt := view(t, 600, 400, newWorld(), func() {
		files.FileDetails(pixel.Fixed(f), files.FileDetailsOptions{})
	})
	// No creation date reads as a lone dash.
	for _, s := range []string{"1.2 MB (1,234,567 B)", "-", "2026-04-01 23:59"} {
		find(t, tt, s)
	}
	// IMAGE names the icon, then fills the KIND row.
	if n := strings.Count(strings.Join(tt.Texts(), "|"), "IMAGE"); n != 2 {
		t.Fatalf("IMAGE shows %d times in %q", n, tt.Texts())
	}
}

func TestSharePanelCopiesAndKeepsTheLinkOutOfTheLog(t *testing.T) {
	wd := newWorld()
	access, changed, copied := ui.NewSignal(files.CanView), 0, 0
	const link = "https://x.example/s/SECRET"
	tt := view(t, 600, 300, wd, func() {
		files.SharePanel("Share", link, access, files.SharePanelOptions{OnCopy: func() { copied++ }}).OnChange(func() { changed++ })
	})
	log := logged(func() {
		click(t, tt, "COPY")
		click(t, tt, "EDIT")
	})
	if tt.Clipboard() != link || access.Peek() != files.CanEdit || changed != 1 || copied != 1 || !tt.HasText("COPIED!") || strings.Contains(log, "SECRET") {
		t.Fatalf("clipboard %q, access %d; log:\n%s", tt.Clipboard(), access.Peek(), log)
	}
	later(tt, 3*time.Second)
	if !tt.HasText("COPY") || tt.HasText("COPIED!") {
		t.Fatalf("COPIED! stayed: %q", tt.Texts())
	}
	before := tt.Image()
	uitest.Set(tt, access, files.CanView)
	if changed != 1 || bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatalf("an outside Set: changed %d or the frame stayed", changed)
	}
	mustPanic(t, "an access past EDIT", func() {
		a := ui.NewSignal(files.Access(3))
		view(t, 600, 300, newWorld(), func() { files.SharePanel("S", link, a, files.SharePanelOptions{}) })
	})
}

func TestSyncStatusTurnsWhileSyncing(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		tt := view(t, 300, 100, wd, func() {
			files.SyncStatus(pixel.Fixed(files.Syncing), files.SyncStatusOptions{})
		})
		x, y, _, _ := dots(find(t, tt, "SYNCING"))
		before := badge(tt, x+7, y+8)
		later(tt, 250*time.Millisecond)
		// Work under way keeps turning, even under Reduce Motion.
		if badge(tt, x+7, y+8) == before {
			t.Errorf("reduce %v: the arrows held still", reduce)
		}
	}
	tt := view(t, 300, 100, newWorld(), func() {
		files.SyncStatus(pixel.Fixed(files.SyncFailed), files.SyncStatusOptions{})
	})
	x, y, w, h := dots(find(t, tt, "SYNC FAILED"))
	if count(tt.Image(), x+16, y, w-16, h, pixel.Bad) == 0 {
		t.Fatal("SYNC FAILED is not written in Bad")
	}
	mustPanic(t, "a fourth state", func() {
		view(t, 300, 100, newWorld(), func() { files.SyncStatus(pixel.Fixed[files.SyncState](3), files.SyncStatusOptions{}) })
	})
}

func TestQuotaMeterFillsGemsByHalves(t *testing.T) {
	for _, tc := range []struct {
		used  int64
		slot  pixel.Slot
		fills int
	}{{3, pixel.Info, 9}, {9, pixel.Warn, 28}, {12, pixel.Bad, 38}, {math.MaxInt64, pixel.Bad, 38}} {
		tt := view(t, 400, 200, newWorld(), func() {
			files.QuotaMeter("Space", pixel.Fixed(tc.used), pixel.Fixed[int64](10), files.QuotaMeterOptions{Gems: 2})
		})
		x, y, _, _ := dots(find(t, tt, "Space"))
		// A gem inks nineteen dots, its left half nine.
		if n := count(tt.Image(), x, y, 17, 7, tc.slot); n != tc.fills {
			t.Errorf("%d of 10: %d dots of slot %d, want %d", tc.used, n, tc.slot, tc.fills)
		}
	}
	mustPanic(t, "41 gems", func() {
		view(t, 400, 200, newWorld(), func() {
			files.QuotaMeter("S", pixel.Fixed[int64](1), pixel.Fixed[int64](2), files.QuotaMeterOptions{Gems: 41})
		})
	})
}

func TestFileIconsDiffer(t *testing.T) {
	kinds := []files.Kind{files.Folder, files.Text, files.Image, files.Audio, files.Code, files.Archive}
	tt := view(t, 400, 200, newWorld(), func() {
		ui.Row().Children(func() {
			for _, k := range kinds {
				files.FileIcon(k, files.FileIconOptions{Scale: 2})
			}
		})
	})
	// S7: icons are 12 dots square, here at scale 2.
	if r := find(t, tt, "FOLDER"); r.W != 2*24 || r.H != 2*24 {
		t.Fatalf("a FileIcon at scale 2 is %v", r)
	}
	seen := map[string]bool{}
	for _, name := range []string{"FOLDER", "TEXT", "IMAGE", "AUDIO", "CODE", "ARCHIVE"} {
		x, y, w, h := dots(find(t, tt, name))
		var b strings.Builder
		for j := y; j < y+h; j += 2 {
			for i := x; i < x+w; i += 2 {
				b.WriteByte(byte(at(tt.Image(), i, j)))
			}
		}
		seen[b.String()] = true
	}
	if len(seen) != len(kinds) {
		t.Fatalf("%d kinds look alike", len(kinds)-len(seen))
	}
	mustPanic(t, "scale 5", func() {
		view(t, 400, 200, newWorld(), func() { files.FileIcon(files.Text, files.FileIconOptions{Scale: 5}) })
	})
	mustPanic(t, "a kind past the six", func() {
		view(t, 400, 200, newWorld(), func() { files.FileIcon(6, files.FileIconOptions{}) })
	})
}

// badge is the slots of the 7×7 mark there.
func badge(tt *uitest.Window, x, y int) string {
	var b strings.Builder
	for j := y; j < y+7; j++ {
		for i := x; i < x+7; i++ {
			b.WriteByte(byte(at(tt.Image(), i, j)))
		}
	}
	return b.String()
}

func TestUploadQueueRowsFitTheirWidth(t *testing.T) {
	ups := []files.Upload{{ID: "a", Name: "A.ZIP", Kind: files.Archive, Sent: 5, Size: 10}}
	tt := view(t, 600, 300, newWorld(), func() {
		files.UploadQueue("Up", ups, files.UploadQueueOptions{})
	})
	q, b := find(t, tt, "Up"), find(t, tt, "CANCEL A.ZIP")
	// The ✕ keeps its 16 dots inside the 240-dot queue.
	if b.W != 2*16 || b.X+b.W > q.X+q.W {
		t.Fatalf("the ✕ is %v in a queue of %v", b, q)
	}
}

func TestMemoryCardFitsAFullCard(t *testing.T) {
	full, b := make([]files.Save, 15), ui.NewSignal(0)
	for i := range full {
		full[i] = files.Save{ID: strconv.Itoa(i), Title: "HERO QUEST", Icon: icon.Star}
	}
	tt := view(t, 500, 400, newWorld(), func() {
		files.MemoryCard("Card", full, b, files.MemoryCardOptions{})
	})
	card := find(t, tt, "Card")
	// Every line stays within the grid's 130 dots.
	for _, s := range []string{"15/15 BLOCKS", "HERO QUEST", "DELETE HERO QUEST"} {
		if r := find(t, tt, s); r.X < card.X || r.X+r.W > card.X+card.W {
			t.Errorf("%q at %v spills out of %v", s, r, card)
		}
	}
}

func TestUploadQueueFocusFollowsItsRow(t *testing.T) {
	ups := ui.NewSignalFunc([]files.Upload{{ID: "a", Name: "A.ZIP", Sent: 1, Size: 9}, {ID: "b", Name: "B.ZIP", Sent: 1, Size: 9}, {ID: "c", Name: "C.ZIP", Sent: 1, Size: 9}}, nil)
	gone := ""
	tt := view(t, 600, 400, newWorld(), func() {
		files.UploadQueue("Up", ups, files.UploadQueueOptions{OnCancel: func(id string) { gone = id }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	// A leaves; the focus stays on B's ✕, not C's.
	uitest.Set(tt, ups, ups.Peek()[1:])
	tt.Key(0, ui.KeyEnter)
	if gone != "b" {
		t.Fatalf("Enter after A left canceled %q", gone)
	}
	// Progress keeps the row, so the focus stays.
	moved := slices.Clone(ups.Peek())
	moved[0].Sent, gone = 5, ""
	uitest.Set(tt, ups, moved)
	tt.Key(0, ui.KeyEnter)
	if gone != "b" {
		t.Fatalf("Enter after progress canceled %q", gone)
	}
	for name, bad := range map[string][]files.Upload{
		"a bar of no dots": {{Name: "A", Sent: 1, Size: 2}},
		"two A uploads":    {{Name: "A", Sent: 1, Size: 2}, {Name: "A", Sent: 1, Size: 2}},
	} {
		w := 59
		if len(bad) == 2 {
			w = 0
		}
		mustPanic(t, name, func() {
			view(t, 600, 400, newWorld(), func() { files.UploadQueue("U", bad, files.UploadQueueOptions{Width: w}) })
		})
	}
}
