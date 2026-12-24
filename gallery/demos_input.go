package gallery

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var inputEntries = []Entry{
	{66, "Button", "按钮", "input", "Primary, normal, ghost and danger in three sizes. Pressing sinks the face a dot; loading spins and waits.", demoButton},
	{67, "IconButton", "图标按钮", "input", "A square button with an icon and a name for screen readers.", demoIconButton},
	{68, "ButtonGroup", "按钮组", "input", "Buttons joined edge to edge: one Tab stop, arrows move between them.", demoButtonGroup},
	{69, "Toggle", "开关按钮", "input", "A button that stays sunken while it is on.", demoToggle},
	{70, "ToggleGroup", "开关组", "input", "Joined toggles, for many choices or just one.", demoToggleGroup},
	{71, "Checkbox", "复选框", "input", "An 8×8 box with a hand-placed check. Space toggles it.", demoCheckbox},
	{72, "CheckboxGroup", "复选组", "input", "A parent box over children: mixed while some are checked, all or none on a click.", demoCheckboxGroup},
	{73, "Radio", "单选", "input", "A pixel radio dot that picks its value.", demoRadio},
	{74, "RadioGroup", "单选组", "input", "Radios as one Tab stop; the arrows choose.", demoRadioGroup},
	{75, "Switch", "拨杆", "input", "A lever on an OFF/ON plate. Space flips it.", demoSwitch},
	{76, "Slider", "滑块", "input", "A Well track, an Accent fill and a beveled knob: drag, arrows, Home, End.", demoSlider},
	{77, "StepSlider", "刻度滑块", "input", "A slider that snaps to steps, with tick dots and its value.", demoStepSlider},
	{78, "RangeSlider", "区间滑块", "input", "Two knobs for low and high that never cross.", demoRangeSlider},
	{79, "Fader", "推子", "input", "A mixing-desk fader with a cap and ticks.", demoFader},
	{80, "Stepper", "步进器", "input", "◀ value ▶ within bounds. Hold an arrow to repeat; keys step it too.", demoStepper},
	{81, "NumberInput", "数字框", "input", "Type a number or step it with ▲▼ and the arrow keys; bad text turns the edge red.", demoNumberInput},
	{82, "TextInput", "文本框", "input", "A one-line pixel field: caret, selection, input methods, clipboard. Enter submits.", demoTextInput},
	{83, "PasswordInput", "密码框", "input", "Masked with ★; the eye shows the text.", demoPasswordInput},
	{84, "TextArea", "多行文本", "input", "Many lines in its own scroll, following the caret, with a character count.", demoTextArea},
	{85, "SearchField", "搜索框", "input", "A field with a magnifier. Escape clears it, Enter searches.", demoSearchField},
}

func demoButton(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			for i, v := range []input.Variant{input.Primary, input.Normal, input.Ghost, input.Danger} {
				name := []string{"PRIMARY", "NORMAL", "GHOST", "DANGER"}[i]
				input.Button(name, func() { log(name) }, input.ButtonOptions{Variant: pixel.Fixed(v)})
			}
		})
		ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
			for _, b := range []struct {
				name string
				o    input.ButtonOptions
			}{{"Small", input.ButtonOptions{Size: input.Small}}, {"Save", input.ButtonOptions{Icon: pixel.Fixed(icon.Save)}}, {"BIG", input.ButtonOptions{Size: input.Large, Variant: pixel.Fixed(input.Primary)}}} {
				input.Button(b.name, func() { log(b.name) }, b.o)
			}
			// These two never act: one is busy, one is off.
			input.Button("Saving", func() {}, input.ButtonOptions{Loading: pixel.Fixed(true)})
			input.Button("Off", func() {}, input.ButtonOptions{}).Disabled(true)
		})
	})
}

func demoIconButton(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		for _, n := range []icon.Named{{Name: "Play", Sprite: icon.Play}, {Name: "Pause", Sprite: icon.Pause}, {Name: "Stop", Sprite: icon.Stop}} {
			input.IconButton(pixel.Fixed(n.Sprite), n.Name, func() { log(n.Name) }, input.IconButtonOptions{})
		}
		input.IconButton(pixel.Fixed(icon.Trash), "Delete", func() { log("Delete") }, input.IconButtonOptions{Variant: pixel.Fixed(input.Danger)})
	})
}

func demoButtonGroup(log func(string)) {
	commands := options("fight", "FIGHT", "magic", "MAGIC", "item", "ITEM", "run", "RUN")
	input.ButtonGroup(commands, func(id string) { log(labelOf(commands, id)) }, input.ButtonGroupOptions{Label: "Command"})
}

func demoToggle(log func(string)) {
	k := pixel.K()
	music, sound := ui.NewSignal(true), ui.NewSignal(false)
	ui.Row().Style(s.Gap(k.D(4))).Children(func() {
		input.Toggle("MUSIC", music, input.ToggleOptions{Icon: pixel.Fixed(icon.Music)}).OnChange(func() {
			log(fmt.Sprintf("music %v", music.Peek()))
		})
		input.Toggle("SOUND", sound, input.ToggleOptions{Icon: pixel.Fixed(icon.Volume)}).OnChange(func() {
			log(fmt.Sprintf("sound %v", sound.Peek()))
		})
	})
}

// flags tells which of opts are among on.
func flags(opts []input.Option, on []string) []bool {
	out := make([]bool, len(opts))
	for i, o := range opts {
		out[i] = slices.Contains(on, o.ID)
	}
	return out
}

func demoToggleGroup(log func(string)) {
	k := pixel.K()
	style, mode := listSignal("b"), listSignal("normal")
	styles := options("b", "B", "i", "I", "u", "U")
	modes := options("easy", "EASY", "normal", "NORMAL", "hard", "HARD")
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		input.ToggleGroup(styles, style, input.ToggleGroupOptions{Label: "Style"}).OnChange(func() {
			log(fmt.Sprintf("style %v", flags(styles, style.Peek())))
		})
		input.ToggleGroup(modes, mode, input.ToggleGroupOptions{Single: true, Label: "Mode"}).OnChange(func() {
			log(fmt.Sprintf("mode %v", flags(modes, mode.Peek())))
		})
	})
}

func demoCheckbox(log func(string)) {
	k := pixel.K()
	check, locked := ui.NewSignal(false), ui.NewSignal(true)
	ui.Column().Style(s.Gap(k.D(2))).Children(func() {
		input.Checkbox("Remember me", check).OnChange(func() {
			log(fmt.Sprintf("remember %v", check.Peek()))
		})
		input.Checkbox("Hard mode (locked)", locked).Disabled(true)
	})
}

func demoCheckboxGroup(log func(string)) {
	party := listSignal("knight", "thief")
	jobs := options("knight", "Knight", "mage", "Mage", "thief", "Thief")
	input.CheckboxGroup("Party", jobs, party).OnChange(func() {
		log(fmt.Sprintf("party %v", flags(jobs, party.Peek())))
	})
}

func demoRadio(log func(string)) {
	k := pixel.K()
	radio := ui.NewSignal("knight")
	ui.Column().Style(s.Gap(k.D(2))).Children(func() {
		for _, class := range []string{"knight", "mage", "thief"} {
			input.Radio(class, class, radio).OnChange(func() { log("class " + class) })
		}
	})
}

func demoRadioGroup(log func(string)) {
	seasons := options("spring", "Spring", "summer", "Summer", "autumn", "Autumn", "winter", "Winter")
	choice := ui.NewSignal("summer")
	input.RadioGroup(seasons, choice, input.RadioGroupOptions{Row: true, Label: "Season"}).OnChange(func() {
		log("season " + labelOf(seasons, choice.Peek()))
	})
}

func demoSwitch(log func(string)) {
	lever := ui.NewSignal(false)
	input.Switch("Power", lever, input.SwitchOptions{}).OnChange(func() {
		log(fmt.Sprintf("power %v", lever.Peek()))
	})
}

func demoSlider(log func(string)) {
	k := pixel.K()
	volume := ui.NewSignal(0.6)
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		input.Slider("Volume", volume, input.SliderOptions{Width: 120}).OnChange(func() {
			log(fmt.Sprintf("volume %.2f", volume.Peek()))
		})
		pixel.Text(func() string { return fmt.Sprintf("%3.0f%%", volume.Get()*100) }, pixel.TextOptions{})
	})
}

func demoStepSlider(log func(string)) {
	steps := ui.NewSignal(40.0)
	input.StepSlider("Speed", steps, input.StepSliderOptions{Min: 0, Max: 100, Step: 20, Width: 120}).OnChange(func() {
		log(fmt.Sprintf("speed %g", steps.Peek()))
	})
}

func demoRangeSlider(log func(string)) {
	k := pixel.K()
	low, high := ui.NewSignal(20.0), ui.NewSignal(70.0)
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		input.RangeSlider("Level range", low, high, input.RangeSliderOptions{Min: 1, Max: 99, Width: 140}).OnChange(func() {
			log(fmt.Sprintf("levels %.0f–%.0f", low.Peek(), high.Peek()))
		})
		pixel.Text(func() string { return fmt.Sprintf("LV %.0f–%.0f", low.Get(), high.Get()) }, pixel.TextOptions{})
	})
}

func demoFader(log func(string)) {
	fader := ui.NewSignal(0.3)
	input.Fader("Master", fader, input.FaderOptions{}).OnChange(func() {
		log(fmt.Sprintf("master %.2f", fader.Peek()))
	})
}

func demoStepper(log func(string)) {
	count := ui.NewSignal(5)
	input.Stepper("Lives", count, input.StepperOptions{Min: 1, Max: 9}).OnChange(func() {
		log(fmt.Sprintf("lives %d", count.Peek()))
	})
}

func demoNumberInput(log func(string)) {
	price := ui.NewSignal(9.5)
	root, _ := input.NumberInput("Price", price, input.NumberInputOptions{Min: 0, Max: 999, Step: 0.5, Width: 80})
	root.OnChange(func() { log(fmt.Sprintf("price %g", price.Peek())) })
}

func demoTextInput(log func(string)) {
	name := ui.NewSignal("")
	root, _ := input.TextInput("Hero name", name, input.TextInputOptions{Placeholder: "Your name 你的名字", MaxLength: 12,
		OnSubmit: func(v string) { log("submitted " + v) }})
	root.OnChange(func() { log("name " + name.Peek()) })
}

func demoPasswordInput(log func(string)) {
	secret := ui.NewSignal("")
	root, _ := input.PasswordInput("Password", secret, input.PasswordInputOptions{Placeholder: "Password",
		OnSubmit: func(string) { log("signed in") }})
	root.OnChange(func() { log(fmt.Sprintf("%d characters", len([]rune(secret.Peek())))) })
}

func demoTextArea(log func(string)) {
	notes := ui.NewSignal("")
	root, _ := input.TextArea("Notes", notes, input.TextAreaOptions{Placeholder: "Dear diary...", MaxLength: 140, Width: 200, Lines: 4})
	root.OnChange(func() { log(fmt.Sprintf("%d characters", len([]rune(notes.Peek())))) })
}

func demoSearchField(log func(string)) {
	query := ui.NewSignal("")
	root, _ := input.SearchField("Find items", query, input.SearchFieldOptions{Placeholder: "Potion, sword...", Width: 160,
		OnSubmit: func(v string) { log("search " + v) }})
	root.OnChange(func() { log("query " + query.Peek()) })
}
