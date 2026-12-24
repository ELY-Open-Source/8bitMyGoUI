package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var lootEntries = []Entry{
	{280, "ResultScreen", "结算画面", "game", "Time and score count up; then the rank lands.", demoResultScreen},
	{281, "Crafting", "合成台", "game", "Click a cell to swap ingredients. Herb over water makes a potion.", demoCrafting},
	{282, "LootPopup", "获得物品", "game", "YOU GOT: something nice! The item rises out of the box.", demoLootPopup},
	{283, "TreasureChest", "宝箱", "game", "Press the chest. It creaks open; the gem floats up.", demoTreasureChest},
	{284, "GachaReel", "扭蛋转轮", "game", "SPIN: three reels, stopping one by one. No real money involved.", demoGachaReel},
	{285, "InteractPrompt", "互动提示", "game", "Walk up to the mayor and a TALK bubble bobs above him.", demoInteractPrompt},
	{286, "TurnOrder", "行动顺序", "game", "Who acts next. The active one stands raised.", demoTurnOrder},
	{287, "BattleLog", "战斗日志", "game", "Combat lines roll up as the fight goes on.", demoBattleLog},
	{288, "TargetSelector", "目标选择", "game", "A ▼ over the target. Arrows choose; Enter attacks.", demoTargetSelector},
	{289, "ATBGauge", "行动槽", "game", "Each gauge fills at its hero's speed and flashes READY.", demoATBGauge},
	{290, "StaminaBar", "耐力条", "game", "Sprint and it drains; rest and it refills.", demoStaminaBar},
}

var (
	herb  = data.Item{Sprite: icon.Leaf, Name: "Herb"}
	water = data.Item{Sprite: icon.Drop, Name: "Water"}
)

func demoResultScreen(log func(string)) {
	k := pixel.K()
	result := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		// A new key makes a fresh screen; counts run again.
		ui.Box().Children(func() {
			pixel.DynamicOn(result.Get, func(int) {
				game.ResultScreen("Stage clear", pixel.Fixed(83*time.Second+450*time.Millisecond), pixel.Fixed(12500), "S", game.ResultScreenOptions{})
			})
		})
		small("AGAIN", func() {
			result.Set(result.Peek() + 1)
			log("counting again")
		}, nil)
	})
}

func demoCrafting(log func(string)) {
	bench := make([]data.Item, 9)
	bench[1], bench[4] = herb, water
	grid, cell := ui.NewSignalFunc(bench, nil), ui.NewSignal(0)
	recipes := []game.Recipe{{Grid: [9]string{1: "Herb", 4: "Water"}, Result: data.Item{Sprite: icon.Potion, Name: "Potion"}}}
	game.Crafting("Workbench", grid, recipes, cell, game.CraftingOptions{
		// A picked cell cycles: empty, herb, water.
		OnPick: func(i int) {
			next := slices.Clone(grid.Peek())
			switch next[i].Name {
			case "":
				next[i] = herb
			case "Herb":
				next[i] = water
			default:
				next[i] = data.Item{}
			}
			grid.Set(next)
			log(fmt.Sprintf("cell %d: %s", i+1, next[i].Name))
		},
		OnCraft: func(data.Item) {
			grid.Set(make([]data.Item, 9))
			log("made a potion!")
		},
	})
}

func demoLootPopup(log func(string)) {
	popup := ui.NewSignal(false)
	small("OPEN THE BOX", func() {
		popup.Set(true)
		log("ooh")
	}, popup.Get)
	game.LootPopup(pixel.Fixed(data.Item{Sprite: icon.Potion, Name: "POTION", Count: 3}), popup, game.LootPopupOptions{
		OnClose: func() { log("put it in the bag") },
	})
}

func demoTreasureChest(log func(string)) {
	k := pixel.K()
	chest := ui.NewSignal(false)
	ui.Row().Style(style.Gap(k.D(10)), style.Align(style.End)).Children(func() {
		game.TreasureChest("Chest", pixel.Fixed(data.Item{Sprite: icon.Gem, Name: "Gem"}), chest).
			OnChange(func() { log("a gem!") })
		small("CLOSE", func() {
			chest.Set(false)
			log("closed")
		}, func() bool { return !chest.Get() })
	})
}

// faces are the gacha reel's faces.
var faces = []data.Item{{Sprite: icon.Star, Name: "Star"}, {Sprite: icon.Heart, Name: "Heart"}, {Sprite: icon.Coin, Name: "Coin"}, {Sprite: icon.Skull, Name: "Skull"}, {Sprite: icon.Gem, Name: "Gem"}}

func demoGachaReel(log func(string)) {
	k := pixel.K()
	dice := gameDice()
	stops, spin := ui.NewSignal([3]int{}), ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		game.GachaReel("Reels", faces, stops.Get, spin.Get, game.GachaReelOptions{OnDone: func() {
			at := stops.Peek()
			log(fmt.Sprintf("%s %s %s", faces[at[0]].Name, faces[at[1]].Name, faces[at[2]].Name))
		}})
		small("SPIN", func() {
			stops.Set([3]int{dice.IntN(len(faces)), dice.IntN(len(faces)), dice.IntN(len(faces))})
			spin.Set(spin.Peek() + 1)
			log("spinning")
		}, nil)
	})
}

func demoInteractPrompt(log func(string)) {
	k := pixel.K()
	near := ui.NewSignal(true)
	ui.Row().Style(style.Gap(k.D(16)), style.Align(style.End), style.PaddingTop(k.D(24))).Children(func() {
		mayor := ui.Box().Style(style.Width(k.D(24)), style.Height(k.D(24))).Label("Mayor")
		pixel.Paint(k, mayor, func(g pixel.Canvas) { g.Sprite(0, 0, game.Hero, 0, pixel.Ink, 2) }, nil)
		pixel.Show(near, func() { game.InteractPrompt(mayor, "TALK", game.InteractPromptOptions{}) })
		input.Toggle("NEAR THE MAYOR", near, input.ToggleOptions{Size: input.Small}).
			OnChange(func() { log(fmt.Sprintf("near %v", near.Peek())) })
	})
}

// fighters are the turn order demo's lineup.
var fighters = []game.Fighter{{Name: "Aria", Portrait: game.Hero}, {Name: "Slime", Portrait: slime, Foe: true}, {Name: "Brom", Portrait: game.Hero}, {Name: "Bat", Portrait: icon.Bug, Foe: true}}

func demoTurnOrder(log func(string)) {
	k := pixel.K()
	turn := ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(10)), style.Align(style.Center)).Children(func() {
		game.TurnOrder("Turns", fighters, turn.Get, game.TurnOrderOptions{})
		small("NEXT TURN", func() {
			turn.Set((turn.Peek() + 1) % len(fighters))
			log(fighters[turn.Peek()].Name + "'s turn")
		}, nil)
	})
}

func demoBattleLog(log func(string)) {
	k := pixel.K()
	dice := gameDice()
	lines := ui.NewSignalFunc([]game.Line(nil), nil)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.BattleLog("Battle", lines, game.BattleLogOptions{})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			small("ATTACK", func() {
				line := game.Line{Text: fmt.Sprintf("Slime takes %d.", 3+dice.IntN(9)), Slot: pixel.Bad}
				lines.Set(append(slices.Clone(lines.Peek()), game.Line{Text: "Aria attacks!"}, line))
				log(line.Text)
			}, nil)
			small("HEAL", func() {
				lines.Set(append(slices.Clone(lines.Peek()), game.Line{Text: "Brom heals 8.", Slot: pixel.Good}))
				log("healed")
			}, nil)
		})
	})
}

func demoTargetSelector(log func(string)) {
	enemies := []game.Enemy{{ID: "slime", Name: "Slime", Sprite: slime, HP: 6, MaxHP: 9}, {ID: "bat", Name: "Bat", Sprite: icon.Bug, HP: 5, MaxHP: 5}, {ID: "ghost", Name: "Ghost", Sprite: icon.Skull, MaxHP: 7}}
	name := func(id string) string {
		return enemies[slices.IndexFunc(enemies, func(e game.Enemy) bool { return e.ID == id })].Name
	}
	target := ui.NewSignal(enemies[0].ID)
	game.TargetSelector("Targets", enemies, target, game.TargetSelectorOptions{
		OnChoose: func(id string) { log("attack " + name(id)) },
	}).OnChange(func() { log("aim at " + name(target.Peek())) })
}

func demoATBGauge(log func(string)) {
	k, c := pixel.K(), ui.Current()
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		for _, h := range []struct {
			name  string
			speed int
		}{{"ARIA", 30}, {"BROM", 45}, {"CYRA", 20}} {
			ready := ui.NewSignal(c.Now())
			ui.Row().Style(style.Gap(k.D(6)), style.Align(style.End)).Children(func() {
				// Each gauge fills in its hero's speed, in tenths.
				fill := since(ready.Get, 10, h.speed)
				game.ATBGauge(h.name, func() float64 { return float64(fill()) / float64(h.speed) }, game.ATBGaugeOptions{Width: 80})
				small("ACT", func() {
					ready.Set(c.Now())
					log(h.name + " acts")
				}, func() bool { return fill() < h.speed })
			})
		}
	})
}

func demoStaminaBar(log func(string)) {
	k, c := pixel.K(), ui.Current()
	stamina, sprint := ui.NewSignal(1.0), ui.NewSignal(false)
	last := c.Now()
	// Sprinting drains a quarter a second; rest refills a tenth.
	settle := func(sprinting bool) {
		now := c.Now()
		if dt := max(0, now.Sub(last).Seconds()); sprinting {
			stamina.Set(max(0, stamina.Peek()-dt/4))
		} else {
			stamina.Set(min(1, stamina.Peek()+dt/10))
		}
		last = now
		if sprint.Peek() && stamina.Peek() == 0 {
			sprint.Set(false)
			log("out of breath")
		}
	}
	tick := pixel.At(func(t time.Time) time.Time {
		if sprint.Get() || stamina.Get() < 1 {
			return t.Truncate(time.Second / 10).Add(time.Second / 10)
		}
		return time.Time{}
	})
	ui.Watch(tick.Get, func(time.Time, time.Time) { settle(sprint.Peek()) })
	ui.Row().Style(style.Gap(k.D(10)), style.Align(style.End)).Children(func() {
		game.StaminaBar("STAMINA", stamina, game.StaminaBarOptions{})
		empty := func() bool { return stamina.Get() == 0 }
		toggle := input.Toggle("SPRINT", sprint, input.ToggleOptions{Size: input.Small})
		toggle.OnChange(func() {
			// The time up to the switch ran the other way.
			settle(!sprint.Peek())
			log(fmt.Sprintf("sprint %v", sprint.Peek()))
		})
		toggle.Disabled(empty)
		pixel.Park(toggle, empty)
	})
}
