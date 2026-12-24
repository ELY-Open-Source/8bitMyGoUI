package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/code"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var codeEntries = []Entry{
	{366, "Terminal", "终端", "code", "Type HELP. Up and Down bring back what you typed. XYZZY does nothing, as ever.", demoTerminal},
	{367, "CodeBlock", "代码块", "code", "Go, colored by slot: keywords, strings, numbers, builtins. COPY takes it all.", demoCodeBlock},
	{368, "LogViewer", "日志", "code", "Lines colored by level; pick the quietest worth seeing. It follows the newest.", demoLogViewer},
	{369, "HexViewer", "十六进制", "code", "A save file laid bare: offset, hex and ASCII. Arrows walk the bytes.", demoHexViewer},
	{370, "MemoryMap", "内存图", "code", "Each bank a block, filled as it fills. Red means start deleting sprites.", demoMemoryMap},
	{371, "JSONTree", "JSON树", "code", "JSON in its own order, types in their own colors. Right opens, Left closes.", demoJSONTree},
	{372, "DiffView", "差异", "code", "What changed between two versions, minus then plus.", demoDiffView},
	{373, "CrashScreen", "崩溃画面", "code", "GAME OVER in a blinking red frame, as the old guru had. CONTINUE when ready.", demoCrashScreen},
	{374, "FPSMeter", "帧率表", "code", "Frame times scroll by; green is on time, red is a stutter.", demoFPSMeter},
	{375, "ProfilerBars", "性能条", "code", "Where a frame's 16.7 ms went, nested like a family tree.", demoProfilerBars},
}

func demoTerminal(log func(string)) {
	c := ui.Current()
	shell := ui.NewSignalFunc([]string{"8BIT-OS v1.0", "READY. TYPE HELP."}, nil)
	command := ui.NewSignal("")
	run := func(ran string) {
		log("ran " + ran)
		out := append(slices.Clone(shell.Peek()), "$ "+ran)
		switch strings.ToLower(strings.TrimSpace(ran)) {
		case "help":
			out = append(out, "HELP LS CAT DATE CLEAR XYZZY")
		case "ls":
			out = append(out, "save.dat  sprites/  music/  readme")
		case "cat readme":
			out = append(out, "IT'S DANGEROUS TO GO ALONE!")
		case "date":
			out = append(out, c.Now().Format("2006-01-02 15:04"))
		case "clear":
			out = nil
		case "xyzzy":
			out = append(out, "NOTHING HAPPENS.")
		default:
			out = append(out, "SYNTAX ERROR")
		}
		shell.Set(out)
	}
	code.Terminal("8BIT-OS", shell, command, code.TerminalOptions{Width: 260, OnRun: run}).OnChange(func() {
		log(fmt.Sprintf("input %q", command.Peek()))
	})
}

const loop = `func main() {
	// One frame at a time, forever.
	hero := Hero{Name: "Aria", HP: 3}
	for frame := 0; ; frame++ {
		if hero.HP == 0 {
			panic("GAME OVER")
		}
		draw(hero, frame%60, nil, true)
	}
}`

func demoCodeBlock(log func(string)) {
	code.CodeBlock("main.go", loop, code.CodeBlockOptions{OnCopy: func() { log("copied main.go") }})
}

func demoLogViewer(log func(string)) {
	k, c := pixel.K(), ui.Current()
	now := c.Now()
	lines := ui.NewSignalFunc([]code.LogLine{
		{ID: "0", At: now.Add(-9 * time.Second), Level: code.Info, Text: "cartridge inserted"},
		{ID: "1", At: now.Add(-8 * time.Second), Level: code.Debug, Text: "blew on the contacts"},
		{ID: "2", At: now.Add(-6 * time.Second), Level: code.Warn, Text: "save battery low"},
		{ID: "3", At: now.Add(-3 * time.Second), Level: code.Error, Text: "princess in another castle"},
	}, nil)
	least := ui.NewSignal(code.Info)
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		code.LogViewer("Log", lines, least, code.LogViewerOptions{Height: 80}).OnChange(func() {
			log(fmt.Sprintf("showing level %d and up", least.Peek()))
		})
		input.Button("+ LINE", func() {
			n := len(lines.Peek())
			lines.Set(append(slices.Clone(lines.Peek()), code.LogLine{ID: fmt.Sprint(n), At: c.Now(), Level: code.Level(n % 4), Text: fmt.Sprintf("tick %d", n)}))
			log("added a line")
		}, input.ButtonOptions{Size: input.Small})
	})
}

var saveFile = []byte("SAVE\x01\x00\x00\x03ARIA\x00\x00\x00\x00HP\x00\x2aGOLD\x03\xe7\x00\x00\xff\xfe\x00\x10")

func demoHexViewer(log func(string)) {
	at := ui.NewSignal(0)
	code.HexViewer("save.dat", saveFile, at, code.HexViewerOptions{}).OnChange(func() { log(fmt.Sprintf("offset %04X", at.Peek())) })
}

func demoMemoryMap(log func(string)) {
	code.MemoryMap("Cartridge memory", []code.Bank{
		{ID: "rom0", Name: "ROM0", Used: 15 << 10, Size: 16 << 10}, {ID: "rom1", Name: "ROM1", Used: 9 << 10, Size: 16 << 10},
		{ID: "wram", Name: "WRAM", Used: 3 << 10, Size: 8 << 10}, {ID: "vram", Name: "VRAM", Used: 6 << 10, Size: 8 << 10},
	}, code.MemoryMapOptions{})
}

const saveJSON = `{"player": {"name": "Aria", "level": 12, "alive": true,
 "items": ["sword", "potion", "map"], "pet": null}, "checkpoint": 3, "flags": {}}`

func demoJSONTree(log func(string)) {
	node := ui.NewSignal("")
	at := func() { log("at " + node.Peek()) }
	code.JSONTree("save.json", saveJSON, node, code.JSONTreeOptions{OnToggle: func(string, bool) { at() }}).OnChange(at)
}

func demoDiffView(log func(string)) {
	before := "speed = 4\njump = 2\nlives = 3\ncoins = 0"
	after := "speed = 4\njump = 3\nlives = 3\ncoins = 0\nwarp = true"
	code.DiffView("settings.cfg", before, after, code.DiffViewOptions{})
}

func demoCrashScreen(log func(string)) {
	c := ui.Current()
	crashed := ui.NewSignal(false)
	stack := []string{"main.loot(0x3)", "main.openChest(...)", "main.main()"}
	pixel.Show(crashed, func() {
		input.Button("CRASH AGAIN", func() {
			crashed.Set(false)
			log("crashed again")
		}, input.ButtonOptions{})
	}, func() {
		code.CrashScreen("panic: index out of range [3] with length 3", stack, code.CrashScreenOptions{Width: 280, OnContinue: func() {
			crashed.Set(true)
			log("continued at " + c.Now().Format("15:04:05"))
		}})
	})
}

func demoFPSMeter(log func(string)) {
	k := pixel.K()
	// Made-up frames: mostly on time, now and then a hitch.
	add := func(all []time.Duration, i int) []time.Duration {
		ms := 9 + 4*math.Sin(float64(i)/5)
		if i%23 == 7 {
			ms = 38
		}
		return append(all[max(0, len(all)-200):], time.Duration(ms*float64(time.Millisecond)))
	}
	var first []time.Duration
	for i := range 56 {
		first = add(first, i)
	}
	frames := ui.NewSignalFunc(first, nil)
	moving := func() bool { return !k.Reduce().Get() }
	now := pulse(12, moving)
	var last time.Time
	ui.Watch(now.Get, func(t, _ time.Time) {
		// A clock stepping back counts from its new time.
		if t.Before(last) {
			last = t
		}
		if !k.Reduce().Peek() && (last.IsZero() || t.Sub(last) >= time.Second/12) {
			last = t
			frames.Set(add(slices.Clone(frames.Peek()), int(t.UnixNano()/int64(time.Second/12))))
		}
	})
	code.FPSMeter("Frame times", frames, code.FPSMeterOptions{})
}

func demoProfilerBars(log func(string)) {
	ms := func(f float64) time.Duration { return time.Duration(f * float64(time.Millisecond)) }
	code.ProfilerBars("One frame", pixel.Fixed(code.Span{Name: "frame", Length: ms(16.7), Children: []code.Span{
		{Name: "input", Length: ms(1)},
		{Name: "update", Start: ms(1), Length: ms(6), Children: []code.Span{
			{Name: "physics", Start: ms(1), Length: ms(3)}, {Name: "ai", Start: ms(4), Length: ms(2.5)},
		}},
		{Name: "render", Start: ms(7.5), Length: ms(8), Children: []code.Span{
			{Name: "sprites", Start: ms(7.5), Length: ms(5), Children: []code.Span{{Name: "dither", Start: ms(9), Length: ms(2)}}},
			{Name: "text", Start: ms(12.5), Length: ms(2)},
		}},
	}}), code.ProfilerBarsOptions{Width: 260})
}
