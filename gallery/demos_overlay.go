package gallery

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/overlay"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

var overlayEntries = []Entry{
	{176, "Dialog", "对话框", "overlay", "A titled window over a checkered backdrop. Escape or a click outside closes it.", demoDialog},
	{177, "AlertDialog", "提醒框", "overlay", "Icon, title, message, buttons. Enter presses the highlighted one.", demoAlertDialog},
	{178, "ConfirmDialog", "确认框", "overlay", "ARE YOU SURE? The hand starts on NO, to be safe.", demoConfirmDialog},
	{179, "Popover", "弹出层", "overlay", "A panel under its button, notched toward it. It flips above near the bottom.", demoPopover},
	{180, "Tooltip", "提示气泡", "overlay", "Rest the pointer half a second, or Tab in, and a bubble says what it does.", demoTooltip},
	{181, "Drawer", "抽屉", "overlay", "A panel that slides in from an edge, four steps at a time.", demoDrawer},
	{182, "Sheet", "底部面板", "overlay", "Rises from the bottom. Drag its bar down to put it away.", demoSheet},
	{183, "HoverCard", "悬停卡片", "overlay", "Point at a name to see the card; the card stays while you read it.", demoHoverCard},
	{184, "Lightbox", "灯箱", "overlay", "Pictures over a dark veil. ◀ ▶ or the arrows turn them.", demoLightbox},
	{185, "DialogueBox", "剧情对话", "overlay", "An RPG text box. A press shows the line, the next turns the page.", demoDialogueBox},
}

// opener is a button that sets open and logs it.
func opener(name string, open *ui.Signal[bool], log func(string), o input.ButtonOptions) ui.Element {
	return input.Button(name, func() {
		open.Set(true)
		log("open")
	}, o)
}

// actionLabel is the label of the action with id.
func actionLabel(actions []overlay.Action, id string) string {
	return actions[slices.IndexFunc(actions, func(a overlay.Action) bool { return a.ID == id })].Label
}

func demoDialog(log func(string)) {
	open := ui.NewSignal(false)
	opener("OPEN QUEST", open, log, input.ButtonOptions{})
	overlay.Dialog("Quest", open, overlay.DialogOptions{
		Actions:  []overlay.Action{{ID: "declined", Label: "DECLINE"}, {ID: "accepted", Label: "ACCEPT"}},
		OnAction: func(id string) { log(id) },
		OnClose:  func() { log("closed") },
	}, func() {
		text.Paragraph("Bring three slime jellies to the baker. Reward: one warm pie.", text.ParagraphOptions{})
	})
}

func demoAlertDialog(log func(string)) {
	open := ui.NewSignal(false)
	opener("FIGHT BOSS", open, log, input.ButtonOptions{Variant: pixel.Fixed(input.Danger)})
	buttons := []overlay.Action{{ID: "no", Label: "NO"}, {ID: "heal", Label: "HEAL"}}
	overlay.AlertDialog("Low HP", "You have 3 HP. Heal before the boss?", open, overlay.AlertDialogOptions{
		Buttons: buttons, Default: 1,
		OnAction: func(id string) { log(actionLabel(buttons, id)) },
		OnClose:  func() { log("closed") },
	})
}

func demoConfirmDialog(log func(string)) {
	open := ui.NewSignal(false)
	opener("DROP SWORD", open, log, input.ButtonOptions{})
	kept := func() { log("kept the sword") }
	overlay.ConfirmDialog("Drop the legendary sword in the lava?", open, overlay.ConfirmDialogOptions{
		OnAction: func(id string) {
			if id == "yes" {
				log("dropped. it is gone.")
			} else {
				kept()
			}
		},
		OnClose: kept,
	})
}

func demoPopover(log func(string)) {
	open := ui.NewSignal(false)
	b := input.Button("MAP", func() {
		open.Set(!open.Peek())
		log(fmt.Sprintf("open %v", open.Peek()))
	}, input.ButtonOptions{Icon: pixel.Fixed(icon.Map)})
	overlay.Popover("Map", b, open, overlay.PopoverOptions{}, func() {
		pixel.Text("You are here: Town.", pixel.TextOptions{})
		pixel.Text("Cave: 2 screens west.", pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoTooltip(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		for _, t := range []struct {
			art  *pixel.Sprite
			name string
			tip  string
		}{{icon.Sword, "Attack", "Swing for 12 damage."}, {icon.Shield, "Defend", "Halve damage this turn."}, {icon.Flame, "Magic", "Costs 4 MP."}} {
			overlay.Tooltip(t.tip, overlay.TooltipOptions{}, func() {
				input.IconButton(pixel.Fixed(t.art), t.name, func() { log(t.name) }, input.IconButtonOptions{})
			})
		}
	})
}

func demoDrawer(log func(string)) {
	k := pixel.K()
	// A drawer's side is fixed: one per side.
	left, right := ui.NewSignal(false), ui.NewSignal(false)
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		input.Button("◀ LEFT", func() {
			left.Set(true)
			log("open left")
		}, input.ButtonOptions{})
		input.Button("RIGHT ▶", func() {
			right.Set(true)
			log("open right")
		}, input.ButtonOptions{})
	})
	for _, d := range []struct {
		side display.Side
		open *ui.Signal[bool]
	}{{display.Left, left}, {display.Right, right}} {
		overlay.Drawer("Party", d.open, overlay.DrawerOptions{Side: d.side, Size: 120, OnClose: func() { log("drawer closed") }}, func() {
			pixel.Text("PARTY", pixel.TextOptions{Slot: pixel.Faint})
			for _, h := range []string{"Aria  LV 7", "Brom  LV 5", "Cyra  LV 9"} {
				pixel.Text(h, pixel.TextOptions{})
			}
		})
	}
}

func demoSheet(log func(string)) {
	k := pixel.K()
	open := ui.NewSignal(false)
	opener("OPTIONS", open, log, input.ButtonOptions{Icon: pixel.Fixed(icon.Settings)})
	overlay.Sheet("Options", open, overlay.SheetOptions{OnClose: func() { log("sheet closed") }}, func() {
		ui.Column().Style(s.Gap(k.D(4))).Children(func() {
			pixel.Text("Music: ON", pixel.TextOptions{})
			pixel.Text("Text speed: FAST", pixel.TextOptions{})
			pixel.Text("Drag the bar down to close.", pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}

func demoHoverCard(log func(string)) {
	k := pixel.K()
	overlay.HoverCard("Aria", overlay.HoverCardOptions{}, func() {
		pixel.Text("@aria", pixel.TextOptions{Slot: pixel.Info})
	}, func() {
		ui.Row().Style(s.Gap(k.D(6))).Children(func() {
			display.Avatar("Aria", display.AvatarOptions{})
			ui.Column().Children(func() {
				pixel.Text("Aria", pixel.TextOptions{})
				pixel.Text("Knight · LV 7", pixel.TextOptions{Slot: pixel.Faint})
			})
		})
	})
}

type postcard struct {
	id   string
	art  *pixel.Sprite
	name string
}

var postcards = []postcard{{"town", icon.Home, "Town"}, {"field", icon.Map, "Field"}, {"cave", icon.Skull, "Cave"}}

func demoLightbox(log func(string)) {
	k := pixel.K()
	picture, open := ui.NewSignal(postcards[0].id), ui.NewSignal(false)
	shown := func() string {
		id := picture.Peek()
		return postcards[slices.IndexFunc(postcards, func(sc postcard) bool { return sc.id == id })].name
	}
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		for _, sc := range postcards {
			input.IconButton(pixel.Fixed(sc.art), sc.name, func() {
				picture.Set(sc.id)
				open.Set(true)
				log("open " + sc.name)
			}, input.IconButtonOptions{Size: input.Large})
		}
	})
	overlay.Lightbox("Postcards", postcards, func(sc postcard) string { return sc.id }, picture, open, overlay.LightboxOptions{
		OnChange: func() { log("showing " + shown()) },
		OnClose:  func() { log("closed") },
	}, func(sc postcard) {
		painted(k, func(g pixel.Canvas) { g.Frame(0, 0, g.W, g.H, pixel.Window, pixel.Well) }).
			Style(s.Direction(s.Vertical), s.Align(s.Center), s.Padding(k.D(8))).Children(func() {
			display.Icon(sc.art, display.IconOptions{Scale: 4, Label: sc.name})
			pixel.Text(sc.name, pixel.TextOptions{})
		})
	})
}

func demoDialogueBox(log func(string)) {
	k := pixel.K()
	page := ui.NewSignal(0)
	pages := []string{"It is dangerous to go alone!", "Take this. It is a stick.", "Mostly harmless. Good luck."}
	root := overlay.DialogueBox(pages, page, overlay.DialogueBoxOptions{Name: "OLD MAN", Portrait: icon.User, OnDone: func() {
		page.Set(0)
		log("the old man starts over")
	}})
	root.Style(s.Width(k.D(280))).OnChange(func() { log(fmt.Sprintf("page %d", page.Peek()+1)) })
}
