package game_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
)

func TestSpaceAfterEnterPicksTheCursor(t *testing.T) {
	gear := []data.Item{{Sprite: icon.Crown, Name: "Crown"}, {}, {Sprite: icon.Sword, Name: "Sword"}, {}, {}}
	sel, picks := ui.NewSignal(game.Head), []int{}
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.Equipment("Gear", gear, sel, game.EquipmentOptions{OnPick: func(i int) { picks = append(picks, i) }})
	})
	r := find(t, tt, "Gear")
	// The pointer rests over the doll's lower row.
	tt.Move(r.X+r.W/2, r.Y+2*(26+11))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if len(picks) != 2 || picks[0] != game.Head || picks[1] != game.Head || sel.Peek() != game.Head {
		t.Fatalf("Enter then Space picked %v, cursor %d", picks, sel.Peek())
	}
}

func TestSpaceLearnsTheCursorNotThePointer(t *testing.T) {
	skills := []game.Skill{
		{ID: "r", Name: "Root", Sprite: icon.Star},
		{ID: "s", Name: "Slash", Sprite: icon.Sword, At: game.Spot{X: 1}, Needs: []int{0}},
	}
	cur, points, learned := ui.NewSignal("r"), ui.NewSignal(2), ""
	tt := view(t, 400, 200, &world{clk: newClock()}, func() {
		game.SkillTree("Skills", ui.NewSignalFunc(skills, nil), cur, points, game.SkillTreeOptions{OnLearn: func(id string) { learned = id }})
	})
	r := find(t, tt, "Skills")
	// The pointer rests on Slash; the cursor is on Root.
	tt.Move(r.X+2*(28+10), r.Y+2*(20+10))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if learned != "r" || cur.Peek() != "r" {
		t.Fatalf("Space learned %s, cursor %s", learned, cur.Peek())
	}
}

func TestHotbarWheelAsAVeilFallsMovesNothing(t *testing.T) {
	wd, slot := &world{clk: newClock()}, ui.NewSignal(0)
	tt := view(t, 400, 200, wd, func() {
		game.Hotbar("Slots", []data.Item{{Name: "A"}, {Name: "B"}}, slot, game.HotbarOptions{})
	})
	r := find(t, tt, "Slots")
	wd.inert = true
	tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 40)
	if slot.Peek() != 0 {
		t.Fatalf("the wheel moved a veiled bar to %d", slot.Peek())
	}
	wd.inert = false
	tt.Frame()
	tt.Scroll(r.X+r.W/2, r.Y+r.H/2, 0, 40)
	if slot.Peek() != 1 {
		t.Fatalf("the wheel did not move the bar: %d", slot.Peek())
	}
}
