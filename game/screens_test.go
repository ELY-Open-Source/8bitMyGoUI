package game_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var quests = []game.Quest{
	{ID: "slime", Title: "Slime trouble", Objectives: []game.Objective{{Text: "Slay slimes", Have: 3, Need: 5}, {Text: "Tell the mayor", Have: 1, Need: 1}}},
	{ID: "cat", Title: "Lost cat", Objectives: []game.Objective{{Text: "Find Mittens", Have: 1, Need: 1}}},
}

func TestQuestLogTracksTheChosenQuest(t *testing.T) {
	tracked, changes := ui.NewSignal("slime"), 0
	tt := view(t, 600, 300, &world{clk: newClock()}, func() {
		game.QuestLog("Quests", quests, tracked).OnChange(func() { changes++ })
	})
	shown := func(title string) int {
		return len(slices.DeleteFunc(tt.Texts(), func(s string) bool { return s != title }))
	}
	// Rows are named after their quests; the tracker repeats one.
	if shown("Slime trouble") != 3 || shown("Lost cat") != 2 || !tt.HasText("TRACKING") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("Lost cat"); err != nil {
		t.Fatal(err)
	}
	if tracked.Peek() != "cat" || changes != 1 || shown("Lost cat") != 3 {
		t.Fatalf("clicking Lost cat tracked %s", tracked.Peek())
	}
	tracked.Set("slime")
	tt.Frame()
	if shown("Slime trouble") != 3 || changes != 1 {
		t.Fatalf("an outside set showed %q", tt.Texts())
	}
	panics(t, "an objective past its need", func() {
		view(t, 600, 300, &world{clk: newClock()}, func() {
			game.QuestTracker(fix(game.Quest{Title: "x", Objectives: []game.Objective{{Text: "y", Have: 6, Need: 5}}}), game.QuestTrackerOptions{})
		})
	})
}

func TestQuestTrackerTicksMetObjectives(t *testing.T) {
	tt := view(t, 400, 100, &world{clk: newClock()}, func() {
		game.QuestTracker(fix(quests[0]), game.QuestTrackerOptions{})
	})
	img := tt.Image()
	// Ticks are 7-dot boxes 5 dots into each 16-dot row.
	if count(t, img, 1, 16+5, 7, 7, pixel.Good) != 0 || count(t, img, 1, 32+5, 7, 7, pixel.Good) == 0 {
		t.Fatal("ticks do not follow the objectives")
	}
	keeps(t, img)
}

func TestPartyFramesGreyTheFallen(t *testing.T) {
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.PartyFrames("Party", []game.Member{{ID: "a", Name: "Aria", Portrait: game.Hero, HP: 30, MaxHP: 40, MP: 12, MaxMP: 20},
			{ID: "b", Name: "Brom", Portrait: game.Hero, MaxHP: 50, MaxMP: 10}}, game.PartyFramesOptions{})
	})
	img := tt.Image()
	aria, brom := find(t, tt, "Aria"), find(t, tt, "Brom")
	ax, ay := dots(aria)
	bx, by := dots(brom)
	// Each portrait is a 28-dot box inside a 3-dot pad.
	if count(t, img, ax+3, ay+3, 28, 28, pixel.Bad) == 0 || count(t, img, bx+3, by+3, 28, 28, pixel.Bad) != 0 || count(t, img, bx+3, by+3, 28, 28, pixel.Shade) == 0 {
		t.Fatal("the fallen member is not greyed")
	}
	keeps(t, img)
}

func TestCharacterSheetShowsWhoAndStats(t *testing.T) {
	tt := view(t, 400, 200, &world{clk: newClock(), zh: true}, func() {
		game.CharacterSheet(fix(game.Character{Name: "Aria", Class: "Knight", Level: 7, Portrait: game.Hero, Stats: []game.Stat{{Name: "STR", Value: 14}}}), game.CharacterSheetOptions{})
	})
	if !tt.HasText("Aria") || !tt.HasText("Knight  等级 7") || !tt.HasText("STR 14") {
		t.Fatalf("texts %q", tt.Texts())
	}
	keeps(t, tt.Image())
}

func TestLevelUpScreenSpendsPoints(t *testing.T) {
	attrs := ui.NewSignalFunc([]game.Attribute{{ID: "s", Name: "STR", Base: 12}, {ID: "d", Name: "DEX", Base: 9}}, nil)
	points, done, changes := ui.NewSignal(2), false, 0
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.LevelUpScreen("Level up", attrs, points, game.LevelUpScreenOptions{OnDone: func() { done = true }}).OnChange(func() { changes++ })
	})
	for _, label := range []string{"STR UP", "STR UP", "DEX UP", "DEX DOWN", "STR DOWN"} {
		tt.Click(label)
	}
	// With no points, DEX UP and DEX DOWN are off.
	if attrs.Peek()[0].Added != 1 || attrs.Peek()[1].Added != 0 || points.Peek() != 1 || changes != 3 {
		t.Fatalf("STR +%d, DEX +%d, %d points, %d changes", attrs.Peek()[0].Added, attrs.Peek()[1].Added, points.Peek(), changes)
	}
	points.Set(7)
	tt.Frame()
	if !tt.HasText("POINTS 7") || changes != 3 {
		t.Fatalf("an outside set showed %q", tt.Texts())
	}
	tt.Click("DONE")
	if !done {
		t.Fatal("DONE did not report")
	}
}

func TestShopBuysAndSellsWithinGold(t *testing.T) {
	wares := ui.NewSignalFunc([]game.Ware{{ID: "p", Item: data.Item{Sprite: icon.Potion, Name: "Potion"}, Price: 30}, {ID: "s", Item: data.Item{Sprite: icon.Shield, Name: "Shield"}, Price: 400}}, nil)
	gold, bought, sold, changes := ui.NewSignal(100), "", "", 0
	tt := view(t, 500, 200, &world{clk: newClock()}, func() {
		game.Shop("Shop", wares, gold, game.ShopOptions{OnBuy: func(id string) { bought = id }, OnSell: func(id string) { sold = id }}).
			OnChange(func() { changes++ })
	})
	tt.Click("BUY Potion")
	tt.Click("BUY Potion")
	tt.Click("SELL Potion")
	if gold.Peek() != 55 || wares.Peek()[0].Owned != 1 || bought != "p" || sold != "p" || changes != 3 {
		t.Fatalf("gold %d, owned %d", gold.Peek(), wares.Peek()[0].Owned)
	}
	tt.Click("BUY Shield")
	tt.Click("SELL Shield")
	if gold.Peek() != 55 || wares.Peek()[1].Owned != 0 {
		t.Fatal("a ware too dear, or none owned, still traded")
	}
	sx, sy := dots(find(t, tt, "Shield"))
	if count(t, tt.Image(), sx, sy, 30, 16, pixel.Faint) == 0 || count(t, tt.Image(), sx, sy, 30, 16, pixel.Ink) != 0 {
		t.Fatal("a dear ware's name is not Faint")
	}
	keeps(t, tt.Image())
	gold.Set(900)
	tt.Frame()
	if count(t, tt.Image(), sx, sy, 30, 16, pixel.Ink) == 0 || changes != 3 {
		t.Fatal("gold set outside did not show")
	}
}
