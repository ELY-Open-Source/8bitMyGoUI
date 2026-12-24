package gallery

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/files"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var storageEntries = []Entry{
	{414, "RecentFiles", "最近文件", "files", "What you touched lately, and how long ago.", demoRecentFiles},
	{415, "FilePreview", "文件预览", "files", "Pictures shrink to fit, text scrolls, and the rest says so.", demoFilePreview},
	{416, "ArchiveViewer", "压缩包", "files", "What is inside the zip, and how much squeezing saved. Headers sort.", demoArchiveViewer},
	{417, "FileDetails", "文件详情", "files", "Name, kind, size to the byte, and when it all happened.", demoFileDetails},
	{418, "SharePanel", "分享面板", "files", "A link to send and how much it lets them do. COPY takes it.", demoSharePanel},
	{419, "SyncStatus", "同步状态", "files", "All saved, saving (the arrows turn), or something went wrong.", demoSyncStatus},
	{420, "QuotaMeter", "配额", "files", "Storage as gems, like hearts in an old adventure. Low turns gold, then red.", demoQuotaMeter},
}

func demoRecentFiles(log func(string)) {
	now := ui.Current().Now()
	recent := []files.File{
		{ID: "SAVE1.SAV", Name: "SAVE1.SAV", Kind: files.Archive, Modified: now.Add(-20 * time.Second)},
		{ID: "CHEATS.TXT", Name: "CHEATS.TXT", Kind: files.Text, Modified: now.Add(-12 * time.Minute)},
		{ID: "MAP.PNG", Name: "MAP.PNG", Kind: files.Image, Modified: now.Add(-5 * time.Hour)},
		{ID: "THEME.MID", Name: "THEME.MID", Kind: files.Audio, Modified: now.Add(-30 * time.Hour)},
		{ID: "MAIN.GO", Name: "MAIN.GO", Kind: files.Code, Modified: now.Add(-9 * 24 * time.Hour)},
	}
	chosen := ui.NewSignal("")
	list := files.RecentFiles("Recent", recent, chosen, files.RecentFilesOptions{OnOpen: func(id string) { log("open " + id) }})
	list.OnChange(func() { log("chose " + chosen.Peek()) })
}

const cheats = "UP UP DOWN DOWN LEFT RIGHT LEFT RIGHT B A START.\n\nWorks on the title screen. Thirty lives, or so the playground said. Hold SELECT for the level select, but only on Tuesdays."

func demoFilePreview(log func(string)) {
	k := pixel.K()
	names := []string{"CHEATS.TXT", "SUNSET.PNG", "THEME.MID"}
	kind := ui.NewSignal(names[0])
	options := []input.Option{{ID: names[0], Label: names[0]}, {ID: names[1], Label: names[1]}, {ID: names[2], Label: names[2]}}
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		input.Segmented("File", options, kind).OnChange(func() {
			log([]string{"text", "picture", "no preview"}[slices.Index(names, kind.Peek())])
		})
		pixel.DynamicOn(kind.Get, func(name string) {
			var shown files.Preview
			switch name {
			case names[0]:
				shown.Text = cheats
			case names[1]:
				shown.Picture = sunset
			}
			files.FilePreview(name, pixel.Fixed(shown), files.FilePreviewOptions{H: 80})
		})
	})
}

func demoArchiveViewer(log func(string)) {
	entries := []files.Entry{
		{ID: "LEVELS/1-1.MAP", Path: "LEVELS/1-1.MAP", Size: 18_432, Packed: 3_120},
		{ID: "LEVELS/1-2.MAP", Path: "LEVELS/1-2.MAP", Size: 20_480, Packed: 3_604},
		{ID: "MUSIC/THEME.MID", Path: "MUSIC/THEME.MID", Size: 21_504, Packed: 19_800},
		{ID: "SPRITES.PNG", Path: "SPRITES.PNG", Size: 65_536, Packed: 64_900},
		{ID: "README.TXT", Path: "README.TXT", Size: 2_048, Packed: 900},
	}
	chosen := ui.NewSignal("")
	view := files.ArchiveViewer("LOOT.ZIP", entries, chosen, files.ArchiveViewerOptions{Height: 80, OnSort: func() { log("sorted") }})
	view.OnChange(func() { log("chose " + chosen.Peek()) })
}

func demoFileDetails(log func(string)) {
	files.FileDetails(pixel.Fixed(files.File{
		ID: "BOSS FIGHT.PNG", Name: "BOSS FIGHT.PNG", Kind: files.Image, Size: 1_234_567,
		Created:  time.Date(1998, 11, 21, 9, 30, 0, 0, time.UTC),
		Modified: time.Date(2026, 4, 1, 23, 59, 0, 0, time.UTC),
	}), files.FileDetailsOptions{})
}

func demoSharePanel(log func(string)) {
	access := ui.NewSignal(files.CanView)
	panel := files.SharePanel("Share", "https://8bit.example/s/UUDDLRLRBA", access, files.SharePanelOptions{OnCopy: func() { log("link copied") }})
	panel.OnChange(func() { log([]string{"view", "comment", "edit"}[access.Peek()]) })
}

func demoSyncStatus(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		for _, st := range []files.SyncState{files.Synced, files.Syncing, files.SyncFailed} {
			files.SyncStatus(pixel.Fixed(st), files.SyncStatusOptions{})
		}
	})
}

func demoQuotaMeter(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Gap(k.D(8))).Children(func() {
		for _, used := range []int64{3 << 30, 13 << 30, 16 << 30} {
			files.QuotaMeter("Storage", pixel.Fixed(used), pixel.Fixed(int64(15<<30)), files.QuotaMeterOptions{})
		}
	})
}
