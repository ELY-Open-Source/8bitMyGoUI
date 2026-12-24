package gallery

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/navigation"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var navigationEntries = []Entry{
	{131, "Tabs", "标签页", "navigation", "Folder tabs; the chosen one joins its panel. Arrows move.", demoTabs},
	{132, "VerticalTabs", "竖排标签", "navigation", "Tabs down the left edge, for settings screens.", demoVerticalTabs},
	{133, "Sidebar", "侧边栏", "navigation", "Sections of items with icons and badges. Up and Down choose; one Tab stop.", demoSidebar},
	{134, "Breadcrumbs", "面包屑", "navigation", "Where you are, split by pointers. Every part but the last walks back.", demoBreadcrumbs},
	{135, "CommandMenu", "指令菜单", "navigation", "FIGHT, MAGIC, ITEM, RUN, with a bobbing ▶. Enter picks; Escape backs out.", demoCommandMenu},
	{136, "MenuBar", "菜单栏", "navigation", "A bar of menus. Click one, then the arrows go across and down.", demoMenuBar},
	{137, "DropdownMenu", "下拉菜单", "navigation", "A button with a menu: icons, rules and shortcut names.", demoDropdownMenu},
	{138, "ContextMenu", "右键菜单", "navigation", "Right click, or the menu key, opens a menu at the pointer.", demoContextMenu},
	{139, "Pagination", "分页", "navigation", "◀ 1 … 4 5 6 … 12 ▶. The current page is pressed in.", demoPagination},
	{140, "PageDots", "页码点", "navigation", "A dot per page; click one, or use the arrows.", demoPageDots},
	{141, "Steps", "关卡阶段", "navigation", "Flags along a trail: cleared, waving where you are, locked ahead.", demoSteps},
	{142, "NavRail", "导航栏", "navigation", "A rail of icons. Hover or focus one and it says its name.", demoNavRail},
	{143, "BottomNav", "底部导航", "navigation", "Icons over labels along the bottom, for small screens.", demoBottomNav},
	{144, "CommandPalette", "命令面板", "navigation", "Cmd+K, type a few letters, press Enter.", demoCommandPalette},
	{145, "BackForward", "前进后退", "navigation", "◀ and ▶ walking a router's history.", demoBackForward},
	{146, "TableOfContents", "目录", "navigation", "A manual's sections; ▶ marks where you are.", demoTableOfContents},
	{147, "LevelSelect", "选关", "navigation", "Stages in a grid: locked, open, or cleared with stars.", demoLevelSelect},
	{148, "WorldMap", "世界地图", "navigation", "Places on dotted trails. The arrows walk the hero; Enter goes in.", demoWorldMap},
	{149, "Toolbar", "工具栏", "navigation", "Tool buttons as one Tab stop; arrows move along.", demoToolbar},
	{150, "DocumentTabs", "文档标签", "navigation", "Tabs you can close with × or Delete.", demoDocumentTabs},
}

func demoTabs(log func(string)) {
	tab := ui.NewSignal("items")
	names := options("items", "ITEMS", "magic", "MAGIC", "status", "STATUS")
	body := map[string]string{"items": "Potion ×3, Ether ×1, Tent ×1", "magic": "Fire, Cure, Haste", "status": "HP 42/42  MP 12/18  LV 7"}
	navigation.Tabs("Menu", names, tab, func() {
		pixel.Text(func() string { return body[tab.Get()] }, pixel.TextOptions{})
	}).OnChange(func() { log(labelOf(names, tab.Peek())) })
}

func demoVerticalTabs(log func(string)) {
	tab := ui.NewSignal("video")
	names := options("video", "Video", "audio", "Audio", "controls", "Controls")
	navigation.VerticalTabs("Settings", names, tab, func() {
		pixel.Text(func() string { return labelOf(names, tab.Get()) + " settings go here." }, pixel.TextOptions{Slot: pixel.Faint})
	}).OnChange(func() { log(labelOf(names, tab.Peek())) })
}

func demoSidebar(log func(string)) {
	side := ui.NewSignal("town")
	// The log names an item by its place among all.
	order := []string{"town", "field", "dungeon", "letters", "options"}
	navigation.Sidebar("Places", []navigation.SidebarSection{
		{ID: "world", Title: "WORLD", Items: []navigation.SidebarItem{{ID: "town", Icon: icon.Home, Label: "Town"}, {ID: "field", Icon: icon.Map, Label: "Field"}, {ID: "dungeon", Icon: icon.Skull, Label: "Dungeon"}}},
		{ID: "inbox", Title: "INBOX", Items: []navigation.SidebarItem{{ID: "letters", Icon: icon.Mail, Label: "Letters", Badge: "3"}}},
		{ID: "system", Title: "SYSTEM", Items: []navigation.SidebarItem{{ID: "options", Icon: icon.Settings, Label: "Options"}}},
	}, side, navigation.SidebarOptions{}).OnChange(func() {
		log(fmt.Sprintf("item %d", slices.Index(order, side.Peek())))
	})
}

func demoBreadcrumbs(log func(string)) {
	crumbs := listSignal(options("world", "World", "cave", "Cave", "b1", "B1", "b2", "B2")...)
	navigation.Breadcrumbs("Path", crumbs, navigation.BreadcrumbsOptions{OnClick: func(id string) {
		all := crumbs.Peek()
		i := slices.IndexFunc(all, func(o input.Option) bool { return o.ID == id })
		crumbs.Set(slices.Clip(all[:i+1]))
		log("back to " + all[i].Label)
	}})
	pixel.Show(func() bool { return len(crumbs.Get()) < 4 }, func() {
		input.Button("GO DEEPER", func() {
			n := len(crumbs.Peek()) - 1
			crumbs.Set(append(slices.Clip(crumbs.Peek()), input.Option{ID: fmt.Sprintf("b%d", n), Label: fmt.Sprintf("B%d", n)}))
			log("deeper")
		}, input.ButtonOptions{Size: input.Small})
	})
}

// menuLabel is the label of the item with id.
func menuLabel(items []navigation.MenuItem, id string) string {
	return items[slices.IndexFunc(items, func(it navigation.MenuItem) bool { return it.ID == id })].Label
}

func demoCommandMenu(log func(string)) {
	items := []navigation.MenuItem{{ID: "fight", Label: "FIGHT"}, {ID: "magic", Label: "MAGIC", Disabled: true}, {ID: "item", Label: "ITEM"}, {ID: "run", Label: "RUN"}}
	navigation.CommandMenu("Command", items, navigation.CommandMenuOptions{
		OnChoose: func(id string) { log(menuLabel(items, id)) },
		OnCancel: func() { log("back") },
	})
}

func demoMenuBar(log func(string)) {
	menus := []navigation.Menu{
		{ID: "file", Title: "File", Items: []navigation.MenuItem{{ID: "new", Label: "New game"}, {ID: "load", Label: "Load", Icon: icon.FolderOpen}, {ID: "save", Label: "Save", Icon: icon.Save, Keys: "CTRL+S"}, {ID: "rule", Separator: true}, {ID: "quit", Label: "Quit"}}},
		{ID: "edit", Title: "Edit", Items: []navigation.MenuItem{{ID: "undo", Label: "Undo", Keys: "CTRL+Z"}, {ID: "redo", Label: "Redo", Keys: "CTRL+Y", Disabled: true}}},
		{ID: "help", Title: "Help", Items: []navigation.MenuItem{{ID: "controls", Label: "Controls"}, {ID: "about", Label: "About"}}},
	}
	navigation.MenuBar("Main menu", menus, navigation.MenuBarOptions{OnChoose: func(menu, item string) {
		m := menus[slices.IndexFunc(menus, func(m navigation.Menu) bool { return m.ID == menu })]
		log(m.Title + " › " + menuLabel(m.Items, item))
	}})
}

func demoDropdownMenu(log func(string)) {
	items := []navigation.MenuItem{{ID: "swap", Label: "Swap", Icon: icon.Refresh}, {ID: "equip", Label: "Equip", Icon: icon.Sword}, {ID: "status", Label: "Status", Icon: icon.User}, {ID: "rule", Separator: true}, {ID: "dismiss", Label: "Dismiss", Icon: icon.Trash, Disabled: true}}
	navigation.DropdownMenu("Party", items, navigation.DropdownMenuOptions{OnChoose: func(id string) { log(menuLabel(items, id)) }})
}

func demoContextMenu(log func(string)) {
	k := pixel.K()
	items := []navigation.MenuItem{{ID: "inspect", Label: "Inspect", Icon: icon.Search}, {ID: "pet", Label: "Pet", Icon: icon.Heart}, {ID: "rule", Separator: true}, {ID: "throw", Label: "Throw", Icon: icon.Bolt}}
	navigation.ContextMenu("Slime", items, navigation.ContextMenuOptions{OnChoose: func(id string) { log(menuLabel(items, id)) }}, func() {
		painted(k, func(g pixel.Canvas) {
			g.Dither(0, 0, g.W, g.H, pixel.Face, pixel.Good, 2)
			g.Text(8, 12, "Right click the slime", pixel.Faint, 1)
		}).Style(s.Width(k.D(160)), s.Height(k.D(40))).Label("Right click the slime")
	})
}

func demoPagination(log func(string)) {
	page := ui.NewSignal(5)
	navigation.Pagination("Pages", page, 12).OnChange(func() { log(fmt.Sprintf("page %d", page.Peek())) })
}

func demoPageDots(log func(string)) {
	k := pixel.K()
	dot := ui.NewSignal(1)
	tips := []string{"Jump with Space.", "Hold Shift to run.", "Talk to everyone.", "Check the pots.", "Save often."}
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		pixel.Text(func() string { return tips[dot.Get()-1] }, pixel.TextOptions{})
		navigation.PageDots("Tips", dot, len(tips)).OnChange(func() { log(fmt.Sprintf("tip %d", dot.Peek())) })
	})
}

func demoSteps(log func(string)) {
	k := pixel.K()
	level := ui.NewSignal(2)
	stops := []string{"Gate", "Forest", "Cave", "Peak", "Castle"}
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		navigation.Steps(stops, level.Get, navigation.StepsOptions{})
		ui.Row().Style(s.Gap(k.D(4))).Children(func() {
			step := func(name string, d, end int) {
				off := ui.NewMemo(func() bool { return level.Get() == end })
				b := input.Button(name, func() {
					level.Set(level.Peek() + d)
					log("at " + stops[level.Peek()])
				}, input.ButtonOptions{Size: input.Small}).Disabled(off)
				pixel.Park(b, off.Get)
			}
			step("BACK", -1, 0)
			step("ONWARD", 1, len(stops)-1)
		})
	})
}

// navLabel is the label of the item with id.
func navLabel(items []navigation.NavItem, id string) string {
	return items[slices.IndexFunc(items, func(it navigation.NavItem) bool { return it.ID == id })].Label
}

func demoNavRail(log func(string)) {
	rail := ui.NewSignal("home")
	items := []navigation.NavItem{{ID: "home", Icon: icon.Home, Label: "Home"}, {ID: "map", Icon: icon.Map, Label: "Map"}, {ID: "inventory", Icon: icon.Gem, Label: "Inventory"}, {ID: "options", Icon: icon.Settings, Label: "Options"}}
	navigation.NavRail("Rail", items, rail).OnChange(func() { log(navLabel(items, rail.Peek())) })
}

func demoBottomNav(log func(string)) {
	bottom := ui.NewSignal("home")
	items := []navigation.NavItem{{ID: "home", Icon: icon.Home, Label: "Home"}, {ID: "quests", Icon: icon.Flag, Label: "Quests"}, {ID: "bag", Icon: icon.Chest, Label: "Bag"}, {ID: "me", Icon: icon.User, Label: "Me"}}
	navigation.BottomNav("Bottom", items, bottom).OnChange(func() { log(navLabel(items, bottom.Peek())) })
}

func demoCommandPalette(log func(string)) {
	open := ui.NewSignal(false)
	cmds := []navigation.MenuItem{{ID: "save", Label: "Save game", Keys: "CTRL+S"}, {ID: "load", Label: "Load game"}, {ID: "music", Label: "Toggle music"}, {ID: "palette", Label: "Change palette", Keys: "P"}, {ID: "rename", Label: "Rename hero"}, {ID: "delete", Label: "Delete save", Disabled: true}}
	input.Button("OPEN (CMD+K)", func() {
		open.Set(true)
		log("palette open")
	}, input.ButtonOptions{Size: input.Small})
	navigation.CommandPalette("Commands", cmds, open, navigation.CommandPaletteOptions{OnRun: func(id string) { log("ran " + menuLabel(cmds, id)) }})
}

func demoBackForward(log func(string)) {
	k := pixel.K()
	router := ui.NewRouter("/town")
	router.Push("/field")
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		navigation.BackForward(router, navigation.BackForwardOptions{OnMove: func() {
			log("now at " + router.Path())
		}})
		pixel.Text(router.Path, pixel.TextOptions{Slot: pixel.Accent})
		for _, place := range []string{"/castle", "/shop"} {
			input.Button(place, func() {
				router.Push(place)
				log("went to " + place)
			}, input.ButtonOptions{Size: input.Small})
		}
	})
}

func demoTableOfContents(log func(string)) {
	toc := ui.NewSignal("start")
	items := []navigation.TocItem{{ID: "start", Title: "Getting started"}, {ID: "controls", Title: "Controls", Level: 1}, {ID: "saving", Title: "Saving", Level: 1}, {ID: "combat", Title: "Combat"}, {ID: "magic", Title: "Magic", Level: 1}, {ID: "credits", Title: "Credits"}}
	navigation.TableOfContents("Manual", items, toc, navigation.TableOfContentsOptions{}).OnChange(func() {
		log(items[slices.IndexFunc(items, func(it navigation.TocItem) bool { return it.ID == toc.Peek() })].Title)
	})
}

func demoLevelSelect(log func(string)) {
	level := ui.NewSignal("1-3")
	stages := []navigation.Stage{
		{ID: "1-1", Name: "1-1", Cleared: true, Stars: 3}, {ID: "1-2", Name: "1-2", Cleared: true, Stars: 2}, {ID: "1-3", Name: "1-3", Cleared: true, Stars: 1},
		{ID: "1-4", Name: "1-4"}, {ID: "1-5", Name: "1-5", Locked: true}, {ID: "2-1", Name: "2-1", Locked: true}, {ID: "2-2", Name: "2-2", Locked: true},
		{ID: "2-3", Name: "2-3", Locked: true}, {ID: "2-4", Name: "2-4", Locked: true}, {ID: "boss", Name: "BOSS", Locked: true},
	}
	name := func(id string) string {
		return stages[slices.IndexFunc(stages, func(st navigation.Stage) bool { return st.ID == id })].Name
	}
	navigation.LevelSelect("Stages", stages, level, navigation.LevelSelectOptions{OnChoose: func(id string) { log("enter " + name(id)) }}).
		OnChange(func() { log("on " + name(level.Peek())) })
}

func demoWorldMap(log func(string)) {
	node := ui.NewSignal("home")
	nodes := []navigation.MapNode{{ID: "home", Name: "Home", X: 24, Y: 100}, {ID: "woods", Name: "Woods", X: 84, Y: 70}, {ID: "lake", Name: "Lake", X: 150, Y: 100}, {ID: "tower", Name: "Tower", X: 120, Y: 28}, {ID: "lair", Name: "Lair", X: 206, Y: 40, Locked: true}}
	paths := [][2]string{{"home", "woods"}, {"woods", "lake"}, {"woods", "tower"}, {"tower", "lair"}, {"lake", "lair"}}
	name := func(id string) string {
		return nodes[slices.IndexFunc(nodes, func(n navigation.MapNode) bool { return n.ID == id })].Name
	}
	navigation.WorldMap("World", nodes, paths, node, navigation.WorldMapOptions{OnEnter: func(id string) { log("entered " + name(id)) }}).
		OnChange(func() { log("walked to " + name(node.Peek())) })
}

func demoToolbar(log func(string)) {
	pen, ink := ui.NewSignal(true), ui.NewSignal(false)
	navigation.Toolbar("Tools", navigation.ToolbarOptions{}, func() {
		input.Toggle("", pen, input.ToggleOptions{Icon: pixel.Fixed(icon.Edit), Label: "Pen"}).OnChange(func() {
			log(fmt.Sprintf("pen %v", pen.Peek()))
		})
		input.Toggle("", ink, input.ToggleOptions{Icon: pixel.Fixed(icon.Drop), Label: "Fill"}).OnChange(func() {
			log(fmt.Sprintf("fill %v", ink.Peek()))
		})
		input.IconButton(pixel.Fixed(icon.Prev), "Undo", func() { log("undo") }, input.IconButtonOptions{})
		input.IconButton(pixel.Fixed(icon.Trash), "Clear", func() { log("clear") }, input.IconButtonOptions{Variant: pixel.Fixed(input.Danger)})
	})
}

func demoDocumentTabs(log func(string)) {
	k := pixel.K()
	docs := listSignal(options("map", "map.txt", "save1", "save1.dat", "notes", "notes.md")...)
	doc, made := ui.NewSignal("map"), 0
	at := func(id string) int {
		return slices.IndexFunc(docs.Peek(), func(o input.Option) bool { return o.ID == id })
	}
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		navigation.DocumentTabs("Files", docs, doc, navigation.DocumentTabsOptions{OnClose: func(id string) {
			i, chosen := at(id), max(0, at(doc.Peek()))
			log("closed " + docs.Peek()[i].Label)
			rest := slices.Delete(slices.Clone(docs.Peek()), i, i+1)
			docs.Set(rest)
			// The chosen place stays, as far as the tabs reach.
			if len(rest) > 0 {
				doc.Set(rest[min(chosen, len(rest)-1)].ID)
			}
		}}).OnChange(func() { log("open " + docs.Peek()[at(doc.Peek())].Label) })
		input.Button("NEW TAB", func() {
			made++
			id := fmt.Sprintf("untitled%d", made)
			docs.Set(append(slices.Clip(docs.Peek()), input.Option{ID: id, Label: id + ".txt"}))
			if len(docs.Peek()) == 1 {
				doc.Set(id)
			}
			log("new tab")
		}, input.ButtonOptions{Size: input.Small})
	})
}
