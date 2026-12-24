package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/text"
)

var textEntries = []Entry{
	{21, "Heading", "标题", "text", "Titles at ×3, ×2 and ×1, each with a 1-dot shadow.", demoHeading},
	{22, "Paragraph", "段落", "text", "Wrapped text with a line gap, alignment and a line limit that ends in an ellipsis.", demoParagraph},
	{23, "ShadowText", "投影字", "text", "Text with a 1-dot drop shadow in Shade.", demoShadowText},
	{24, "OutlineText", "描边字", "text", "Every glyph dot ringed in Edge, readable on any background.", demoOutlineText},
	{25, "GradientText", "渐变字", "text", "Glyph dots dithered from one slot at the top to another at the bottom.", demoGradientText},
	{26, "WaveText", "波浪字", "text", "Characters bob on a sine wave, stepped at 10 fps.", demoWaveText},
	{27, "RainbowText", "彩虹字", "text", "Each character takes the next slot of a cycling band: palette cycling.", demoRainbowText},
	{28, "Typewriter", "打字机", "text", "Dialogue that types itself out. Click or press Enter to show the rest.", demoTypewriter},
	{29, "Marquee", "跑马灯", "text", "Text that scrolls a dot a step through a window. Point at it to pause.", demoMarquee},
	{30, "BlinkText", "闪烁字", "text", "Text that blinks, and stays put under Reduce Motion.", demoBlinkText},
	{31, "ShakeText", "颤抖字", "text", "Characters jitter a dot in a seeded pattern, for fear and earthquakes.", demoShakeText},
	{32, "Kbd", "键帽", "text", "A keycap with depth; pressed, it sinks.", demoKbd},
	{33, "Code", "行内代码", "text", "An inline code chip on Well with an Edge border.", demoCode},
	{34, "Quote", "引用", "text", "A block quote: an Accent bar, a pixel quote mark, the words and a cite.", demoQuote},
	{35, "Link", "链接", "text", "Underlined text that opens a page on click or Enter.", demoLink},
	{36, "SevenSegment", "七段数码", "text", "Digits in seven segments, the unlit ones left as ghosts.", demoSevenSegment},
	{37, "Odometer", "里程表", "text", "A number whose digit wheels roll to each new value.", demoOdometer},
	{38, "MicroText", "微缩字", "text", "Upper-case text in the 3×5 micro font, for tiny labels.", demoMicroText},
	{39, "Highlight", "高亮", "text", "Matches of a query marked with a dithered highlighter.", demoHighlight},
	{40, "ScrambleText", "解码字", "text", "Text that settles from random glyphs, left to right.", demoScrambleText},
}

func demoHeading(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		text.Heading("LEVEL 1", text.HeadingOptions{Level: 1})
		text.Heading("Level 2", text.HeadingOptions{Level: 2, Slot: pixel.Accent})
		text.Heading("Level 3 第三级", text.HeadingOptions{Level: 3})
	})
}

func demoParagraph(log func(string)) {
	k := pixel.K()
	words := "The cartridge slid into the slot with a click. The screen blinked twice, then the music began, and a small knight stepped out of the castle gate."
	ui.Column().Style(s.Gap(k.D(10)), s.Width(k.D(220))).Children(func() {
		text.Paragraph(words, text.ParagraphOptions{Gap: 2})
		text.Paragraph(words, text.ParagraphOptions{Align: text.Center, MaxLines: 2, Slot: pixel.Faint})
	})
}

func demoShadowText(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		text.ShadowText("SCORE 004200", text.ShadowTextOptions{Slot: pixel.Accent, Scale: 2})
		text.ShadowText("Hi-score 最高分", text.ShadowTextOptions{})
	})
}

func demoOutlineText(log func(string)) {
	k := pixel.K()
	box := ui.Box().Style(s.Padding(k.D(6)))
	pixel.Paint(k, box, func(g pixel.Canvas) {
		g.Dither(0, 0, g.W, g.H, pixel.Info, pixel.Good, 8)
	}, nil)
	box.Children(func() {
		text.OutlineText("STAGE CLEAR", text.OutlineTextOptions{Scale: 2})
	})
}

func demoGradientText(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		text.GradientText("SUNSET", text.GradientTextOptions{Top: pixel.Warn, Bottom: pixel.Bad, Scale: 3})
		text.GradientText("Crystal 水晶", text.GradientTextOptions{Top: pixel.Info, Bottom: pixel.Magic, Scale: 2})
	})
}

func demoWaveText(log func(string)) {
	text.WaveText("~ WELCOME TO THE BEACH ~", text.WaveTextOptions{Slot: pixel.Info, Scale: 2})
}

func demoRainbowText(log func(string)) {
	text.RainbowText("SUPER PIXEL BROS", text.RainbowTextOptions{Scale: 2})
}

func demoTypewriter(log func(string)) {
	k := pixel.K()
	lines := []string{
		"Old man: It's dangerous to go alone. Take this cartridge.",
		"Old man: Blow on it first. Trust me.",
		"Old man: That's all I know. Off you go.",
	}
	at := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6)), s.Width(k.D(240))).Children(func() {
		text.Typewriter(func() string { return lines[at.Get()] }, text.TypewriterOptions{CPS: 24, OnDone: func() {
			log(fmt.Sprintf("line %d done", at.Peek()+1))
		}})
		input.Button("NEXT", func() {
			at.Set((at.Peek() + 1) % len(lines))
			log("next line")
		}, input.ButtonOptions{})
	})
}

func demoMarquee(log func(string)) {
	text.Marquee("NEW HIGH SCORE! ★ INSERT COIN ★ PRESS START ★", text.MarqueeOptions{Width: 160, Slot: pixel.Accent})
}

func demoBlinkText(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12))).Children(func() {
		text.BlinkText("PRESS START", text.BlinkTextOptions{Scale: 2})
		text.BlinkText("LOW HP", text.BlinkTextOptions{Slot: pixel.Bad, FPS: 12})
	})
}

func demoShakeText(log func(string)) {
	text.ShakeText("IT'S RIGHT BEHIND YOU", text.ShakeTextOptions{Slot: pixel.Bad, Scale: 2, Seed: 7})
}

func demoKbd(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(4)), s.Align(s.End)).Children(func() {
		for _, key := range []string{"↑", "↑", "↓", "↓", "←", "→", "←", "→", "B", "A"} {
			text.Kbd(key, text.KbdOptions{})
		}
		text.Kbd("START", text.KbdOptions{Pressed: pixel.Fixed(true)})
	})
}

func demoCode(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		pixel.Text("Call", pixel.TextOptions{})
		text.Code("pixel.Use(c, s)", text.CodeOptions{})
		pixel.Text("once per frame.", pixel.TextOptions{})
	})
}

func demoQuote(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(240))).Children(func() {
		text.Quote("It's dangerous to go alone! Take this.", text.QuoteOptions{Cite: "An old man in a cave"})
	})
}

func demoLink(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12))).Children(func() {
		text.Link("MyGo docs", "https://mygo.egoist.dev/docs/ui", text.LinkOptions{OnClick: func() { log("opened MyGo docs") }})
		text.Link("Lost link", "https://example.com", text.LinkOptions{}).Disabled(true)
	})
}

func demoSevenSegment(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		text.SevenSegment("12:59", text.SevenSegmentOptions{Scale: 2})
		text.SevenSegment("-0042", text.SevenSegmentOptions{Slot: pixel.Good})
	})
}

func demoOdometer(log func(string)) {
	k := pixel.K()
	score := ui.NewSignal(1990)
	add := func(n int) func() {
		return func() {
			score.Set(score.Peek() + n)
			log(fmt.Sprintf("score %d", score.Peek()))
		}
	}
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		text.Odometer(score.Get, text.OdometerOptions{Digits: 6})
		input.Button("+15", add(15), input.ButtonOptions{})
		input.Button("+500", add(500), input.ButtonOptions{})
	})
}

func demoMicroText(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		text.MicroText("hp 32/40 mp 12/18", text.MicroTextOptions{})
		text.MicroText("lv 99", text.MicroTextOptions{Slot: pixel.Accent, Scale: 3})
	})
}

func demoHighlight(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		text.Highlight("Slime, King Slime, Metal Slime", "slime", text.HighlightOptions{})
		text.Highlight("Potion, Hi-Potion, Ether", "potion", text.HighlightOptions{Mark: pixel.Info})
	})
}

func demoScrambleText(log func(string)) {
	k := pixel.K()
	words := []string{"ACCESS GRANTED", "DECRYPTING...", "WELCOME, PLAYER 1"}
	at := ui.NewSignal(0)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		text.ScrambleText(func() string { return words[at.Get()] }, text.ScrambleTextOptions{Slot: pixel.Good, Scale: 2})
		input.Button("AGAIN", func() {
			at.Set((at.Peek() + 1) % len(words))
			log("scramble " + words[at.Peek()])
		}, input.ButtonOptions{})
	})
}
