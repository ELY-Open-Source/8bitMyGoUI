package game_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/game"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPressStartBlinksAndReports(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := &world{clk: newClock(), reduce: reduce}
		pressed := 0
		tt := view(t, 300, 60, wd, func() { game.PressStart(func() { pressed++ }) })
		var ink []int
		for range 2 {
			ink = append(ink, count(t, tt.Image(), 0, 0, 100, 20, pixel.Ink))
			wd.clk.t = wd.clk.t.Add(500 * time.Millisecond)
			tt.Frame()
		}
		if blinked := (ink[0] == 0) != (ink[1] == 0); blinked == reduce {
			t.Fatalf("reduced %v: PRESS START showed %v", reduce, ink)
		}
		tt.Click("PRESS START")
		tt.Key(0, ui.KeyEnter)
		if pressed != 2 {
			t.Fatalf("a click and Enter pressed %d times", pressed)
		}
	}
}

func TestTitleScreenStartsThenChooses(t *testing.T) {
	started, chosen, changes := ui.NewSignal(false), -1, 0
	tt := view(t, 600, 300, &world{clk: newClock()}, func() {
		game.TitleScreen("SLIME QUEST", started, func(i int) { chosen = i }, game.TitleScreenOptions{}).
			OnChange(func() { changes++ })
	})
	started.Set(true)
	tt.Frame()
	if tt.HasText("PRESS START") || changes != 0 {
		t.Fatalf("an outside start left %q, %d changes", tt.Texts(), changes)
	}
	started.Set(false)
	tt.Frame()
	tt.Click("PRESS START")
	if !started.Peek() || changes != 1 || tt.HasText("PRESS START") {
		t.Fatalf("PRESS START left %q", tt.Texts())
	}
	// The menu takes focus; no save turns CONTINUE off.
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != -1 {
		t.Fatalf("CONTINUE with no save chose %d", chosen)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if chosen != 2 {
		t.Fatalf("OPTIONS chose %d", chosen)
	}
	tt.Key(0, ui.KeyEscape)
	if started.Peek() || changes != 2 || !tt.HasText("PRESS START") {
		t.Fatal("Escape did not go back to PRESS START")
	}
	keeps(t, tt.Image())
	// Shown first thing, the menu still takes the keys.
	again, picked := ui.NewSignal(true), -1
	tt = view(t, 600, 300, &world{clk: newClock()}, func() {
		game.TitleScreen("SLIME QUEST", again, func(i int) { picked = i }, game.TitleScreenOptions{})
	})
	tt.Key(0, ui.KeyEnter)
	if picked != 0 {
		t.Fatalf("Enter on a fresh menu chose %d", picked)
	}
}

func TestSaveSlotsChooseByClickAndKeys(t *testing.T) {
	saves := []game.Save{{ID: "1", Place: "Woods", Played: 90 * time.Minute, Portrait: game.Hero}, {ID: "2"}, {ID: "3", Place: "Castle", Played: time.Minute}}
	sel, chosen, changes := ui.NewSignal("1"), "", 0
	tt := view(t, 400, 300, &world{clk: newClock()}, func() {
		game.SaveSlots("Saves", saves, sel, game.SaveSlotsOptions{OnChoose: func(id string) { chosen = id }}).OnChange(func() { changes++ })
	})
	r := find(t, tt, "Saves")
	// Cards are 32 dots tall with a 3-dot gap.
	tt.ClickAt(r.X+40, r.Y+float32(2*(2*35+10)))
	if sel.Peek() != "3" || chosen != "3" || changes != 1 {
		t.Fatalf("clicking card 3 chose %s, %s", sel.Peek(), chosen)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyEnter)
	if chosen != "2" {
		t.Fatalf("Up, Enter chose %s", chosen)
	}
	before := string(tt.Image().Pix)
	sel.Set("1")
	tt.Frame()
	if string(tt.Image().Pix) == before || changes != 2 {
		t.Fatal("an outside set did not move the lit card")
	}
	keeps(t, tt.Image())
	// A long place name stays on its card.
	long := []game.Save{{ID: "l", Place: "The Very Long Forest of Many Wobbly Slimes", Played: time.Hour, Portrait: game.Hero}}
	first := ui.NewSignal("l")
	tt = view(t, 500, 100, &world{clk: newClock()}, func() {
		game.SaveSlots("Long", long, first, game.SaveSlotsOptions{})
	})
	if n := count(t, tt.Image(), 180, 0, 70, 40, pixel.Ink); n != 0 {
		t.Fatalf("%d place dots past the card", n)
	}
	panics(t, "an empty save with play time", func() {
		view(t, 400, 300, &world{clk: newClock()}, func() {
			game.SaveSlots("x", []game.Save{{ID: "l", Played: time.Hour}}, first, game.SaveSlotsOptions{})
		})
	})
}

func TestOptionsMenuStepsAndClamps(t *testing.T) {
	speed, bgm, row, changes := ui.NewSignal(0), ui.NewSignal(9), ui.NewSignal("speed"), 0
	tt := view(t, 500, 100, &world{clk: newClock()}, func() {
		game.OptionsMenu("Options", []game.Setting{{ID: "speed", Name: "TEXT SPEED", Choices: []string{"SLOW", "FAST"}, Value: speed}, {ID: "bgm", Name: "BGM", Max: 10, Value: bgm}}, row).
			OnChange(func() { changes++ })
	})
	// The focusing click lands on the second row.
	tt.Click("Options")
	for _, k := range []ui.Key{ui.KeyUp, ui.KeyLeft, ui.KeyRight, ui.KeyRight, ui.KeyDown, ui.KeyRight, ui.KeyRight, ui.KeyDown, ui.KeyLeft} {
		tt.Key(0, k)
	}
	// SLOW stays, one step to FAST, BGM tops at 10.
	if speed.Peek() != 1 || bgm.Peek() != 9 || row.Peek() != "bgm" || changes != 6 {
		t.Fatalf("speed %d, bgm %d, row %s, %d changes", speed.Peek(), bgm.Peek(), row.Peek(), changes)
	}
	before := string(tt.Image().Pix)
	bgm.Set(2)
	tt.Frame()
	if string(tt.Image().Pix) == before || changes != 6 {
		t.Fatal("an outside set did not show")
	}
	keeps(t, tt.Image())
	panics(t, "a setting with both kinds", func() {
		view(t, 500, 100, &world{clk: newClock()}, func() {
			game.OptionsMenu("x", []game.Setting{{ID: "x", Name: "x", Choices: []string{"A"}, Max: 3, Value: speed}}, ui.NewSignal("x"))
		})
	})
}

func TestOptionsMenuKeysDoNotReplayClicks(t *testing.T) {
	level, row := ui.NewSignal(5), ui.NewSignal("bgm")
	tt := view(t, 500, 100, &world{clk: newClock()}, func() {
		game.OptionsMenu("Options", []game.Setting{{ID: "bgm", Name: "BGM", Max: 10, Value: level}}, row)
	})
	r := find(t, tt, "Options")
	// ▶ follows the hand, name, ◀ and ten blocks.
	bx := pixel.Hand.W + 4 + pixel.Measure("BGM") + 10 + pixel.Measure("◀") + 3 + 40 + 3
	tt.ClickAt(r.X+float32(2*(bx+2)), r.Y+16)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if level.Peek() != 6 {
		t.Fatalf("a click on ▶, Enter and Space left BGM at %d", level.Peek())
	}
}

func TestGameOverDithersInAndAnswers(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := &world{clk: newClock(), reduce: reduce}
		quit := false
		tt := view(t, 600, 300, wd, func() {
			game.GameOver(func() {}, func() { quit = true })
		})
		r := find(t, tt, "GAME OVER")
		x, y := dots(r)
		first := count(t, tt.Image(), x, y, int(r.W)/2, int(r.H)/2, pixel.Bad)
		wd.clk.t = wd.clk.t.Add(3 * time.Second)
		tt.Frame()
		full := count(t, tt.Image(), x, y, int(r.W)/2, int(r.H)/2, pixel.Bad)
		if full == 0 || (first == full) != reduce {
			t.Fatalf("reduced %v: GAME OVER drew %d dots, then %d", reduce, first, full)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if !quit {
			t.Fatalf("reduced %v: Down, Enter did not quit", reduce)
		}
	}
}

func TestCreditsRollOnceAndAgainOnCue(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := &world{clk: newClock(), reduce: reduce}
		cue, done := 0, 0
		tt := view(t, 400, 400, wd, func() {
			game.Credits("Credits", []game.Credit{{Heading: "DIRECTOR", Names: []string{"Aria"}}, {Heading: "CAST", Names: []string{"A", "B", "C", "D", "E", "F"}}}, game.CreditsOptions{Cue: val(&cue), OnDone: func() { done++ }})
		})
		// Rolling, it starts empty; reduced, it shows all ten lines.
		if lit := count(t, tt.Image(), 0, 0, 160, 96, pixel.Warn) > 0; lit != reduce || (done == 1) != reduce {
			t.Fatalf("reduced %v: first frame lit %v, done %d", reduce, lit, done)
		}
		if h := find(t, tt, "Credits").H; (h == 2*160) != reduce {
			t.Fatalf("reduced %v: the window is %v px tall", reduce, h)
		}
		for range 3 {
			wd.clk.t = wd.clk.t.Add(5 * time.Second)
			tt.Frame()
		}
		if done != 1 || count(t, tt.Image(), 0, 0, 160, 96, pixel.Ink) == 0 {
			t.Fatalf("reduced %v: done %d times; the last name not resting", reduce, done)
		}
		cue = 1
		tt.Frame()
		for range 3 {
			wd.clk.t = wd.clk.t.Add(5 * time.Second)
			tt.Frame()
		}
		if done != 2 {
			t.Fatalf("reduced %v: a new cue rolled %d times in all", reduce, done)
		}
		// An old cue mid-roll rolls anew; reduced, both end.
		cue = 2
		tt.Frame()
		cue = 1
		tt.Frame()
		for range 3 {
			wd.clk.t = wd.clk.t.Add(5 * time.Second)
			tt.Frame()
		}
		if want := map[bool]int{false: 3, true: 4}[reduce]; done != want {
			t.Fatalf("reduced %v: going back to cue 1 rolled %d times in all", reduce, done)
		}
	}
}

func TestEndingCardDithersIn(t *testing.T) {
	wd := &world{clk: newClock()}
	tt := view(t, 400, 200, wd, func() { game.EndingCard(game.EndingCardOptions{}) })
	first := count(t, tt.Image(), 0, 0, 200, 80, pixel.Back)
	wd.clk.t = wd.clk.t.Add(time.Second)
	tt.Frame()
	half := count(t, tt.Image(), 0, 0, 200, 80, pixel.Back)
	wd.clk.t = wd.clk.t.Add(2 * time.Second)
	tt.Frame()
	if full := count(t, tt.Image(), 0, 0, 200, 80, pixel.Back); !(first < half && half < full) {
		t.Fatalf("THE END dots %d, %d, %d", first, half, full)
	}
}

func TestEndingCardRefusesNoRoom(t *testing.T) {
	panics(t, "a card narrower than THE END", func() {
		view(t, 400, 200, &world{clk: newClock()}, func() { game.EndingCard(game.EndingCardOptions{Width: 40}) })
	})
}

func TestLoadingTipsTurnEveryFourSeconds(t *testing.T) {
	wd := &world{clk: newClock()}
	tt := view(t, 500, 100, wd, func() {
		game.LoadingTips([]string{"Tip one.", "Tip two."}, 0.5, game.LoadingTipsOptions{})
	})
	a := tt.HasText("TIP: Tip one.") || tt.HasText("TIP: Tip two.")
	before := tt.HasText("TIP: Tip one.")
	wd.clk.t = wd.clk.t.Add(4 * time.Second)
	tt.Frame()
	if !a || tt.HasText("TIP: Tip one.") == before {
		t.Fatalf("tips did not turn: %q", tt.Texts())
	}
}

func TestInteractPromptBobsOnceASecond(t *testing.T) {
	wd := &world{clk: newClock()}
	tt := view(t, 300, 200, wd, func() {
		var target ui.Element
		ui.Column().Style(style.Padding(60)).Children(func() { target = ui.Box().Style(style.Width(20), style.Height(20)) })
		game.InteractPrompt(target, "OPEN", game.InteractPromptOptions{})
	})
	start := wd.clk.t
	var ys []float32
	for _, at := range []time.Duration{100, 350, 600} {
		wd.clk.t = start.Add(at * time.Millisecond)
		tt.Frame()
		// The bottom edge bobs; the top may sit clipped.
		r := find(t, tt, "A OPEN")
		ys = append(ys, r.Y+r.H)
	}
	if ys[0] != ys[1] || ys[1] == ys[2] {
		t.Fatalf("the prompt sat at %v at .1, .35 and .6 s", ys)
	}
}

func TestHealthBarTrailStepsAtFifteen(t *testing.T) {
	wd, hp := &world{clk: newClock()}, 100
	tt := view(t, 300, 100, wd, func() { game.HealthBar("HP", val(&hp), fix(100), game.HealthBarOptions{}) })
	hp = 50
	tt.Frame()
	wd.clk.t = wd.clk.t.Add(350 * time.Millisecond)
	// Frames each 10 ms show two steps at most.
	seen := map[string]bool{}
	// Frames are 16 ms apart: four span 64 ms.
	for range 4 {
		tt.Frame()
		seen[string(tt.Image().Pix)] = true
	}
	if len(seen) > 2 {
		t.Fatalf("the trail drew %d pictures in 60 ms", len(seen))
	}
}

func TestDamageNumbersRiseInWholeFrames(t *testing.T) {
	wd := &world{clk: newClock()}
	hits := hitsOf([]game.Hit{{Value: 999, X: 60, Y: 60}})
	tt := view(t, 300, 200, wd, func() { game.DamageNumbers("Damage", hits, game.DamageNumbersOptions{}) })
	wd.clk.t = wd.clk.t.Add(500 * time.Millisecond)
	tt.Frame()
	seen := map[string]bool{}
	for range 4 {
		seen[string(tt.Image().Pix)] = true
		tt.Frame()
	}
	if len(seen) > 2 {
		t.Fatalf("%d pictures in 60 ms", len(seen))
	}
}
