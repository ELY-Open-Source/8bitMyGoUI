package gallery

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var gameEntries = []Entry{
	{246, "HealthBar", "生命条", "game", "HIT and HEAL. The pink trail lags; under a quarter the bar blinks.", demoHealthBar},
	{247, "ManaBar", "魔力条", "game", "A spell costs 12 MP. Ticks mark every 10.", demoManaBar},
	{248, "ExpBar", "经验条", "game", "Slay slimes for XP. A full bar flashes and the level goes up.", demoExpBar},
	{249, "Hearts", "心形血量", "game", "Damage in quarter hearts. A potion mends a whole one.", demoHearts},
	{250, "Lives", "剩余命数", "game", "Your face, times lives. 1UP!", demoLives},
	{251, "CoinCounter", "金币", "game", "The coin spins; the count ticks up to the new total.", demoCoinCounter},
	{252, "ScoreBoard", "计分板", "game", "Beat the HI-SCORE and its label lights up.", demoScoreBoard},
	{253, "TimerHUD", "关卡计时", "game", "TIME runs out. Under 30 it turns red and blinks. Hurry!", demoTimerHUD},
	{254, "Minimap", "小地图", "game", "Walk with the D-pad; the fog lifts around you.", demoMinimap},
	{255, "Compass", "指南针", "game", "Turn the heading; the quest and town markers slide along.", demoCompass},
	{256, "Hotbar", "快捷栏", "game", "Press 1–9, scroll, or click. Enter uses the slot.", demoHotbar},
	{257, "Equipment", "装备栏", "game", "A paper doll. Arrows walk the slots; Enter opens one.", demoEquipment},
}

// small is a small button that off turns off.
func small(text string, onClick func(), off func() bool) ui.Element {
	b := input.Button(text, onClick, input.ButtonOptions{Size: input.Small})
	if off != nil {
		b.Disabled(off)
		pixel.Park(b, off)
	}
	return b
}

// since counts steps at fps from start, up to done.
func since(start func() time.Time, fps, done int) func() int {
	step := time.Second / time.Duration(fps)
	count := func(t time.Time) int {
		if start().IsZero() {
			return done
		}
		// A clock stepping back holds at zero.
		return int(max(0, min(t.Sub(start())/step, time.Duration(done))))
	}
	now := pixel.At(func(t time.Time) time.Time {
		if n := count(t); n < done {
			return start().Add(time.Duration(n+1) * step)
		}
		return time.Time{}
	})
	return func() int { return count(now.Get()) }
}

// gameDice rolls for the game demos.
func gameDice() *rand.Rand {
	return rand.New(rand.NewPCG(3, 4))
}

func demoHealthBar(log func(string)) {
	k := pixel.K()
	hp := ui.NewSignal(100)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.HealthBar("HP", hp.Get, pixel.Fixed(100), game.HealthBarOptions{Width: 140})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			small("HIT", func() {
				hp.Set(max(0, hp.Peek()-18))
				log(fmt.Sprintf("ouch! %d HP", hp.Peek()))
			}, func() bool { return hp.Get() == 0 })
			small("HEAL", func() {
				hp.Set(min(100, hp.Peek()+30))
				log(fmt.Sprintf("healed to %d HP", hp.Peek()))
			}, func() bool { return hp.Get() == 100 })
		})
	})
}

func demoManaBar(log func(string)) {
	k := pixel.K()
	mp := ui.NewSignal(60)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.ManaBar("MP", mp.Get, pixel.Fixed(60), game.ManaBarOptions{Width: 140})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			small("FIREBALL", func() {
				mp.Set(mp.Peek() - 12)
				log(fmt.Sprintf("fwoosh! %d MP left", mp.Peek()))
			}, func() bool { return mp.Get() < 12 })
			small("REST", func() {
				mp.Set(min(60, mp.Peek()+20))
				log("zzz")
			}, func() bool { return mp.Get() == 60 })
		})
	})
}

func demoExpBar(log func(string)) {
	k := pixel.K()
	level, xp := ui.NewSignal(1), ui.NewSignal(0)
	next := func() int { return level.Get() * 100 }
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.ExpBar("EXP", level.Get, xp.Get, next, game.ExpBarOptions{Width: 140})
		small("SLAY A SLIME", func() {
			log("+45 XP")
			got, need := xp.Peek()+45, level.Peek()*100
			if got >= need {
				level.Set(level.Peek() + 1)
				got -= need
				log(fmt.Sprintf("level up! LV %d", level.Peek()))
			}
			xp.Set(got)
		}, nil)
	})
}

func demoHearts(log func(string)) {
	k := pixel.K()
	hearts := ui.NewSignal(5.0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.Hearts("Life", hearts.Get, pixel.Fixed(5.0), game.HeartsOptions{})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			small("OUCH", func() {
				hearts.Set(max(0, hearts.Peek()-0.75))
				log(fmt.Sprintf("%.2f hearts", hearts.Peek()))
			}, func() bool { return hearts.Get() == 0 })
			small("POTION", func() {
				hearts.Set(min(5, hearts.Peek()+1))
				log("glug glug")
			}, func() bool { return hearts.Get() == 5 })
		})
	})
}

func demoLives(log func(string)) {
	k := pixel.K()
	lives := ui.NewSignal(3)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		game.Lives("Lives", lives.Get, game.LivesOptions{})
		small("1UP", func() {
			lives.Set(lives.Peek() + 1)
			log("1UP!")
		}, nil)
		small("FALL IN A PIT", func() {
			lives.Set(lives.Peek() - 1)
			log("aaaaa...")
		}, func() bool { return lives.Get() == 0 })
	})
}

func demoCoinCounter(log func(string)) {
	k := pixel.K()
	coins := ui.NewSignal(120)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		game.CoinCounter("Gold", coins.Get, game.CoinCounterOptions{Scale: 2})
		small("OPEN CHEST", func() {
			coins.Set(coins.Peek() + 250)
			log("+250 gold")
		}, nil)
	})
}

func demoScoreBoard(log func(string)) {
	k := pixel.K()
	score := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.ScoreBoard(score.Get, pixel.Fixed(9900), game.ScoreBoardOptions{})
		ui.Row().Style(style.Gap(k.D(4))).Children(func() {
			small("STOMP", func() {
				score.Set(score.Peek() + 1500)
				log(fmt.Sprintf("score %d", score.Peek()))
			}, nil)
			small("RESET", func() {
				score.Set(0)
				log("score reset")
			}, func() bool { return score.Get() == 0 })
		})
	})
}

func demoTimerHUD(log func(string)) {
	k, c := pixel.K(), ui.Current()
	deadline := ui.NewSignal(c.Now().Add(100 * time.Second))
	// The clock runs in quarter seconds until time is up.
	now := pixel.At(func(t time.Time) time.Time {
		if deadline.Get().After(t) {
			return t.Truncate(time.Second / 4).Add(time.Second / 4)
		}
		return time.Time{}
	})
	left := func() time.Duration { return max(0, deadline.Get().Sub(now.Get())) }
	ui.Row().Style(style.Gap(k.D(12)), style.Align(style.Center)).Children(func() {
		game.TimerHUD(left, game.TimerHUDOptions{})
		small("RESTART", func() {
			deadline.Set(c.Now().Add(100 * time.Second))
			log("go go go!")
		}, nil)
		small("SKIP TO 33", func() {
			deadline.Set(c.Now().Add(33 * time.Second))
			log("33 seconds left")
		}, func() bool { return left() <= 33*time.Second })
	})
}

// dungeon is the minimap demo's map.
var dungeon = []string{
	`############`,
	`#....~~....#`,
	`#.""...~...#`,
	`#.""..###..#`,
	`#.....#^^..#`,
	`############`,
}

// look lifts the fog two tiles around the player.
func look(seen [][]bool, at game.Spot) {
	for y := range dungeon {
		for x := range dungeon[y] {
			if max(x-at.X, at.X-x, y-at.Y, at.Y-y) <= 2 {
				seen[y][x] = true
			}
		}
	}
}

func demoMinimap(log func(string)) {
	k := pixel.K()
	at := ui.NewSignal(game.Spot{X: 2, Y: 2})
	var fog [][]bool
	for range dungeon {
		fog = append(fog, make([]bool, len(dungeon[0])))
	}
	look(fog, at.Peek())
	seen := ui.NewSignalFunc(fog, nil)
	step := map[input.Direction]game.Spot{input.Up: {Y: -1}, input.Down: {Y: 1}, input.Left: {X: -1}, input.Right: {X: 1}}
	ui.Row().Style(style.Gap(k.D(10)), style.Align(style.Center)).Children(func() {
		game.Minimap("Dungeon", dungeon, seen.Get, at.Get, []game.Marker{{Spot: game.Spot{X: 9, Y: 4}, Slot: pixel.Warn}}, game.MinimapOptions{Cell: 6})
		input.DPad("Walk", func(arm input.Direction) {
			d, ok := step[arm]
			if !ok {
				return
			}
			to := game.Spot{X: at.Peek().X + d.X, Y: at.Peek().Y + d.Y}
			if dungeon[to.Y][to.X] != '#' {
				at.Set(to)
				look(seen.Peek(), to)
				seen.Set(seen.Peek())
				log(fmt.Sprintf("at %d, %d", to.X, to.Y))
			}
		})
	})
}

func demoCompass(log func(string)) {
	k := pixel.K()
	heading := ui.NewSignal(30.0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.Compass("Heading", heading, []game.Bearing{{Degrees: 120, Slot: pixel.Warn}, {Degrees: 300, Slot: pixel.Info}}, game.CompassOptions{Width: 160})
		input.Slider("Heading", heading, input.SliderOptions{Max: 360, Width: 160}).OnChange(func() { log(fmt.Sprintf("%.0f°", heading.Peek())) })
	})
}

// pack is the hotbar demo's items.
var pack = []data.Item{
	{Sprite: icon.Sword, Name: "Sword", Rarity: display.Rare}, {Sprite: icon.Shield, Name: "Shield"}, {Sprite: icon.Potion, Name: "Potion", Count: 5},
	{Sprite: icon.Bolt, Name: "Bolt scroll", Rarity: display.Epic}, {Sprite: icon.Key, Name: "Key"}, {}, {Sprite: icon.Map, Name: "Map"}, {}, {Sprite: icon.Gem, Name: "Gem", Count: 3},
}

func demoHotbar(log func(string)) {
	slot := ui.NewSignal(0)
	game.Hotbar("Belt", pack, slot, game.HotbarOptions{OnUse: func(i int) {
		name := pack[i].Name
		if name == "" {
			name = "an empty hand"
		}
		log("used " + name)
	}}).OnChange(func() { log(fmt.Sprintf("slot %d", slot.Peek()+1)) })
}

func demoEquipment(log func(string)) {
	slot := ui.NewSignal(game.Weapon)
	gear := []data.Item{{Sprite: icon.Crown, Name: "Old crown", Rarity: display.Legendary}, {}, {Sprite: icon.Sword, Name: "Iron sword"}, {Sprite: icon.Shield, Name: "Pot lid"}, {}}
	game.Equipment("Gear", gear, slot, game.EquipmentOptions{OnPick: func(i int) { log(fmt.Sprintf("open slot %d", i)) }}).
		OnChange(func() { log(fmt.Sprintf("slot %d", slot.Peek())) })
}
