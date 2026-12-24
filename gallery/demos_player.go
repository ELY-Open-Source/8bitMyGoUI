package gallery

import (
	"fmt"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var playerEntries = []Entry{
	{396, "PalettePicker", "调色板选择", "account", "Each palette as a little live scene. Choose one and the sample wears it.", demoPalettePicker},
	{397, "VolumeMixer", "音量混合", "account", "Music, effects and voice, each on its own fader.", demoVolumeMixer},
	{398, "DifficultySelect", "难度选择", "account", "From EASY to NIGHTMARE, one skull a step. Choose wisely.", demoDifficultySelect},
	{399, "AccessibilityOptions", "无障碍", "account", "Reduce motion and the dot size; the sample below obeys at once.", demoAccessibilityOptions},
	{400, "AccountSwitcher", "账号切换", "account", "Four player slots in arcade colors. Empty ones wait for a friend.", demoAccountSwitcher},
	{401, "PlayerSelect", "玩家选择", "account", "1 PLAYER or 2 PLAYERS: the oldest question on the title screen.", demoPlayerSelect},
	{402, "TwoFactor", "两步验证", "account", "Six digits, typed or pasted. The bar is how long the code lives.", demoTwoFactor},
	{403, "About", "关于", "account", "The logo, the version, and the people to thank.", demoAbout},
	{404, "PatchNotes", "更新日志", "account", "What came, what was fixed, what changed, version by version.", demoPatchNotes},
	{405, "FeedbackForm", "反馈表", "account", "Stars and words. SEND waits until you rate.", demoFeedbackForm},
}

func demoPalettePicker(log func(string)) {
	k := pixel.K()
	palette := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		account.PalettePicker("Palette", palette).OnChange(func() { log("palette " + pixel.Palettes[palette.Peek()].Name) })
		// Choosing applies: the sample draws in the chosen palette.
		pixel.Scope(pixel.Settings{Palette: func() *pixel.Palette { return pixel.Palettes[palette.Get()] }}, func() {
			display.Sprite(slime, display.SpriteOptions{FPS: 4, Scale: 3})
		})
	})
}

func demoVolumeMixer(log func(string)) {
	mix := ui.NewSignal(account.Mix{BGM: 0.8, SE: 0.6, Voice: 0.9})
	account.VolumeMixer("Mixer", mix).OnChange(func() {
		m := mix.Peek()
		log(fmt.Sprintf("mix %.2f %.2f %.2f", m.BGM, m.SE, m.Voice))
	})
}

func demoDifficultySelect(log func(string)) {
	difficulty := ui.NewSignal(1)
	account.DifficultySelect("Difficulty", difficulty).OnChange(func() { log(fmt.Sprintf("difficulty %d", difficulty.Peek()+1)) })
}

func demoAccessibilityOptions(log func(string)) {
	k := pixel.K()
	access := ui.NewSignal(account.Access{Dot: 2})
	ui.Column().Style(style.Gap(k.D(8))).Children(func() {
		account.AccessibilityOptions("Access", access).OnChange(func() {
			log(fmt.Sprintf("reduce %v, dot %d", access.Peek().Reduce, access.Peek().Dot))
		})
		// Dot is read once: a new one remakes this.
		pixel.DynamicOn(func() int { return access.Get().Dot }, func(dot int) {
			pixel.Scope(pixel.Settings{Dot: dot, Reduce: func() bool { return access.Get().Reduce }}, func() {
				display.Sprite(slime, display.SpriteOptions{FPS: 4, Scale: 2})
			})
		})
	})
}

func demoAccountSwitcher(log func(string)) {
	slot := ui.NewSignal(0)
	account.AccountSwitcher("Players", [4]string{"Aria", "Brom", "", ""}, slot).OnChange(func() { log(fmt.Sprintf("P%d", slot.Peek()+1)) })
}

func demoPlayerSelect(log func(string)) {
	players := ui.NewSignal(1)
	account.PlayerSelect("Players", players, account.PlayerSelectOptions{OnChoose: func() {
		log(fmt.Sprintf("start %dP", players.Peek()))
	}}).OnChange(func() { log(fmt.Sprintf("%d players", players.Peek())) })
}

func demoTwoFactor(log func(string)) {
	code := ui.NewSignal("")
	account.TwoFactor("Login code", code, account.TwoFactorOptions{OnSubmit: func(string) { log("code sent") }}).
		OnChange(func() { log(fmt.Sprintf("%d digits", len(code.Peek()))) })
}

func demoAbout(log func(string)) {
	account.About("8BIT", "1.0.0", account.AboutOptions{Credits: []account.Credit{
		{Role: "Pixels and code", Name: "The 8bit team"}, {Role: "Native UI", Name: "MyGo"}, {Role: "Font", Name: "Ark Pixel"},
	}})
}

func demoPatchNotes(log func(string)) {
	account.PatchNotes("Patch notes", []account.Patch{
		{Version: "v1.1.0", Added: []string{"Palette cycling waterfalls"}, Fixed: []string{"The ghost in level 3 now leaves"}, Changed: []string{"Jump height +1 dot"}},
		{Version: "v1.0.0", Added: []string{"Everything"}},
	}, account.PatchNotesOptions{})
}

func demoFeedbackForm(log func(string)) {
	rating, words := ui.NewSignal(0), ui.NewSignal("")
	account.FeedbackForm("Feedback", rating, words, func() {
		log(fmt.Sprintf("sent %d stars", rating.Peek()))
		rating.Set(0)
		words.Set("")
	}, account.FeedbackFormOptions{})
}
