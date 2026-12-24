package gallery

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var popupEntries = []Entry{
	{186, "ChoicePrompt", "选项提示", "overlay", "A question and a hand. Arrows and Enter, or press 1–9.", demoChoicePrompt},
	{187, "Coachmark", "新手引导", "overlay", "A guided tour: a bubble points at each button in turn.", demoCoachmark},
	{188, "Spotlight", "探照灯", "overlay", "Everything but one button sinks into dither.", demoSpotlight},
	{189, "Notification", "通知", "overlay", "Cards stack at the top right and leave on their own. × sends one away.", demoNotification},
	{190, "Popconfirm", "气泡确认", "overlay", "A small YES / NO bubble before the button acts.", demoPopconfirm},
	{191, "PauseMenu", "暂停菜单", "overlay", "PAUSED blinks over the game. Escape resumes.", demoPauseMenu},
	{192, "PromptDialog", "输入对话框", "overlay", "ENTER YOUR NAME, eight letters at most.", demoPromptDialog},
	{193, "ProgressDialog", "进度对话框", "overlay", "Saving, with a way out.", demoProgressDialog},
	{194, "KeyHints", "按键提示", "overlay", "Pad buttons and keycaps beside what they do.", demoKeyHints},
	{195, "TitleCard", "关卡标题", "overlay", "WORLD 1-1 dithers in, waits, and dithers out.", demoTitleCard},
}

func demoChoicePrompt(log func(string)) {
	open := ui.NewSignal(false)
	choices := []overlay.Action{{ID: "fight", Label: "Fight"}, {ID: "talk", Label: "Talk"}, {ID: "flee", Label: "Flee"}}
	opener("A SLIME APPEARS", open, log, input.ButtonOptions{})
	overlay.ChoicePrompt("A wild slime blocks the road. It wobbles.", choices, open, overlay.ChoicePromptOptions{
		OnAction: func(id string) { log(actionLabel(choices, id)) },
		OnClose:  func() { log("stared at the slime") },
	})
}

func demoCoachmark(log func(string)) {
	k := pixel.K()
	step := ui.NewSignal(1)
	tips := []string{"Your bag. Potions live here.", "The map. You are the red dot.", "Save often. Slimes are tricky."}
	var targets [3]ui.Element
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		for i, b := range []struct {
			art  *pixel.Sprite
			name string
		}{{icon.Chest, "Bag"}, {icon.Map, "Map"}, {icon.Save, "Save"}} {
			targets[i] = input.Button(b.name, func() {}, input.ButtonOptions{Icon: pixel.Fixed(b.art)})
		}
	})
	pixel.DynamicOn(step.Get, func(at int) {
		if at > len(tips) {
			input.Button("TOUR AGAIN", func() {
				step.Set(1)
				log("tour again")
			}, input.ButtonOptions{Size: input.Small})
			return
		}
		overlay.Coachmark(targets[at-1], tips[at-1], pixel.Fixed(at), pixel.Fixed(len(tips)), func() {
			step.Set(at + 1)
			log(fmt.Sprintf("step %d", at+1))
		})
	})
}

func demoSpotlight(log func(string)) {
	k := pixel.K()
	spot := ui.NewSignal(false)
	var shop ui.Element
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		input.Button("INN", func() {}, input.ButtonOptions{})
		shop = input.Button("SHOP", func() {}, input.ButtonOptions{Icon: pixel.Fixed(icon.Cart)})
		input.Button("GUILD", func() {}, input.ButtonOptions{})
	})
	input.Toggle("SPOTLIGHT", spot, input.ToggleOptions{Size: input.Small}).OnChange(func() {
		log(fmt.Sprintf("spotlight %v", spot.Peek()))
	})
	pixel.Show(spot, func() {
		overlay.Spotlight(shop, "Potions are on sale!", overlay.SpotlightOptions{})
	})
}

func demoNotification(log func(string)) {
	k := pixel.K()
	notes, sent := listSignal[overlay.Notification](), 0
	add := func(n overlay.Notification) {
		sent++
		n.ID = fmt.Sprint(sent)
		notes.Set(append(slices.Clip(notes.Peek()), n))
	}
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		input.Button("NEW MAIL", func() {
			add(overlay.Notification{Icon: icon.Mail, Title: "Letter from Mom", Text: "Eat your vegetables."})
			log("mail")
		}, input.ButtonOptions{Size: input.Small})
		input.Button("LEVEL UP", func() {
			add(overlay.Notification{Icon: icon.Star, Title: "Level 8!", Text: "STR +2, LUCK +1.", For: 8 * time.Second})
			log("level up")
		}, input.ButtonOptions{Size: input.Small})
	})
	overlay.Notifications(notes, overlay.NotificationsOptions{OnDismiss: func(n overlay.Notification) { log("dismissed " + n.Title) }})
}

func demoPopconfirm(log func(string)) {
	overlay.Popconfirm("SELL CROWN", "Sell it for 5 gold?", func() { log("sold. what a deal.") },
		overlay.PopconfirmOptions{OnCancel: func() { log("kept the crown") }})
}

func demoPauseMenu(log func(string)) {
	paused := ui.NewSignal(false)
	opener("PAUSE", paused, log, input.ButtonOptions{Icon: pixel.Fixed(icon.Pause)})
	overlay.PauseMenu(paused, overlay.PauseMenuOptions{OnAction: func(id string) { log(id) }})
}

func demoPromptDialog(log func(string)) {
	k := pixel.K()
	name, open := ui.NewSignal(""), ui.NewSignal(false)
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		opener("NEW GAME", open, log, input.ButtonOptions{})
		pixel.Show(func() bool { return name.Get() != "" }, func() {
			pixel.Text(func() string { return "Hero: " + name.Get() }, pixel.TextOptions{})
		})
	})
	canceled := func() { log("canceled") }
	overlay.PromptDialog("ENTER YOUR NAME", name, open, overlay.PromptDialogOptions{Placeholder: "LINK", MaxLength: 8,
		OnAction: func(id string) {
			if id == "ok" {
				log("named " + name.Peek())
			} else {
				canceled()
			}
		},
		OnClose: canceled,
	})
}

func demoProgressDialog(log func(string)) {
	saving, since := ui.NewSignal(false), ui.NewSignal(time.Time{})
	c := ui.Current()
	// The pretend save takes three seconds, ten frames each.
	const frame = time.Second / 10
	frames := func(now time.Time) int { return int(max(0, min(now.Sub(since.Peek())/frame, 30))) }
	now := pixel.At(func(now time.Time) time.Time {
		if !saving.Get() {
			return time.Time{}
		}
		return since.Get().Add(time.Duration(frames(now)+1) * frame)
	})
	done := ui.NewMemo(func() int {
		t := now.Get()
		since.Get()
		if !saving.Get() {
			return 0
		}
		return frames(t)
	})
	ui.Watch(done.Get, func(v, _ int) {
		if v == 30 {
			saving.Set(false)
			log("saved")
		}
	})
	input.Button("SAVE", func() {
		since.Set(c.Now())
		saving.Set(true)
		log("saving")
	}, input.ButtonOptions{Icon: pixel.Fixed(icon.Save)})
	canceled := func() { log(fmt.Sprintf("canceled at %d%%", frames(c.Now())*100/30)) }
	overlay.ProgressDialog("Saving", func() float64 { return float64(done.Get()) / 30 }, saving, overlay.ProgressDialogOptions{
		OnAction: func(string) { canceled() },
		OnClose:  canceled,
	})
}

func demoKeyHints(log func(string)) {
	overlay.KeyHints([]overlay.KeyHint{{ID: "a", Key: "A", Action: "CONFIRM"}, {ID: "b", Key: "B", Action: "BACK"}, {ID: "start", Key: "START", Action: "MENU"}}, overlay.KeyHintsOptions{})
}

func demoTitleCard(log func(string)) {
	k := pixel.K()
	cue := ui.NewSignal(0)
	layout.Layers(layout.LayersOptions{}, func() {
		painted(k, func(g pixel.Canvas) {
			g.Dither(0, 0, g.W, g.H, pixel.Well, pixel.Info, 4)
			g.Rect(0, g.H-12, g.W, 12, pixel.Good)
		}).Style(fill)
	}, func() {
		overlay.TitleCard("WORLD 1-1", overlay.TitleCardOptions{Cue: cue.Get})
	}).Style(s.Width(k.D(200)), s.Height(k.D(90)))
	input.Button("ENTER WORLD", func() {
		cue.Set(cue.Peek() + 1)
		log("world 1-1")
	}, input.ButtonOptions{Size: input.Small})
}
