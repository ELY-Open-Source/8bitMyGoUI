package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var screenEntries = []Entry{
	{269, "SaveSlots", "存档位", "game", "Three files: where you are and how long you've played. Empty ones start anew.", demoSaveSlots},
	{270, "TitleScreen", "标题画面", "game", "Logo, PRESS START, then the menu. Escape goes back.", demoTitleScreen},
	{271, "PressStart", "按下开始", "game", "Blinks politely until you press something.", demoPressStart},
	{272, "OptionsMenu", "选项菜单", "game", "Up and Down pick a row; ◀ ▶ change it.", demoOptionsMenu},
	{273, "GameOver", "游戏结束", "game", "GAME OVER dithers in. CONTINUE? Of course you will.", demoGameOver},
	{274, "Credits", "制作人员", "game", "Credits roll up and rest on the last name.", demoCredits},
	{275, "EndingCard", "结局卡", "game", "THE END, dithering in on the dark.", demoEndingCard},
	{276, "LoadingTips", "加载提示", "game", "A tip every four seconds while the bar fills.", demoLoadingTips},
	{277, "Letterbox", "宽银幕", "game", "Cutscene bars slide in and out in four steps.", demoLetterbox},
	{278, "MissionBrief", "任务简报", "game", "The map, the objectives, and a big START.", demoMissionBrief},
	{279, "Achievements", "成就墙", "game", "Earned awards shine; locked ones are shadows with a hint.", demoAchievements},
}

func demoSaveSlots(log func(string)) {
	saves := []game.Save{{ID: "1", Place: "Slime Woods", Played: 3*time.Hour + 25*time.Minute, Portrait: game.Hero}, {ID: "2"}, {ID: "3", Place: "Castle Gate", Played: 12 * time.Minute, Portrait: game.Hero}}
	slot := ui.NewSignal("1")
	game.SaveSlots("Save files", saves, slot, game.SaveSlotsOptions{OnChoose: func(id string) { log("load file " + id) }}).
		OnChange(func() { log("file " + slot.Peek()) })
}

func demoTitleScreen(log func(string)) {
	started := ui.NewSignal(false)
	game.TitleScreen("SLIME QUEST", started, func(chosen int) { log([]string{"new game", "continue", "options"}[chosen]) },
		game.TitleScreenOptions{Saved: pixel.Fixed(true)}).
		OnChange(func() { log(fmt.Sprintf("started %v", started.Peek())) })
}

func demoPressStart(log func(string)) {
	game.PressStart(func() { log("here we go!") })
}

func demoOptionsMenu(log func(string)) {
	speed, bgm, sfx, rumble := ui.NewSignal(1), ui.NewSignal(7), ui.NewSignal(5), ui.NewSignal(0)
	settings := []game.Setting{
		{ID: "speed", Name: "TEXT SPEED", Choices: []string{"SLOW", "NORMAL", "FAST"}, Value: speed},
		{ID: "bgm", Name: "BGM", Max: 10, Value: bgm}, {ID: "sfx", Name: "SFX", Max: 10, Value: sfx},
		{ID: "rumble", Name: "RUMBLE", Choices: []string{"OFF", "ON"}, Value: rumble},
	}
	values := func() [4]int { return [4]int{speed.Peek(), bgm.Peek(), sfx.Peek(), rumble.Peek()} }
	last := values()
	game.OptionsMenu("Options", settings, ui.NewSignal("speed")).OnChange(func() {
		// A row move is an edit too; log only values.
		if v := values(); v != last {
			last = v
			log(fmt.Sprintf("speed %d, bgm %d, sfx %d, rumble %d", v[0], v[1], v[2], v[3]))
		}
	})
}

func demoGameOver(log func(string)) {
	game.GameOver(func() { log("never give up") }, func() { log("see you next time") })
}

func demoCredits(log func(string)) {
	k := pixel.K()
	roll := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
		credits := []game.Credit{{Heading: "DIRECTOR", Names: []string{"A Slime"}}, {Heading: "PIXELS", Names: []string{"Aria", "Brom"}},
			{Heading: "MUSIC", Names: []string{"The Bard"}}, {Heading: "THANK YOU", Names: []string{"for playing!"}}}
		game.Credits("Credits", credits, game.CreditsOptions{Cue: roll.Get, OnDone: func() { log("the end of the credits") }})
		small("ROLL AGAIN", func() {
			roll.Set(roll.Peek() + 1)
			log("rolling")
		}, nil)
	})
}

func demoEndingCard(log func(string)) {
	k := pixel.K()
	ending := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.EndingCard(game.EndingCardOptions{Cue: ending.Get})
		small("AGAIN", func() {
			ending.Set(ending.Peek() + 1)
			log("fade in")
		}, nil)
	})
}

func demoLoadingTips(log func(string)) {
	c := ui.Current()
	start := ui.NewSignal(c.Now())
	loads := 0
	// The pretend load takes eight seconds, then starts over.
	done := since(start.Get, 10, 80)
	ui.Watch(done, func(n, _ int) {
		if n == 80 {
			start.Set(c.Now())
			loads++
			log(fmt.Sprintf("loaded %d times", loads))
		}
	})
	tips := []string{"Slimes fear fire. Mostly.", "Save often. Then save again.", "The cat is in the tower."}
	game.LoadingTips(tips, func() float64 { return float64(done()) / 80 }, game.LoadingTipsOptions{})
}

func demoLetterbox(log func(string)) {
	k := pixel.K()
	cutscene := ui.NewSignal(false)
	ui.Column().Style(style.Gap(k.D(6)), style.Align(style.Start)).Children(func() {
		game.Letterbox(cutscene, game.LetterboxOptions{}, func() {
			scene := ui.Box().Style(style.Width(k.D(200)), style.Height(k.D(80)))
			pixel.Paint(k, scene, func(g pixel.Canvas) {
				g.Dither(0, 0, g.W, g.H, pixel.Well, pixel.Info, 4)
				g.Rect(0, g.H-16, g.W, 16, pixel.Good)
				g.Sprite(90, g.H-16-slime.H, slime, 0, pixel.Ink, 1)
			}, nil)
		})
		input.Toggle("CUTSCENE", cutscene, input.ToggleOptions{Size: input.Small}).
			OnChange(func() { log(fmt.Sprintf("cutscene %v", cutscene.Peek())) })
	})
}

func demoMissionBrief(log func(string)) {
	q := game.Quest{ID: "mittens", Title: "Rescue Mittens", Objectives: []game.Objective{{Text: "Reach the tower", Need: 1}, {Text: "Beat the bats", Have: 1, Need: 3}}}
	area := []string{`############`, `#..""..~~..#`, `#..""...~..#`, `#....##....#`, `############`}
	game.MissionBrief(pixel.Fixed(q), area, pixel.Fixed(game.Spot{X: 2, Y: 3}), []game.Marker{{Spot: game.Spot{X: 9, Y: 1}, Slot: pixel.Warn}}, func() { log("mission start!") })
}

func demoAchievements(log func(string)) {
	awards := []game.Award{
		{ID: "blood", Sprite: icon.Sword, Name: "First blood", How: "Win your first fight.", Unlocked: true},
		{ID: "rich", Sprite: icon.Coin, Name: "Rich", How: "Carry 1000 gold.", Unlocked: true},
		{ID: "king", Sprite: icon.Crown, Name: "Kingslayer", How: "Beat the Slime King."},
		{ID: "cat", Sprite: icon.Heart, Name: "Cat person", How: "Bring Mittens home.", Unlocked: true},
		{ID: "oops", Sprite: icon.Skull, Name: "Oops", How: "Fall in a pit 10 times."},
		{ID: "all", Sprite: icon.Star, Name: "Completionist", How: "Earn every award."},
	}
	award := ui.NewSignal(awards[0].ID)
	game.Achievements("Awards", awards, award, game.AchievementsOptions{Columns: 3}).OnChange(func() {
		log(awards[slices.IndexFunc(awards, func(a game.Award) bool { return a.ID == award.Peek() })].Name)
	})
}
