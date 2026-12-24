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
	"github.com/ELY-Open-Source/8bitMyGoUI/layout"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var rpgEntries = []Entry{
	{258, "SkillTree", "技能树", "game", "Spend points on open skills: click once to choose, twice to learn.", demoSkillTree},
	{259, "SkillButton", "技能按钮", "game", "Cast, then wait out the clockwise cooldown wipe.", demoSkillButton},
	{260, "StatusEffects", "状态效果", "game", "Buffs edged green, debuffs red, turns left in the corner.", demoStatusEffects},
	{261, "BossBar", "首领血条", "game", "A boss in phases. Hit it until it gets angry.", demoBossBar},
	{262, "DamageNumbers", "伤害数字", "game", "Numbers float up and dissolve. Criticals in gold!", demoDamageNumbers},
	{263, "QuestLog", "任务日志", "game", "Choose a quest to track; its objectives show beside it.", demoQuestLog},
	{264, "QuestTracker", "任务追踪", "game", "Compact objectives with counts. Go slay one.", demoQuestTracker},
	{265, "PartyFrames", "队伍面板", "game", "Cards with HP and MP. Brom needs a phoenix down.", demoPartyFrames},
	{266, "CharacterSheet", "角色面板", "game", "Who you are: class, level and stats.", demoCharacterSheet},
	{267, "LevelUpScreen", "升级分配", "game", "LEVEL UP! Spend points with ◀ ▶, then DONE.", demoLevelUpScreen},
	{268, "Shop", "商店", "game", "Buy at the price, sell at half. Too dear? It goes grey.", demoShop},
}

// talents is a root, two branches and a capstone.
func talents() []game.Skill {
	return []game.Skill{
		{ID: "slash", Name: "Slash", Sprite: icon.Sword, At: game.Spot{X: 1}, Learned: true},
		{ID: "guard", Name: "Guard", Sprite: icon.Shield, At: game.Spot{Y: 1}, Needs: []int{0}},
		{ID: "fireball", Name: "Fireball", Sprite: icon.Flame, At: game.Spot{X: 2, Y: 1}, Needs: []int{0}},
		{ID: "bulwark", Name: "Bulwark", Sprite: icon.Crown, At: game.Spot{Y: 2}, Needs: []int{1}},
		{ID: "meteor", Name: "Meteor", Sprite: icon.Star, At: game.Spot{X: 2, Y: 2}, Needs: []int{2}},
		{ID: "starfall", Name: "Starfall", Sprite: icon.Sparkle, At: game.Spot{X: 1, Y: 3}, Needs: []int{3, 4}},
	}
}

// skillName names the talent of an ID.
func skillName(skills []game.Skill, id string) string {
	return skills[slices.IndexFunc(skills, func(s game.Skill) bool { return s.ID == id })].Name
}

func demoSkillTree(log func(string)) {
	k := pixel.K()
	skills := ui.NewSignalFunc(talents(), nil)
	cursor, points := ui.NewSignal("slash"), ui.NewSignal(2)
	last := cursor.Peek()
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.SkillTree("Talents", skills, cursor, points, game.SkillTreeOptions{
			OnLearn: func(id string) { log("learned " + skillName(skills.Peek(), id)) },
		}).OnChange(func() {
			// Learning is an edit too; name only a moved cursor.
			if id := cursor.Peek(); id != last {
				last = id
				log(skillName(skills.Peek(), id))
			}
		})
		small("RESPEC", func() {
			skills.Set(talents())
			points.Set(2)
			log("a clean slate")
		}, func() bool { return points.Get() == 2 })
	})
}

func demoSkillButton(log func(string)) {
	k, c := pixel.K(), ui.Current()
	cast := ui.NewSignal(time.Time{})
	// The spell cools for three seconds, in tenths.
	spent := since(cast.Get, 10, 30)
	cool := func() float64 { return 1 - float64(spent())/30 }
	ui.Row().Style(style.Gap(k.D(6))).Children(func() {
		game.SkillButton("Fireball", icon.Flame, "Q", cool, func() {
			cast.Set(c.Now())
			log("fireball!")
		})
		game.SkillButton("Heal", icon.Heart, "E", 0, func() { log("you feel better") })
		game.SkillButton("Meteor", icon.Star, "R", 0, func() {}).Disabled(true)
	})
}

func demoStatusEffects(log func(string)) {
	k := pixel.K()
	effects := ui.NewSignalFunc([]game.Effect{{Sprite: icon.Bolt, Name: "Haste", Turns: 3}, {Sprite: icon.Shield, Name: "Guard", Turns: 2}, {Sprite: icon.Skull, Name: "Poison", Turns: 4, Debuff: true}}, nil)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		game.StatusEffects("Effects", effects, game.StatusEffectsOptions{})
		small("END TURN", func() {
			var left []game.Effect
			for _, ef := range effects.Peek() {
				if ef.Turns--; ef.Turns > 0 {
					left = append(left, ef)
				}
			}
			effects.Set(left)
			log(fmt.Sprintf("%d effects left", len(left)))
		}, func() bool { return len(effects.Get()) == 0 })
	})
}

func demoBossBar(log func(string)) {
	k := pixel.K()
	boss := ui.NewSignal(1000)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.BossBar("SLIME KING", boss.Get, pixel.Fixed(1000), game.BossBarOptions{Width: 220, Phases: []float64{0.66, 0.33}})
		small("ATTACK", func() {
			was := boss.Peek()
			now := max(0, was-90)
			boss.Set(now)
			log(fmt.Sprintf("hit! %d HP left", now))
			for _, mark := range []int{660, 330} {
				if was > mark && now <= mark {
					log("the Slime King wobbles angrily!")
				}
			}
			if now == 0 {
				log("victory!")
			}
		}, func() bool { return boss.Get() == 0 })
	})
}

func demoDamageNumbers(log func(string)) {
	k := pixel.K()
	dice := gameDice()
	hits := ui.NewSignalFunc([]game.Hit(nil), nil)
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		// The numbers float over a slime having a bad day.
		layout.Layers(layout.LayersOptions{}, func() {
			foe := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill))
			pixel.Paint(k, foe, func(g pixel.Canvas) {
				g.Sprite((g.W-3*slime.W)/2, g.H-3*slime.H, slime, 0, pixel.Ink, 3)
			}, nil)
		}, func() {
			game.DamageNumbers("Damage", hits, game.DamageNumbersOptions{Width: 180, Height: 60})
		})
		small("ATTACK", func() {
			h := game.Hit{Value: 5 + dice.IntN(30), X: 20 + dice.IntN(140), Y: 25 + dice.IntN(25)}
			// One hit in five is critical, for double.
			if h.Crit = dice.IntN(5) == 0; h.Crit {
				h.Value *= 2
			}
			hits.Set(append(slices.Clone(hits.Peek()), h))
			log(fmt.Sprintf("hit for %d", h.Value))
		}, nil)
	})
}

// adventures are the quest demos' quests.
func adventures(slain int) []game.Quest {
	return []game.Quest{
		{ID: "slimes", Title: "Slime trouble", Objectives: []game.Objective{{Text: "Slay slimes", Have: slain, Need: 5}, {Text: "Tell the mayor", Have: slain / 5, Need: 1}}},
		{ID: "cat", Title: "Lost cat", Objectives: []game.Objective{{Text: "Find Mittens", Have: 1, Need: 1}, {Text: "Bring her home", Need: 1}}},
		{ID: "herbs", Title: "Herb run", Objectives: []game.Objective{{Text: "Pick moonleaf", Have: 2, Need: 6}}},
	}
}

func demoQuestLog(log func(string)) {
	quests := adventures(0)
	tracked := ui.NewSignal(quests[0].ID)
	game.QuestLog("Quests", quests, tracked).OnChange(func() {
		i := slices.IndexFunc(quests, func(q game.Quest) bool { return q.ID == tracked.Peek() })
		log("tracking " + quests[i].Title)
	})
}

func demoQuestTracker(log func(string)) {
	k := pixel.K()
	slain := ui.NewSignal(0)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		game.QuestTracker(func() game.Quest { return adventures(slain.Get())[0] }, game.QuestTrackerOptions{})
		small("SLAY A SLIME", func() {
			slain.Set(slain.Peek() + 1)
			log(fmt.Sprintf("%d of 5", slain.Peek()))
		}, func() bool { return slain.Get() == 5 })
	})
}

func demoPartyFrames(log func(string)) {
	game.PartyFrames("Party", []game.Member{
		{ID: "aria", Name: "Aria", Portrait: game.Hero, HP: 34, MaxHP: 40, MP: 18, MaxMP: 20},
		{ID: "cyra", Name: "Cyra", Portrait: game.Hero, HP: 9, MaxHP: 30, MP: 31, MaxMP: 40},
		{ID: "brom", Name: "Brom", Portrait: game.Hero, MaxHP: 50, MP: 4, MaxMP: 10},
	}, game.PartyFramesOptions{})
}

func demoCharacterSheet(log func(string)) {
	game.CharacterSheet(pixel.Fixed(game.Character{Name: "Aria", Class: "Knight", Level: 7, Portrait: game.Hero,
		Stats: []game.Stat{{Name: "STR", Value: 14}, {Name: "DEX", Value: 9}, {Name: "INT", Value: 7}, {Name: "LUK", Value: 11}}}), game.CharacterSheetOptions{})
}

func demoLevelUpScreen(log func(string)) {
	attrs := ui.NewSignalFunc([]game.Attribute{{ID: "str", Name: "STR", Base: 12}, {ID: "dex", Name: "DEX", Base: 9}, {ID: "int", Name: "INT", Base: 7}, {ID: "luk", Name: "LUK", Base: 5}}, nil)
	raise := ui.NewSignal(3)
	game.LevelUpScreen("Level up", attrs, raise, game.LevelUpScreenOptions{OnDone: func() {
		next := slices.Clone(attrs.Peek())
		for i := range next {
			next[i].Base, next[i].Added = next[i].Base+next[i].Added, 0
		}
		attrs.Set(next)
		raise.Set(3)
		log("stronger! three more points, for the demo")
	}}).OnChange(func() { log(fmt.Sprintf("%d points left", raise.Peek())) })
}

func demoShop(log func(string)) {
	wares := ui.NewSignalFunc([]game.Ware{{ID: "potion", Item: data.Item{Sprite: icon.Potion, Name: "Potion"}, Price: 30, Owned: 2},
		{ID: "key", Item: data.Item{Sprite: icon.Key, Name: "Skeleton key"}, Price: 120},
		{ID: "sword", Item: data.Item{Sprite: icon.Sword, Name: "Flame sword"}, Price: 900}}, nil)
	gold := ui.NewSignal(300)
	name := func(id string) string {
		list := wares.Peek()
		return list[slices.IndexFunc(list, func(w game.Ware) bool { return w.ID == id })].Item.Name
	}
	game.Shop("Item shop", wares, gold, game.ShopOptions{
		OnBuy:  func(id string) { log("bought " + name(id)) },
		OnSell: func(id string) { log("sold " + name(id)) },
	})
}
