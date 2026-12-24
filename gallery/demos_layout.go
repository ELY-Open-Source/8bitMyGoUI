package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var layoutEntries = []Entry{
	{1, "Screen", "屏幕", "layout", "The root of a screen: Back fills the window, with an optional dithered vignette.", demoScreen},
	{2, "Window", "框体", "layout", "A beveled window with a title tab, the shape of every RPG menu.", demoWindow},
	{3, "Panel", "面板", "layout", "A box framed raised, sunken, flat, double, window or notched.", demoPanel},
	{4, "Card", "卡片", "layout", "A raised panel with a header strip, a body and a footer.", demoCard},
	{5, "Section", "分节", "layout", "A titled group inside a dotted rule.", demoSection},
	{6, "Divider", "分隔线", "layout", "Rules across or down: solid, dotted, dashed, double, ornament.", demoDivider},
	{7, "ScrollArea", "卷动区", "layout", "A scroll view with a pixel scrollbar: arrows step, the track pages, the thumb drags.", demoScrollArea},
	{8, "Split", "分栏", "layout", "Two panes and a grip. Drag it, or focus it and use the arrow keys.", demoSplit},
	{9, "Grid", "网格", "layout", "Equal columns with solid or dotted lines between the cells.", demoGrid},
	{10, "Tiles", "平铺", "layout", "Equal tiles that wrap into rows as the width allows.", demoTiles},
	{11, "Masonry", "瀑布流", "layout", "Each item drops into the shortest column.", demoMasonry},
	{12, "AspectBox", "比例框", "layout", "Keeps a ratio in whole dots at whatever width it gets.", demoAspectBox},
	{13, "Layers", "图层", "layout", "Layers stacked in one box, each over the one before.", demoLayers},
	{14, "Viewport", "视口", "layout", "A fixed virtual resolution, drawn at the largest Dot that fits and letterboxed.", demoViewport},
	{15, "TitleBar", "标题栏", "layout", "Stripes, a title, a close box and a minimize box.", demoTitleBar},
	{16, "StatusBar", "状态栏", "layout", "Segments split by sunken dividers; the first one grows.", demoStatusBar},
	{17, "Resizable", "可调尺寸", "layout", "A box with a corner grip. Drag it, or focus it and use the arrow keys.", demoResizable},
	{18, "Handheld", "掌机", "layout", "A pocket console: a screen, a power LED, a D-pad, A and B.", demoHandheld},
	{19, "CRTFrame", "显像管", "layout", "A monitor bezel with scanlines over the picture.", demoCRTFrame},
	{20, "AppFrame", "应用框架", "layout", "Header, sidebar, main and footer; on a narrow screen the sidebar folds above.", demoAppFrame},
}

var monsters = []string{"Slime", "Bat", "Goblin", "Mimic", "Ghost", "Golem", "Drake", "Imp"}

// fill takes the whole of its parent.
var fill = s.Size(s.Fill, s.Fill)

// painted is a box drawn on the dot grid.
func painted(k pixel.Kit, draw func(g pixel.Canvas)) ui.Element {
	el := ui.Box()
	pixel.Paint(k, el, draw, nil)
	return el
}

func demoScreen(log func(string)) {
	k := pixel.K()
	on := ui.NewSignal(true)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(k.D(96))).Children(func() {
			layout.Screen(layout.ScreenOptions{Vignette: on.Get, Padding: 12}, func() {
				pixel.Text("A NEW SAVE FILE", pixel.TextOptions{})
				pixel.Text("Day 1. The cartridge starts.", pixel.TextOptions{Slot: pixel.Faint})
			})
		})
		input.Button("VIGNETTE", func() {
			on.Set(!on.Peek())
			log(fmt.Sprintf("vignette %v", on.Peek()))
		}, input.ButtonOptions{})
	})
}

func demoWindow(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Start)).Children(func() {
		layout.Window(layout.WindowOptions{Title: pixel.Fixed("ITEMS")}, func() {
			for _, line := range []string{"Potion x3", "Ether  x1", "Key    x2"} {
				pixel.Text(line, pixel.TextOptions{})
			}
		})
		layout.Window(layout.WindowOptions{}, func() {
			pixel.Text("HP 32/40", pixel.TextOptions{})
			pixel.Text("MP 12/18", pixel.TextOptions{})
		})
	})
}

func demoPanel(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Wrap(true), s.Gap(k.D(6))).Children(func() {
		for i, name := range []string{"RAISED", "SUNKEN", "FLAT", "DOUBLE", "WINDOW", "NOTCHED"} {
			layout.Panel(layout.PanelOptions{Style: pixel.FrameStyle(i)}, func() { pixel.Text(name, pixel.TextOptions{}) })
		}
	})
}

func demoCard(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(200))).Children(func() {
		layout.Card(layout.CardOptions{Title: pixel.Fixed("QUEST"), Icon: icon.Scroll, Footer: func() {
			input.Button("ACCEPT", func() { log("quest accepted") }, input.ButtonOptions{})
			input.Button("LATER", func() { log("quest saved for later") }, input.ButtonOptions{})
		}}, func() {
			pixel.Text("Find the lost cartridge.", pixel.TextOptions{})
			pixel.Text("Reward: 300 G", pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}

func demoSection(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(220))).Children(func() {
		layout.Section("Sound", layout.SectionOptions{}, func() {
			pixel.Text("Music   8", pixel.TextOptions{})
			pixel.Text("Effects 5", pixel.TextOptions{})
		})
	})
}

func demoDivider(log func(string)) {
	k := pixel.K()
	names := []string{"SOLID", "DOTTED", "DASHED", "DOUBLE", "ORNAMENT"}
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Stretch)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(k.D(4))).Children(func() {
			for i, n := range names {
				pixel.Text(n, pixel.TextOptions{Slot: pixel.Faint})
				layout.Divider(layout.DividerOptions{Style: layout.DividerStyle(i)})
			}
		})
		for i := range names {
			layout.Divider(layout.DividerOptions{Vertical: true, Style: layout.DividerStyle(i), Slot: pixel.Accent})
		}
	})
}

func demoScrollArea(log func(string)) {
	k := pixel.K()
	at := ui.NewScrollState()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		layout.ScrollArea(at, layout.ScrollAreaOptions{Label: "Bestiary"}, func() {
			for i := range 40 {
				pixel.Text(fmt.Sprintf("No.%03d %s", i+1, monsters[i%len(monsters)]), pixel.TextOptions{})
			}
		}).Style(s.Width(k.D(200)), s.Height(k.D(112)))
		first := true
		ui.Watch(at.Y, func(y, _ float32) {
			if !first {
				log(fmt.Sprintf("scrolled to %d dots", int(y/k.Dot())))
			}
			first = false
		})
		pixel.Text(func() string { return fmt.Sprintf("Y %d of %d dots", int(at.Y()/k.Dot()), int(at.MaxY()/k.Dot())) }, pixel.TextOptions{Slot: pixel.Faint})
	})
}

func demoSplit(log func(string)) {
	k := pixel.K()
	size := ui.NewSignal(120)
	pane := func(name string) func() {
		return func() {
			layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well}, func() { pixel.Text(name, pixel.TextOptions{}) }).Style(fill)
		}
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(k.D(96))).Children(func() {
		root := layout.Split(size, layout.SplitOptions{Label: "Map and log"}, pane("MAP"), pane("LOG")).Style(fill)
		root.OnChange(func() { log(fmt.Sprintf("split %d dots", size.Peek())) })
	})
}

func demoGrid(log func(string)) {
	k := pixel.K()
	items := []*pixel.Sprite{icon.Sword, icon.Shield, icon.Potion, icon.Gem, icon.Key, icon.Coin}
	self := func(sp *pixel.Sprite) *pixel.Sprite { return sp }
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Start)).Children(func() {
		for _, lines := range []layout.GridLines{layout.SolidLines, layout.DottedLines} {
			layout.Grid(items, self, layout.GridOptions{Columns: pixel.Fixed(3), Lines: lines}, func(sp *pixel.Sprite) {
				display.Icon(sp, display.IconOptions{Scale: 2})
			})
		}
	})
}

func demoTiles(log func(string)) {
	k := pixel.K()
	items := []*pixel.Sprite{icon.Sun, icon.Moon, icon.Cloud, icon.Snowflake, icon.Leaf, icon.Flower, icon.Flame, icon.Drop, icon.Bolt, icon.Star}
	self := func(sp *pixel.Sprite) *pixel.Sprite { return sp }
	layout.Tiles(items, self, layout.TilesOptions{W: 28}, func(sp *pixel.Sprite) {
		painted(k, func(g pixel.Canvas) { g.Frame(0, 0, 28, 28, pixel.Raised, pixel.Face) }).
			Style(fill, s.Align(s.Center), s.Justify(s.Center)).Children(func() { display.Icon(sp, display.IconOptions{}) })
	}).Style(s.Width(k.D(160)))
}

func demoMasonry(log func(string)) {
	k := pixel.K()
	type brick struct{ n, h int }
	var bricks []brick
	for i, h := range []int{40, 24, 56, 32, 24, 48, 32, 40} {
		bricks = append(bricks, brick{i + 1, h})
	}
	slots := []pixel.Slot{pixel.Accent, pixel.Good, pixel.Info, pixel.Warn, pixel.Magic}
	layout.Masonry(bricks, func(b brick) int { return b.n }, func(b brick) int { return b.h }, layout.MasonryOptions{}, func(b brick) {
		painted(k, func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Flat, slots[(b.n-1)%len(slots)])
			g.Micro(3, 3, fmt.Sprint(b.n), pixel.Ink, 1)
		}).Style(fill)
	}).Style(s.Width(k.D(180)))
}

func demoAspectBox(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(160))).Children(func() {
		layout.AspectBox(layout.AspectBoxOptions{W: 16, H: 9}, func() {
			painted(k, func(g pixel.Canvas) {
				for i := range 17 {
					g.Dither(0, i*g.H/17, g.W, g.H/17+1, pixel.Back, pixel.Info, i)
				}
				g.Text(4, 2, fmt.Sprintf("16:9  %d×%d", g.W, g.H), pixel.Ink, 1)
			}).Style(fill)
		})
	})
}

func demoLayers(log func(string)) {
	k := pixel.K()
	layout.Layers(layout.LayersOptions{}, func() {
		painted(k, func(g pixel.Canvas) { g.Dither(0, 0, g.W, g.H, pixel.Well, pixel.Info, 6) }).Style(fill)
	}, func() {
		ui.Box().Style(fill, s.Align(s.Center), s.Justify(s.Center)).Children(func() { display.Icon(icon.Chest, display.IconOptions{Scale: 3}) })
	}, func() {
		ui.Box().Style(s.Padding(k.D(3))).Children(func() { pixel.Text("LAYER 3", pixel.TextOptions{}) })
	}).Style(s.Width(k.D(120)), s.Height(k.D(64)))
}

func demoViewport(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(s.Fill), s.Height(k.D(100))).Children(func() {
		layout.Viewport(layout.ViewportOptions{W: 64, H: 40}, func() {
			painted(pixel.K(), func(g pixel.Canvas) {
				g.Rect(0, 0, g.W, g.H, pixel.Info)
				g.Rect(0, 30, g.W, 10, pixel.Good)
				g.Disc(50, 10, 5, pixel.Warn)
				g.Micro(3, 3, "64X40", pixel.Ink, 1)
			}).Style(fill)
		})
	})
}

func demoTitleBar(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(220))).Children(func() {
		layout.TitleBar("Untitled", layout.TitleBarOptions{
			OnClose:    func() { log("close") },
			OnMinimize: func() { log("minimize") },
		})
	})
}

func demoStatusBar(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(k.D(260))).Children(func() {
		layout.StatusBar([]layout.Segment{{ID: "state", Text: "Ready"}, {ID: "place", Text: "Ln 1, Col 1"}, {ID: "encoding", Text: "UTF-8"}}, layout.StatusBarOptions{})
	})
}

func demoResizable(log func(string)) {
	w, h := ui.NewSignal(120), ui.NewSignal(56)
	root := layout.Resizable(w, h, layout.ResizableOptions{MinW: 48, MinH: 32, MaxW: 240, MaxH: 120}, func() {
		layout.Panel(layout.PanelOptions{Style: pixel.Sunken, Fill: pixel.Well}, func() {
			pixel.Text(func() string { return fmt.Sprintf("%d×%d", w.Get(), h.Get()) }, pixel.TextOptions{})
		}).Style(fill)
	})
	root.OnChange(func() { log(fmt.Sprintf("size %d×%d", w.Peek(), h.Peek())) })
}

func demoHandheld(log func(string)) {
	k := pixel.K()
	at := ui.NewSignal([2]int{36, 20})
	moves := map[string][2]int{"up": {0, -4}, "down": {0, 4}, "left": {-4, 0}, "right": {4, 0}}
	press := func(button string) {
		switch button {
		case "a":
			log("A: jump")
		case "b":
			log("B: run")
		default:
			v := at.Peek()
			v[0] = max(0, min(v[0]+moves[button][0], 80-slime.W))
			v[1] = max(0, min(v[1]+moves[button][1], 56-slime.H))
			at.Set(v)
			log(button)
		}
	}
	layout.Handheld(layout.HandheldOptions{ScreenW: 80, ScreenH: 56, Brand: "8BIT POCKET", Label: "Pocket console", OnPress: press}, func() {
		pixel.Paint(k, ui.Box().Style(fill), func(g pixel.Canvas) {
			v := at.Peek()
			g.Rect(0, 0, g.W, g.H, pixel.Well)
			g.Sprite(v[0], v[1], slime, g.Step(4)/2, pixel.Ink, 1)
		}, func() { at.Get() })
	})
}

func demoCRTFrame(log func(string)) {
	k := pixel.K()
	layout.CRTFrame(layout.CRTFrameOptions{Brand: "8BIT CRT"}, func() {
		ui.Column().Style(s.Width(k.D(180)), s.Height(k.D(72)), s.Padding(k.D(4))).Children(func() {
			pixel.Text("READY.", pixel.TextOptions{Slot: pixel.Good})
			pixel.Text("10 PRINT \"HI\"", pixel.TextOptions{Slot: pixel.Good})
		})
	}).Style(s.AlignSelf(s.Start))
}

func demoAppFrame(log func(string)) {
	k := pixel.K()
	ui.Box().Style(s.Width(s.Fill), s.Height(k.D(150))).Children(func() {
		layout.AppFrame(layout.AppFrameOptions{SidebarWidth: 72}, func() {
			pixel.Text("8BIT MAIL", pixel.TextOptions{})
		}, func() {
			for _, box := range []string{"Inbox", "Sent", "Spam"} {
				input.Button(box, func() { log("open " + box) }, input.ButtonOptions{})
			}
		}, func() {
			pixel.Text("No new mail. Go outside.", pixel.TextOptions{})
		}, func() {
			pixel.Text("3 folders", pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
