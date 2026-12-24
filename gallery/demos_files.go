package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/files"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var filesEntries = []Entry{
	{406, "FileExplorer", "文件管理器", "files", "Folders on the left, their files on the right. Double click opens.", demoFileExplorer},
	{407, "FileGrid", "文件网格", "files", "Big icons over short names. Arrows walk the grid; Enter opens.", demoFileGrid},
	{408, "FileIcon", "文件图标", "files", "Six kinds, placed dot by dot: folder, text, image, audio, code, archive.", demoFileIcon},
	{409, "PathBar", "路径栏", "files", "Where you are, folder by folder. Click one to climb back up.", demoPathBar},
	{410, "MemoryCard", "记忆卡", "files", "Fifteen blocks, like the grey card of old. DELETE frees one.", demoMemoryCard},
	{411, "DiskUsage", "磁盘占用", "files", "Where the room went, stacked in one bar.", demoDiskUsage},
	{412, "UploadQueue", "上传队列", "files", "Files on their way up. × calls one back.", demoUploadQueue},
	{413, "Trash", "回收站", "files", "A bin that looks full when it is. EMPTY takes it out.", demoTrash},
}

// disk is the demo's drive, from C: down.
var disk = files.Dir{ID: "0", Name: "C:", Files: []files.File{{ID: "AUTOEXEC.BAT", Name: "AUTOEXEC.BAT", Kind: files.Code, Size: 512}}, Dirs: []files.Dir{
	{ID: "0/0", Name: "GAMES", Dirs: []files.Dir{{ID: "0/0/0", Name: "HERO QUEST", Files: []files.File{
		{ID: "SAVE1.SAV", Name: "SAVE1.SAV", Kind: files.Archive, Size: 8192},
		{ID: "MAP.PNG", Name: "MAP.PNG", Kind: files.Image, Size: 48_000},
		{ID: "THEME.MID", Name: "THEME.MID", Kind: files.Audio, Size: 21_504},
		{ID: "CHEATS.TXT", Name: "CHEATS.TXT", Kind: files.Text, Size: 1_337},
	}}}, Files: []files.File{{ID: "README.TXT", Name: "README.TXT", Kind: files.Text, Size: 2_048}}},
	{ID: "0/1", Name: "MUSIC", Files: []files.File{
		{ID: "BOSS FIGHT.MID", Name: "BOSS FIGHT.MID", Kind: files.Audio, Size: 30_720},
		{ID: "CREDITS.MID", Name: "CREDITS.MID", Kind: files.Audio, Size: 12_288},
	}},
}}

// path is the demo path's folder names, root first.
var path = []string{"C:", "GAMES", "HERO QUEST", "SAVES"}

// fileAt is file id's place in dir, or -1.
func fileAt(d files.Dir, dir, id string) int {
	if d.ID == dir {
		return slices.IndexFunc(d.Files, func(f files.File) bool { return f.ID == id })
	}
	for _, sub := range d.Dirs {
		if i := fileAt(sub, dir, id); i >= 0 {
			return i
		}
	}
	return -1
}

func demoFileExplorer(log func(string)) {
	dir, file := ui.NewSignal("0/0/0"), ui.NewSignal("")
	at := func(id string) int { return fileAt(disk, dir.Peek(), id) }
	box := files.FileExplorer("Explorer", pixel.Fixed(disk), dir, file, files.FileExplorerOptions{OnOpen: func(id string) {
		log(fmt.Sprintf("open file %d", at(id)))
	}})
	box.OnChange(func() { log(fmt.Sprintf("folder %s, file %d", dir.Peek(), at(file.Peek()))) })
}

func demoFileGrid(log func(string)) {
	all := slices.Concat(disk.Dirs[0].Dirs[0].Files, []files.File{{ID: "SECRET LEVEL", Name: "SECRET LEVEL", Kind: files.Folder}})
	chosen := ui.NewSignal("")
	grid := files.FileGrid("Files", all, chosen, files.FileGridOptions{Height: 150, OnOpen: func(id string) { log("open " + id) }})
	grid.OnChange(func() { log("chose " + chosen.Peek()) })
}

func demoFileIcon(log func(string)) {
	k := pixel.K()
	kinds := []files.Kind{files.Folder, files.Text, files.Image, files.Audio, files.Code, files.Archive}
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		for _, scale := range []int{1, 2} {
			ui.Row().Style(style.Gap(k.D(6))).Children(func() {
				for _, kind := range kinds {
					files.FileIcon(kind, files.FileIconOptions{Scale: scale})
				}
			})
		}
	})
}

func demoPathBar(log func(string)) {
	at := ui.NewSignal(len(path) - 1)
	// Climbing up trims the path; the reset walks back down.
	parts := func() []input.Option {
		var out []input.Option
		for _, p := range path[:at.Get()+1] {
			out = append(out, input.Option{ID: p, Label: p})
		}
		return out
	}
	files.PathBar("Path", parts, files.PathBarOptions{OnClick: func(id string) {
		at.Set(slices.Index(path, id))
		log("up to " + id)
	}})
	pixel.Show(func() bool { return at.Get() < len(path)-1 }, func() {
		input.Button("BACK DOWN", func() {
			at.Set(len(path) - 1)
			log("down to " + path[at.Peek()])
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoMemoryCard(log func(string)) {
	saves := ui.NewSignalFunc([]files.Save{
		{ID: "HERO QUEST", Title: "HERO QUEST", Icon: icon.Sword},
		{ID: "SPACE RACE", Title: "SPACE RACE", Icon: icon.Star, Slot: pixel.Warn},
		{ID: "MONSTER FARM", Title: "MONSTER FARM", Icon: icon.Heart, Slot: pixel.Bad},
		{ID: "PUZZLE TOWER", Title: "PUZZLE TOWER", Icon: icon.Gem, Slot: pixel.Magic},
		{ID: "FISHING DAY", Title: "FISHING DAY", Icon: icon.Drop, Slot: pixel.Info},
	}, nil)
	block := ui.NewSignal(0)
	card := files.MemoryCard("Memory card 1", saves, block, files.MemoryCardOptions{OnDelete: func(id string) {
		log("deleted " + id)
		saves.Set(slices.DeleteFunc(slices.Clone(saves.Peek()), func(s files.Save) bool { return s.ID == id }))
	}})
	card.OnChange(func() { log(fmt.Sprintf("block %d", block.Peek()+1)) })
}

func demoDiskUsage(log func(string)) {
	files.DiskUsage("Disk", []files.Use{
		{ID: "GAMES", Name: "GAMES", Bytes: 41 << 30}, {ID: "SCREENSHOTS", Name: "SCREENSHOTS", Bytes: 6 << 30},
		{ID: "MUSIC", Name: "MUSIC", Bytes: 12 << 30}, {ID: "SAVES", Name: "SAVES", Bytes: 300 << 20},
	}, pixel.Fixed(int64(128<<30)), files.DiskUsageOptions{Width: 220})
}

func demoUploadQueue(log func(string)) {
	c := ui.Current()
	queue := ui.NewSignalFunc([]files.Upload{
		{ID: "SPEEDRUN.ZIP", Name: "SPEEDRUN.ZIP", Kind: files.Archive, Size: 9 << 20},
		{ID: "BOSS.PNG", Name: "BOSS.PNG", Kind: files.Image, Size: 3 << 20},
		{ID: "LEVEL 9.MAP", Name: "LEVEL 9.MAP", Kind: files.Code, Size: 1 << 20, Sent: 1 << 19, Failed: true},
	}, nil)
	const frame = time.Second / 4
	started := c.Now()
	// The demo sends a megabyte a second, row by row.
	steps := func(now time.Time) int { return min(60, int(max(0, now.Sub(started))/frame)) }
	now := pixel.At(func(now time.Time) time.Time {
		if n := steps(now); n < 60 {
			return started.Add(time.Duration(n+1) * frame)
		}
		return time.Time{}
	})
	ups := func() []files.Upload {
		sent := int64(steps(now.Get())) << 18
		out := slices.Clone(queue.Get())
		for i, u := range out {
			if !u.Failed {
				out[i].Sent = min(u.Size, sent)
				sent = max(0, sent-u.Size)
			}
		}
		return out
	}
	files.UploadQueue("Uploads", ups, files.UploadQueueOptions{OnCancel: func(id string) {
		log("canceled " + id)
		queue.Set(slices.DeleteFunc(slices.Clone(queue.Peek()), func(u files.Upload) bool { return u.ID == id }))
	}})
}

func demoTrash(log func(string)) {
	k := pixel.K()
	trash := ui.NewSignal(3)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		files.Trash("Trash", trash.Get, func() {
			log(fmt.Sprintf("emptied %d", trash.Peek()))
			trash.Set(0)
		})
		input.Button("THROW AWAY", func() {
			trash.Set(trash.Peek() + 1)
			log(fmt.Sprintf("threw one away: %d", trash.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}
