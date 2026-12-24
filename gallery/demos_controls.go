package gallery

import (
	"fmt"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var controlEntries = []Entry{
	{86, "Select", "下拉选择", "input", "The choice and ▼; the list opens in a window with a hand pointing. Arrows and Enter pick.", demoSelect},
	{87, "MultiSelect", "多选", "input", "A popup of checkboxes; what you pick rides in the trigger as tags.", demoMultiSelect},
	{88, "Combobox", "组合框", "input", "Type to narrow the list below; Enter or a click takes one.", demoCombobox},
	{89, "Autocomplete", "自动补全", "input", "The rest of the word waits in grey. Tab or Enter takes it.", demoAutocomplete},
	{90, "TokenField", "标记输入", "input", "Tags before the caret. Enter or a comma adds; Backspace on empty takes the last back.", demoTokenField},
	{91, "Segmented", "分段控件", "input", "Joined segments, one lit. Arrows move the light.", demoSegmented},
	{92, "Rating", "评分", "input", "Stars or hearts. Click or arrows to rate; click the same mark to clear.", demoRating},
	{93, "Knob", "转钮", "input", "A rotary knob that clicks through 16 angles. Drag up or down, or use the arrows.", demoKnob},
	{94, "PinInput", "验证码", "input", "One box per digit: typing moves on, Backspace steps back, paste fills them all.", demoPinInput},
	{95, "NameEntry", "姓名登记", "input", "HIGH SCORE! Three initials from the letter grid, then END.", demoNameEntry},
	{96, "VirtualKeyboard", "屏幕键盘", "input", "A keyboard on screen, for pads and touch: letters, digits, space, erase, enter.", demoVirtualKeyboard},
	{97, "DPad", "方向键", "input", "A cross pad. Press an arm or use the arrow keys.", demoDPad},
	{98, "HoldButton", "长按按钮", "input", "Hold it down while the bar fills in eight steps. Let go and it starts over.", demoHoldButton},
	{99, "EditableText", "可编辑文本", "input", "Double click or press Enter to rename. Enter keeps it; Escape takes it back.", demoEditableText},
	{100, "Field", "表单项", "input", "A label above, a hint below, and a red ! when something is wrong.", demoField},
	{101, "Fieldset", "字段组", "input", "A framed group of fields under a legend.", demoFieldset},
	{102, "ColorSlot", "色槽选择", "input", "Pick one of the sixteen palette slots. It follows the palette.", demoColorSlot},
	{103, "Joystick", "操作杆", "input", "Drag the stick inside its ring; it springs home. Arrows nudge it.", demoJoystick},
	{104, "CheatCode", "秘籍", "input", "Focus it and enter ↑↑↓↓←→←→BA. You know the one.", demoCheatCode},
	{105, "SlotPicker", "转轮选择", "input", "Reels that spin by drag, wheel or arrows. Line up three for the jackpot.", demoSlotPicker},
}

// options pairs each ID with its label.
func options(pairs ...string) []input.Option {
	out := make([]input.Option, len(pairs)/2)
	for i := range out {
		out[i] = input.Option{ID: pairs[2*i], Label: pairs[2*i+1]}
	}
	return out
}

// labelOf is the label of the option with id.
func labelOf(opts []input.Option, id string) string {
	return opts[slices.IndexFunc(opts, func(o input.Option) bool { return o.ID == id })].Label
}

// labelsOf are the labels of ids, in their order.
func labelsOf(opts []input.Option, ids []string) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = labelOf(opts, id)
	}
	return out
}

// listSignal holds a slice of comparable items.
func listSignal[T comparable](v ...T) *ui.Signal[[]T] {
	return ui.NewSignalFunc(v, slices.Equal[[]T])
}

func demoSelect(log func(string)) {
	class := ui.NewSignal("knight")
	classes := options("knight", "Knight", "mage", "Mage", "thief", "Thief", "bard", "Bard")
	input.Select("Class", class, classes, input.SelectOptions{}).OnChange(func() {
		log("class " + labelOf(classes, class.Peek()))
	})
}

func demoMultiSelect(log func(string)) {
	party := listSignal[string]()
	jobs := options("warrior", "Warrior", "healer", "Healer", "rogue", "Rogue", "wizard", "Wizard")
	input.MultiSelect("Party", party, jobs, input.MultiSelectOptions{}).OnChange(func() {
		log(fmt.Sprintf("party %v", labelsOf(jobs, party.Peek())))
	})
}

func demoCombobox(log func(string)) {
	item := ui.NewSignal("")
	items := []string{"Potion", "Hi-Potion", "Ether", "Elixir", "Antidote", "Phoenix Down"}
	input.Combobox("Item", item, items, input.ComboboxOptions{Placeholder: "Use an item…", Width: 140,
		OnChoose: func(v string) { log("used " + v) }}).OnChange(func() { log("item " + item.Peek()) })
}

func demoAutocomplete(log func(string)) {
	spell := ui.NewSignal("")
	spells := []string{"Fire", "Fira", "Firaga", "Blizzard", "Thunder", "Cure", "Curaga"}
	input.Autocomplete("Spell", spell, spells, input.AutocompleteOptions{Placeholder: "Cast…",
		OnAccept: func(v string) { log("cast " + v) },
		OnSubmit: func(v string) { log("fizzle: " + v) }}).OnChange(func() { log("spell " + spell.Peek()) })
}

func demoTokenField(log func(string)) {
	tags := listSignal("retro", "pixel")
	input.TokenField("Tags", tags, input.TokenFieldOptions{Placeholder: "add tag"}).OnChange(func() {
		log(fmt.Sprintf("tags %v", tags.Peek()))
	})
}

func demoSegmented(log func(string)) {
	mode := ui.NewSignal("normal")
	modes := options("easy", "EASY", "normal", "NORMAL", "hard", "HARD")
	input.Segmented("Difficulty", modes, mode).OnChange(func() {
		log("difficulty " + labelOf(modes, mode.Peek()))
	})
}

func demoRating(log func(string)) {
	k := pixel.K()
	stars, lives := ui.NewSignal(4), ui.NewSignal(3)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		input.Rating("Dungeon", stars, input.RatingOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d stars", stars.Peek()))
		})
		input.Rating("Lives", lives, input.RatingOptions{Max: 3, Hearts: true}).OnChange(func() {
			log(fmt.Sprintf("%d lives", lives.Peek()))
		})
	})
}

func demoKnob(log func(string)) {
	k := pixel.K()
	volume, bass := ui.NewSignal(0.7), ui.NewSignal(0.3)
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Center)).Children(func() {
		for _, kn := range []struct {
			name string
			v    *ui.Signal[float64]
		}{{"VOL", volume}, {"BASS", bass}} {
			ui.Column().Style(s.Gap(k.D(2)), s.Align(s.Center)).Children(func() {
				input.Knob(kn.name, kn.v, input.KnobOptions{Step: 0.05}).OnChange(func() {
					log(fmt.Sprintf("%s %.2f", kn.name, kn.v.Peek()))
				})
				pixel.Text(func() string { return fmt.Sprintf("%s %d", kn.name, int(kn.v.Get()*100+0.5)) }, pixel.TextOptions{Slot: pixel.Faint})
			})
		}
	})
}

func demoPinInput(log func(string)) {
	pin := ui.NewSignal("")
	input.PinInput("Vault code", pin, input.PinInputOptions{OnComplete: func(code string) {
		if code == "0451" {
			log("ACCESS GRANTED")
		} else {
			log("WRONG CODE")
		}
	}}).OnChange(func() { log(fmt.Sprintf("%d digits", len(pin.Peek()))) })
}

func demoNameEntry(log func(string)) {
	k := pixel.K()
	initials := ui.NewSignal("")
	ui.Column().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		pixel.Text("NEW HIGH SCORE  99999", pixel.TextOptions{Slot: pixel.Accent})
		input.NameEntry("Initials", initials, input.NameEntryOptions{OnConfirm: func(name string) {
			log("1ST " + name + " 99999")
		}}).OnChange(func() { log("initials " + initials.Peek()) })
	})
}

func demoVirtualKeyboard(log func(string)) {
	message := ui.NewSignal("")
	input.VirtualKeyboard("Message", message, input.VirtualKeyboardOptions{OnSubmit: func(text string) {
		log("sent " + text)
		message.Set("")
	}}).OnChange(func() { log("message " + message.Peek()) })
}

func demoDPad(log func(string)) {
	k := pixel.K()
	dir := ui.NewSignal(input.None)
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Center)).Children(func() {
		input.DPad("Pad", func(d input.Direction) {
			dir.Set(d)
			log(d.String())
		})
		pixel.Text(func() string { return "last: " + dir.Get().String() }, pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoHoldButton(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		input.HoldButton("SKIP CUTSCENE", func() { log("cutscene skipped") }, input.HoldButtonOptions{})
		input.HoldButton("DELETE SAVE", func() { log("save deleted (not really)") }, input.HoldButtonOptions{Duration: 2 * time.Second, Danger: true})
	})
}

func demoEditableText(log func(string)) {
	hero := ui.NewSignal("Pixel Knight")
	input.EditableText("Hero name", hero, input.EditableTextOptions{Placeholder: "Nameless"}).OnChange(func() {
		log("renamed to " + hero.Peek())
	})
}

func demoField(log func(string)) {
	call := ui.NewSignal("")
	o := input.FieldOptions{Description: "Shown on the leaderboard.", Error: func() string {
		if call.Get() == "" {
			return "A hero needs a call sign!"
		}
		return ""
	}}
	input.Field("Call sign", o, func() {
		root, _ := input.TextInput("Call sign", call, input.TextInputOptions{MaxLength: 10,
			OnSubmit: func(v string) { log("signed " + v) }})
		root.OnChange(func() { log("call sign " + call.Peek()) })
	})
}

func demoFieldset(log func(string)) {
	guild, banner := ui.NewSignal(""), ui.NewSignal("red")
	input.Fieldset("Guild", input.FieldsetOptions{}, func() {
		input.Field("Name", input.FieldOptions{}, func() {
			root, _ := input.TextInput("Guild name", guild, input.TextInputOptions{Placeholder: "The Dot Matrix",
				OnSubmit: func(v string) { log("founded " + v) }})
			root.OnChange(func() { log("guild " + guild.Peek()) })
		})
		banners := options("red", "RED", "blue", "BLUE", "gold", "GOLD")
		input.Segmented("Banner", banners, banner).OnChange(func() {
			log("banner " + labelOf(banners, banner.Peek()))
		})
	})
}

func demoColorSlot(log func(string)) {
	cape := ui.NewSignal(pixel.Accent)
	input.ColorSlot("Cape", cape).OnChange(func() { log("cape " + cape.Peek().String()) })
}

func demoJoystick(log func(string)) {
	k := pixel.K()
	at := ui.NewSignal([2]float64{})
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Center)).Children(func() {
		input.Joystick("Stick", func(x, y float64) {
			at.Set([2]float64{x, y})
			log(fmt.Sprintf("x %+.2f y %+.2f", x, y))
		})
		pixel.Text(func() string { return fmt.Sprintf("X %+.2f  Y %+.2f", at.Get()[0], at.Get()[1]) }, pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoCheatCode(log func(string)) {
	input.CheatCode("Cheat", func() { log("30 LIVES!") }, input.CheatCodeOptions{})
}

func demoSlotPicker(log func(string)) {
	k := pixel.K()
	fruit := options("cherry", "Cherry", "bell", "Bell", "seven", "Seven", "melon", "Melon", "bar", "BAR")
	reels := []*ui.Signal[string]{ui.NewSignal("cherry"), ui.NewSignal("bell"), ui.NewSignal("seven")}
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		for i, v := range reels {
			input.SlotPicker(fmt.Sprintf("Reel %d", i+1), v, fruit).OnChange(func() {
				log(fmt.Sprintf("reel %d %s", i+1, labelOf(fruit, v.Peek())))
				if a := reels[0].Peek(); a == reels[1].Peek() && a == reels[2].Peek() {
					log("JACKPOT! " + labelOf(fruit, a))
				}
			})
		}
	})
}
