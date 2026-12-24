package gallery

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var debugEntries = []Entry{
	{376, "Breakpoints", "断点", "code", "Click a line, or press Enter on it, to stop there next time.", demoBreakpoints},
	{377, "Variables", "变量", "code", "Names, types and values; open a struct to see inside.", demoVariables},
	{378, "CommandHistory", "命令历史", "code", "Everything you typed, numbered. Enter runs it again.", demoCommandHistory},
	{379, "ShortcutList", "快捷键表", "code", "Actions beside their keycaps. Do not trust the last one.", demoShortcutList},
	{380, "DebugGrid", "调试网格", "code", "The dot grid laid over anything, with rulers in dots.", demoDebugGrid},
	{381, "PixelEditor", "像素编辑器", "code", "Pen, fill, eraser, picker. Arrows and Enter paint too. The art below is live.", demoPixelEditor},
	{382, "PaletteEditor", "调色板编辑", "code", "Sixteen colors, sixteen levels a channel, like the old chips. The preview keeps up.", demoPaletteEditor},
	{383, "SpriteSheet", "精灵表", "code", "Every frame in a grid; PLAY spins the coin.", demoSpriteSheet},
	{384, "GlyphMap", "字形表", "code", "128 code points a page; PageUp and PageDown turn it. Dots mark what the font lacks.", demoGlyphMap},
	{385, "RegisterView", "寄存器", "code", "A 6502's registers and flags. STEP runs a line; what it changed lights up.", demoRegisterView},
}

const routine = `func jump(h *Hero) {
	if h.OnGround {
		h.VY = -4
	}
	h.Y += h.VY
}`

func demoBreakpoints(log func(string)) {
	marks := ui.NewSignalFunc(map[int]bool{4: true}, nil)
	code.Breakpoints("jump.go", routine, marks).OnChange(func() { log(fmt.Sprintf("breakpoints on %d lines", len(marks.Peek()))) })
}

func demoVariables(log func(string)) {
	vars := []code.Var{
		{ID: "0", Name: "hero", Type: "Hero", Value: "{…}", Fields: []code.Var{
			{ID: "0/0", Name: "Name", Type: "string", Value: `"Aria"`}, {ID: "0/1", Name: "HP", Type: "int", Value: "42"},
			{ID: "0/2", Name: "Pos", Type: "Vec", Value: "{…}", Fields: []code.Var{{ID: "0/2/0", Name: "X", Type: "float64", Value: "12.5"}, {ID: "0/2/1", Name: "Y", Type: "float64", Value: "-3"}}},
			{ID: "0/3", Name: "Flying", Type: "bool", Value: "false"},
		}},
		{ID: "1", Name: "target", Type: "*Enemy", Value: "nil"},
		{ID: "2", Name: "lives", Type: "uint8", Value: "3"},
	}
	chosen := ui.NewSignal("")
	at := func() { log("at " + chosen.Peek()) }
	o := code.VariablesOptions{Width: 220, OnToggle: func(string, bool) { at() }}
	code.Variables("Locals", vars, chosen, o).OnChange(at)
}

func demoCommandHistory(log func(string)) {
	history := []code.Command{{ID: "load", Text: "load \"*\",8,1"}, {ID: "run", Text: "run"}, {ID: "help", Text: "help"}, {ID: "xyzzy", Text: "xyzzy"}}
	pick := ui.NewSignal(history[0].ID)
	o := code.CommandHistoryOptions{Height: 70, OnRerun: func(cmd code.Command) { log("rerun " + cmd.Text) }}
	code.CommandHistory("History", history, pick, o).OnChange(func() {
		i := slices.IndexFunc(history, func(c code.Command) bool { return c.ID == pick.Peek() })
		log("picked " + history[i].Text)
	})
}

func demoShortcutList(log func(string)) {
	code.ShortcutList("Controls", []code.Shortcut{
		{ID: "save", Action: "Save", Keys: []string{"Ctrl", "S"}}, {ID: "jump", Action: "Jump", Keys: []string{"Space"}},
		{ID: "pause", Action: "Pause", Keys: []string{"Esc"}},
		{ID: "gold", Action: "Free gold", Keys: []string{"Alt", "F4"}},
	}, code.ShortcutListOptions{Width: 300})
}

func demoDebugGrid(log func(string)) {
	k := pixel.K()
	code.DebugGrid(code.DebugGridOptions{}, func() {
		ui.Column().Style(s.Padding(k.D(8)), s.Gap(k.D(6))).Children(func() {
			input.Button("ALIGNED?", func() { log("pressed on the grid") }, input.ButtonOptions{})
			pixel.Text("Every edge on a dot.", pixel.TextOptions{})
		})
	})
}

const heartArt = `..rr..rr..
.rrrrrrrr.
rrlrrrrrrr
rrrrrrrrrr
.rrrrrrrr.
..rrrrrr..
...rrrr...
....rr....
`

func demoPixelEditor(log func(string)) {
	k := pixel.K()
	art := ui.NewSignal(heartArt)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		o := code.PixelEditorOptions{OnCopy: func() { log("art copied") }}
		code.PixelEditor("Heart", art, o).OnChange(func() { log("painted") })
		pixel.DynamicOn(art.Get, func(a string) {
			for _, l := range strings.Split(strings.TrimSpace(a), "\n") {
				pixel.Text(l, pixel.TextOptions{Slot: pixel.Faint})
			}
		})
	})
}

func demoPaletteEditor(log func(string)) {
	pal := ui.NewSignal(*pixel.K().Palette().Peek())
	code.PaletteEditor("Palette copy", pal).OnChange(func() { log("palette edited") })
}

func demoSpriteSheet(log func(string)) {
	frame, playing := ui.NewSignal(0), ui.NewSignal(false)
	code.SpriteSheet("Coin", coin, frame, playing, code.SpriteSheetOptions{Scale: 3}).OnChange(func() { log(fmt.Sprintf("frame %d, playing %v", frame.Peek()+1, playing.Peek())) })
}

func demoGlyphMap(log func(string)) {
	glyph := ui.NewSignal('A')
	code.GlyphMap("Font", glyph).OnChange(func() { log(fmt.Sprintf("U+%04X", glyph.Peek())) })
}

// program is 6502 lines and the CPU after each.
var program = []struct {
	line string
	cpu  code.CPU
}{
	{"RESET", code.CPU{SP: 0xFD, P: 0x24, PC: 0xC000}},
	{"LDA #$3F", code.CPU{A: 0x3F, SP: 0xFD, P: 0x24, PC: 0xC002}},
	{"TAX", code.CPU{A: 0x3F, X: 0x3F, SP: 0xFD, P: 0x24, PC: 0xC003}},
	{"INX", code.CPU{A: 0x3F, X: 0x40, SP: 0xFD, P: 0x24, PC: 0xC004}},
	{"ADC #$C1", code.CPU{A: 0x00, X: 0x40, SP: 0xFD, P: 0x27, PC: 0xC006}},
	{"PHA", code.CPU{A: 0x00, X: 0x40, SP: 0xFC, P: 0x27, PC: 0xC007}},
	{"DEY", code.CPU{A: 0x00, X: 0x40, Y: 0xFF, SP: 0xFC, P: 0xA5, PC: 0xC008}},
}

func demoRegisterView(log func(string)) {
	k := pixel.K()
	step := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		pixel.Text(func() string {
			p := program[step.Get()]
			return fmt.Sprintf("$%04X  %s", p.cpu.PC, p.line)
		}, pixel.TextOptions{Slot: pixel.Accent})
		code.RegisterView("CPU", func() code.CPU { return program[step.Get()].cpu }, code.RegisterViewOptions{})
		input.Button("STEP", func() {
			step.Set((step.Peek() + 1) % len(program))
			log(program[step.Peek()].line)
		}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
	})
}
