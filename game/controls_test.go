package game_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var bag = []data.Item{{Sprite: icon.Potion, Name: "Potion", Count: 5}, {Sprite: icon.Sword, Name: "Sword"}, {Sprite: icon.Bolt, Name: "Bolt"}, {}, {Sprite: icon.Key, Name: "Key"}}

func TestHotbarKeysWheelAndClicks(t *testing.T) {
	sel, changes, used := ui.NewSignal(0), 0, -1
	off := false
	wd := &world{clk: newClock()}
	tt := view(t, 400, 100, wd, func() {
		game.Hotbar("Hotbar", bag, sel, game.HotbarOptions{OnUse: func(i int) { used = i }}).
			OnChange(func() { changes++ }).Disabled(val(&off))
	})
	// Slot i is 22 dots wide, its middle at 22i+11.
	tt.ClickAt(2*(22*2+11), 22)
	if sel.Peek() != 2 || used != 2 || changes != 1 {
		t.Fatalf("click: slot %d, used %d, %d changes", sel.Peek(), used, changes)
	}
	tt.Key(0, ui.Key5)
	tt.Key(0, ui.Key9)
	tt.Key(0, ui.KeyLeft)
	if sel.Peek() != 3 || changes != 3 {
		t.Fatalf("5, 9, Left: slot %d, %d changes", sel.Peek(), changes)
	}
	// A notch is a 16-dot line; the bar wraps.
	tt.Scroll(22, 22, 0, 32)
	tt.Scroll(22, 22, 0, 32)
	tt.Scroll(22, 22, 0, -16)
	if sel.Peek() != 0 || changes != 5 {
		t.Fatalf("two notches and a half: slot %d, %d changes", sel.Peek(), changes)
	}
	tt.Key(0, ui.KeyEnter)
	if used != 0 {
		t.Fatalf("Enter used %d", used)
	}
	keeps(t, tt.Image())
	// Set by the app, the bar repaints and reports nothing.
	before := string(tt.Image().Pix)
	sel.Set(4)
	tt.Frame()
	if string(tt.Image().Pix) == before || changes != 5 {
		t.Fatalf("an outside set: %d changes", changes)
	}
	sel.Set(0)
	off = true
	tt.Frame()
	tt.Key(0, ui.Key3)
	tt.Scroll(22, 22, 0, 32)
	if sel.Peek() != 0 {
		t.Fatalf("a disabled bar moved to %d", sel.Peek())
	}
	panics(t, "ten slots", func() {
		view(t, 400, 100, wd, func() {
			game.Hotbar("x", make([]data.Item, 10), sel, game.HotbarOptions{})
		})
	})
}

func TestInertHotbarIgnoresTheWheel(t *testing.T) {
	sel := ui.NewSignal(0)
	wd := &world{clk: newClock(), inert: true}
	tt := view(t, 400, 100, wd, func() { game.Hotbar("Hotbar", bag, sel, game.HotbarOptions{}) })
	tt.Scroll(22, 22, 0, 32)
	tt.ClickAt(2*(22*3+11), 22)
	if sel.Peek() != 0 {
		t.Fatalf("an inert bar moved to %d", sel.Peek())
	}
}

func TestEquipmentWalksTheDoll(t *testing.T) {
	gear := []data.Item{{Sprite: icon.Crown, Name: "Crown"}, {}, {Sprite: icon.Sword, Name: "Iron sword"}, {}, {}}
	sel, picked, changes := ui.NewSignal(game.Weapon), -1, 0
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.Equipment("Gear", gear, sel, game.EquipmentOptions{OnPick: func(i int) { picked = i }}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Gear")
	// The doll is centered under the widest caption.
	w := 3*26 - 4
	for _, s := range []string{"HEAD: Crown", "BODY", "WEAPON: Iron sword", "SHIELD", "RING"} {
		w = max(w, pixel.Measure(s))
	}
	left := (w - (3*26 - 4)) / 2
	click := func(x, y int) { tt.ClickAt(r.X+float32(2*(left+x*26+11)), r.Y+float32(2*(y*26+11))) }
	click(2, 1)
	if sel.Peek() != game.Shield || picked != game.Shield || changes != 1 {
		t.Fatalf("clicking the shield slot chose %d, picked %d", sel.Peek(), picked)
	}
	// Left of the doll, nothing is hit.
	tt.ClickAt(r.X+float32(2*(left-5)), r.Y+float32(2*(26+11)))
	if sel.Peek() != game.Shield {
		t.Fatalf("a click beside the doll chose %d", sel.Peek())
	}
	for _, step := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyLeft, game.Body}, {ui.KeyUp, game.Head}, {ui.KeyLeft, game.Weapon}, {ui.KeyDown, game.Ring}, {ui.KeyUp, game.Weapon}, {ui.KeyRight, game.Body}, {ui.KeyDown, game.Ring}} {
		tt.Key(0, step.key)
		if sel.Peek() != step.want {
			t.Fatalf("%v went to %d, not %d", step.key, sel.Peek(), step.want)
		}
	}
	tt.Key(0, ui.KeySpace)
	if picked != game.Ring {
		t.Fatalf("Space picked %d", picked)
	}
	keeps(t, tt.Image())
	before := string(tt.Image().Pix)
	sel.Set(game.Head)
	tt.Frame()
	if string(tt.Image().Pix) == before || !tt.HasText("Gear") {
		t.Fatal("an outside set did not repaint")
	}
	panics(t, "four slots", func() {
		view(t, 400, 200, &world{clk: newClock()}, func() {
			game.Equipment("x", gear[:4], sel, game.EquipmentOptions{})
		})
	})
}

func TestSkillTreeLearnsOpenSkillsWithPoints(t *testing.T) {
	skills := []game.Skill{
		{ID: "0", Name: "Slash", Sprite: icon.Sword, At: game.Spot{X: 1}, Learned: true},
		{ID: "1", Name: "Guard", Sprite: icon.Shield, At: game.Spot{Y: 1}, Needs: []int{0}},
		{ID: "2", Name: "Fire", Sprite: icon.Flame, At: game.Spot{X: 2, Y: 1}, Needs: []int{0}, Learned: true},
		{ID: "3", Name: "Meteor", Sprite: icon.Star, At: game.Spot{X: 2, Y: 2}, Needs: []int{2, 1}},
	}
	cur, points, learned, changes := ui.NewSignal("0"), ui.NewSignal(1), "", 0
	tree := ui.NewSignalFunc(skills, nil)
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.SkillTree("Skills", tree, cur, points, game.SkillTreeOptions{OnLearn: func(id string) { learned = id }}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Skills")
	// Nodes sit 28 dots apart under a 20-dot header.
	node := func(x, y int) { tt.ClickAt(r.X+float32(2*(x*28+10)), r.Y+float32(2*(20+y*28+10))) }
	node(1, 0)
	tt.Key(0, ui.KeyEnter)
	if points.Peek() != 1 {
		t.Fatal("a learned skill took a point")
	}
	node(2, 2)
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "3" || tree.Peek()[3].Learned || points.Peek() != 1 {
		t.Fatal("a locked skill was learned")
	}
	node(0, 1)
	if cur.Peek() != "1" || tree.Peek()[1].Learned {
		t.Fatal("the first click on a skill learned it")
	}
	node(0, 1)
	if !tree.Peek()[1].Learned || points.Peek() != 0 || learned != "1" || changes == 0 {
		t.Fatalf("the second click: learned %s, %d points", learned, points.Peek())
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if cur.Peek() != "3" || tree.Peek()[3].Learned {
		t.Fatal("Meteor was learned with no points")
	}
	before := string(tt.Image().Pix)
	points.Set(1)
	tt.Frame()
	if string(tt.Image().Pix) == before {
		t.Fatal("points set outside did not show")
	}
	tt.Key(0, ui.KeyEnter)
	if !tree.Peek()[3].Learned || points.Peek() != 0 || learned != "3" {
		t.Fatal("Meteor was not learned with a point")
	}
	keeps(t, tt.Image())
	first := ui.NewSignal("a")
	bad := func(s ...game.Skill) *ui.Signal[[]game.Skill] { return ui.NewSignalFunc(s, nil) }
	panics(t, "skills needing each other", func() {
		view(t, 400, 200, &world{clk: newClock()}, func() {
			game.SkillTree("x", bad(game.Skill{ID: "a", Name: "a", Sprite: icon.Star, Needs: []int{1}}, game.Skill{ID: "b", Name: "b", Sprite: icon.Star, At: game.Spot{X: 1}, Needs: []int{0}}), first, points, game.SkillTreeOptions{})
		})
	})
	panics(t, "a skill off the grid", func() {
		view(t, 400, 200, &world{clk: newClock()}, func() {
			game.SkillTree("x", bad(game.Skill{ID: "a", Name: "a", Sprite: icon.Star, At: game.Spot{X: -1}}), first, points, game.SkillTreeOptions{})
		})
	})
	panics(t, "a skill needing itself", func() {
		view(t, 400, 200, &world{clk: newClock()}, func() {
			game.SkillTree("x", bad(game.Skill{ID: "a", Name: "a", Sprite: icon.Star, Needs: []int{0}}), first, points, game.SkillTreeOptions{})
		})
	})
}

func TestSkillButtonFiresOnlyWhenReady(t *testing.T) {
	cool, clicks := 0.5, 0
	tt := view(t, 200, 100, &world{clk: newClock()}, func() {
		game.SkillButton("Fireball", icon.Flame, "Q", val(&cool), func() { clicks++ })
	})
	// The wipe darkens the left half for half a cooldown.
	wiped := count(t, tt.Image(), 2, 2, 9, 20, pixel.Edge)
	if err := tt.Click("Fireball"); err != nil || clicks != 0 {
		t.Fatalf("a cooling skill fired: %v", err)
	}
	cool = 0
	tt.Frame()
	if n := count(t, tt.Image(), 2, 2, 9, 20, pixel.Edge); wiped < n+50 {
		t.Fatalf("wipe dots %d, ready %d", wiped, n)
	}
	tt.Click("Fireball")
	if clicks != 1 {
		t.Fatal("a ready skill did not fire")
	}
}
