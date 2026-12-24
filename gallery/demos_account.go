package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/account"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/ui"
)

var accountEntries = []Entry{
	{386, "SettingsList", "设置列表", "account", "Labels on the left, controls on the right, sections on top. Tidy.", demoSettingsList},
	{387, "OptionCycler", "选项切换", "account", "◀ and ▶ walk the choices; past the end it comes around.", demoOptionCycler},
	{388, "KeyBindings", "按键绑定", "account", "Enter, then press the new key. Two actions on one key glow red.", demoKeyBindings},
	{389, "ControllerMap", "手柄图", "account", "Which button does what, with lines to prove it.", demoControllerMap},
	{390, "ProfileCard", "玩家卡", "account", "Face, name, level, title and the numbers that matter.", demoProfileCard},
	{391, "CharacterCreator", "角色创建", "account", "Cycle hair, eyes, outfit and colors; the hero changes as you do.", demoCharacterCreator},
	{392, "LoginForm", "登录表单", "account", "Try player1 and hunter2. Anything else, and the form shakes its head.", demoLoginForm},
	{393, "PasswordGrid", "密码网格", "account", "Spell a password from the grid, as cartridges once asked. Try JUSTINBAILEY.", demoPasswordGrid},
	{394, "SessionList", "会话设备", "account", "Every device still signed in, and a way to kick each out.", demoSessionList},
	{395, "LanguagePicker", "语言选择", "account", "Languages by their own names, flags beside. ▶ marks yours.", demoLanguagePicker},
}

var speeds = []input.Option{{ID: "SLOW", Label: "SLOW"}, {ID: "NORMAL", Label: "NORMAL"}, {ID: "FAST", Label: "FAST"}, {ID: "INSTANT", Label: "INSTANT"}}

func demoSettingsList(log func(string)) {
	music, sfx, fullscreen, scanlines := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
	toggle := func(label string, on *ui.Signal[bool]) func() {
		return func() {
			// The row shows the label; the switch says it aloud.
			input.Switch("", on, input.SwitchOptions{Label: label}).OnChange(func() { log(fmt.Sprintf("%s %v", label, on.Peek())) })
		}
	}
	account.SettingsList("Settings", []account.SettingsSection{
		{Title: "AUDIO", Settings: []account.Setting{{Label: "Music", Control: toggle("Music", music)}, {Label: "Sound effects", Control: toggle("Sound effects", sfx)}}},
		{Title: "VIDEO", Settings: []account.Setting{{Label: "Full screen", Control: toggle("Full screen", fullscreen)}, {Label: "Scanlines", Control: toggle("Scanlines", scanlines)}}},
		{Title: "GAME", Settings: []account.Setting{{Label: "Text speed", Control: func() {
			speed := ui.NewSignal("NORMAL")
			account.OptionCycler("Text speed", speeds, speed, account.OptionCyclerOptions{}).OnChange(func() { log("text speed " + speed.Peek()) })
		}}}},
	}, account.SettingsListOptions{})
}

func demoOptionCycler(log func(string)) {
	speed := ui.NewSignal("NORMAL")
	account.OptionCycler("Text speed", speeds, speed, account.OptionCyclerOptions{}).OnChange(func() { log("text speed " + speed.Peek()) })
}

func demoKeyBindings(log func(string)) {
	binds := ui.NewSignalFunc([]account.Binding{
		{ID: "Jump", Action: "Jump", Key: ui.KeySpace}, {ID: "Attack", Action: "Attack", Key: ui.KeyZ},
		{ID: "Dash", Action: "Dash", Key: ui.KeyZ}, {ID: "Map", Action: "Map", Key: ui.KeyM},
	}, nil)
	account.KeyBindings("Controls", binds, account.KeyBindingsOptions{}).OnChange(func() { log("rebound") })
}

func demoControllerMap(log func(string)) {
	account.ControllerMap("Pad", map[account.PadButton]string{
		account.DPad: "MOVE", account.ButtonA: "JUMP", account.ButtonB: "RUN", account.ButtonX: "MAP", account.ButtonY: "ITEM",
		account.ShoulderL: "PREV", account.ShoulderR: "NEXT", account.Start: "PAUSE", account.Select: "MENU",
	}, account.ControllerMapOptions{})
}

func demoProfileCard(log func(string)) {
	account.ProfileCard(account.Profile{Name: "Aria", Title: "Dragon Slayer", Level: 12, Stats: []account.Stat{
		{Name: "HP", Value: 30, Max: 40}, {Name: "MP", Value: 12, Max: 20}, {Name: "EXP", Value: 640, Max: 1000},
	}}, account.ProfileCardOptions{})
}

func demoCharacterCreator(log func(string)) {
	look := ui.NewSignal(account.Look{})
	account.CharacterCreator("New hero", look).OnChange(func() { log(fmt.Sprintf("look %+v", look.Peek())) })
}

func demoLoginForm(log func(string)) {
	name, password, failures := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(0)
	account.LoginForm("WELCOME BACK", name, password, func() {
		// The demo checks; a real game asks its server.
		if name.Peek() == "player1" && password.Peek() == "hunter2" {
			log("logged in")
		} else {
			failures.Set(failures.Peek() + 1)
			log("wrong name or password")
		}
	}, account.LoginFormOptions{Failures: failures.Get})
}

func demoPasswordGrid(log func(string)) {
	grid := ui.NewSignal("")
	account.PasswordGrid("Password", grid, account.PasswordGridOptions{OnSubmit: func(word string) {
		if word == "JUSTINBAILEY" {
			log("suit off. you know the one.")
		} else {
			log("wrong password")
		}
	}}).OnChange(func() { log(fmt.Sprintf("%d of 12", len(grid.Peek()))) })
}

func demoSessionList(log func(string)) {
	now := ui.Current().Now()
	sessions := ui.NewSignalFunc([]account.Session{
		{ID: "This laptop", Device: "This laptop", Icon: icon.Globe, Seen: now, Current: true},
		{ID: "Game console", Device: "Game console", Icon: icon.Gamepad, Seen: now.Add(-2 * time.Hour)},
		{ID: "Old phone", Device: "Old phone", Icon: icon.Phone, Seen: now.Add(-72 * time.Hour)},
	}, nil)
	account.SessionList("Signed in", sessions, func(id string) {
		log("signed out " + id)
		sessions.Set(slices.DeleteFunc(slices.Clone(sessions.Peek()), func(s account.Session) bool { return s.ID == id }))
	}, account.SessionListOptions{})
}

var languages = []account.Language{
	{ID: "English", Name: "English", Flag: flag("llcccrrcccll cllccrrccllc ccllcrrcllcc rrrrrrrrrrrr rrrrrrrrrrrr ccllcrrcllcc cllccrrccllc llcccrrcccll")},
	{ID: "中文", Name: "中文", Flag: flag("rryrrrrrrrrr ryyyrrrrrrrr rryrryrrrrrr rrrrrrrrrrrr rrryrrrrrrrr rrrrrrrrrrrr rrrrrrrrrrrr rrrrrrrrrrrr")},
	{ID: "日本語", Name: "日本語", Flag: flag("llllllllllll llllllllllll lllllrrlllll llllrrrrllll llllrrrrllll lllllrrlllll llllllllllll llllllllllll")},
	{ID: "Français", Name: "Français", Flag: flag("ccccllllrrrr ccccllllrrrr ccccllllrrrr ccccllllrrrr ccccllllrrrr ccccllllrrrr ccccllllrrrr ccccllllrrrr")},
	{ID: "Deutsch", Name: "Deutsch", Flag: flag("kkkkkkkkkkkk kkkkkkkkkkkk kkkkkkkkkkkk rrrrrrrrrrrr rrrrrrrrrrrr rrrrrrrrrrrr yyyyyyyyyyyy yyyyyyyyyyyy")},
	{ID: "Español", Name: "Español", Flag: flag("rrrrrrrrrrrr rrrrrrrrrrrr yyyyyyyyyyyy yyyyyyyyyyyy yyyyyyyyyyyy yyyyyyyyyyyy rrrrrrrrrrrr rrrrrrrrrrrr")},
}

// flag is string art given as rows split by spaces.
func flag(rows string) *pixel.Sprite {
	return pixel.MustSprite(strings.ReplaceAll(rows, " ", "\n"))
}

func demoLanguagePicker(log func(string)) {
	lang := ui.NewSignal("English")
	account.LanguagePicker("Language", languages, lang, account.LanguagePickerOptions{Height: 100}).OnChange(func() { log("language " + lang.Peek()) })
}
