package agent_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestApprovalPromptAnswersAndKeepsTheCommandSecret(t *testing.T) {
	allowed, denied, off := 0, 0, ui.NewSignal(false)
	cmd := "curl -H 'Authorization: Bearer SECRET' https://example.com/deploy && rm -rf build/cache/old/artifacts"
	tt := view(t, 600, 300, newWorld(), func() {
		agent.ApprovalPrompt("Approval", cmd, func() { allowed++ }, func() { denied++ },
			agent.ApprovalPromptOptions{Danger: fixed(true)}).Disabled(off)
	})
	log := logged(func() {
		click(tt, "YES")
		click(tt, "NO")
	})
	if allowed != 1 || denied != 1 || !strings.Contains(log, "allowed=true") || strings.Contains(log, "SECRET") {
		t.Fatalf("allowed %d, denied %d, log:\n%s", allowed, denied, log)
	}
	// The whole command reads out; Danger inks it Bad.
	x, y, w, h := dots(find(tt, cmd))
	if count(tt.Image(), x, y, w, h, pixel.Bad) == 0 || h != 3*16+6 {
		t.Fatalf("the command well is %d dots high, or not Bad", h)
	}
	uitest.Set(tt, off, true)
	click(tt, "YES")
	if allowed != 1 {
		t.Fatal("a disabled prompt took a YES")
	}
}

func TestAgentLogTypesTheNewestStep(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		wd := newWorld()
		wd.reduce = reduce
		steps := ui.NewSignalFunc([]agent.LogStep{{ID: "1", Kind: agent.Cast, Text: "read_file"}}, slices.Equal[[]agent.LogStep])
		tt := view(t, 600, 300, wd, func() { agent.AgentLog("Log", "ROBO", steps, agent.AgentLogOptions{}) })
		ink := func(label string, s pixel.Slot) int {
			x, y, w, h := dots(find(tt, label))
			return count(tt.Image(), x, y, w, h, s)
		}
		// Opened, the log shows whole: nothing types.
		if ink("ROBO casts read_file!", pixel.Info) < 20 {
			t.Fatal("the first line is not shown whole")
		}
		uitest.Set(tt, steps, append(slices.Clone(steps.Peek()), agent.LogStep{ID: "2", Kind: agent.Hit, Text: "3 files found"}))
		first := ink("A hit! 3 files found", pixel.Good)
		tt.Advance(time.Second)
		full := ink("A hit! 3 files found", pixel.Good)
		if full == 0 || reduce != (first == full) {
			t.Errorf("reduce %v: %d dots typed at once, %d after a second", reduce, first, full)
		}
	}
}

func TestMemoryCrystalsBrowseAndPick(t *testing.T) {
	memories := []string{"Prefers tabs", "Ships on Fridays"}
	picked, off := -1, ui.NewSignal(false)
	tt := view(t, 400, 200, newWorld(), func() {
		agent.MemoryCrystals("Memory", memories, agent.MemoryCrystalsOptions{Slots: 4, OnPick: func(i int) { picked = i }}).Disabled(off)
	})
	x, y, _, _ := dots(find(tt, "Memory"))
	img := tt.Image()
	for i := range 4 {
		if held := count(img, x+i*26, y, 26, 30, pixel.Magic) > 0; held != (i < 2) {
			t.Errorf("crystal %d lit is %v", i, held)
		}
	}
	// A click picks the crystal under it; so does Enter.
	click(tt, "Memory")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if picked != 2 {
		t.Fatalf("the click picked %d", picked)
	}
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Fatalf("Home, Right, Enter picked %d", picked)
	}
	uitest.Set(tt, off, true)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Fatalf("a disabled shelf picked %d", picked)
	}
}

func TestModelSelectPicksLikeAFighter(t *testing.T) {
	models := []agent.Model{{ID: "swift", Name: "SWIFT", Speed: 5, Power: 2, Cost: 1}, {ID: "titan", Name: "TITAN", Speed: 2, Power: 5, Cost: 5}, {ID: "sage", Name: "SAGE", Speed: 3, Power: 4, Cost: 3}}
	chosen, changed, off := ui.NewSignal("swift"), 0, ui.NewSignal(false)
	tt := view(t, 600, 300, newWorld(), func() {
		agent.ModelSelect("Models", models, chosen).Disabled(off).OnChange(func() { changed++ })
	})
	click(tt, "Models")
	if chosen.Peek() != "titan" || changed != 1 {
		t.Fatalf("the click chose %s, %d changes", chosen.Peek(), changed)
	}
	tt.Key(0, ui.KeyRight)
	x, y, w, _ := dots(find(tt, "Models"))
	img := tt.Image()
	// The panel shows SAGE, under the cursor: three SPD pips.
	for j := range 5 {
		if want := j < 3; (at(img, x+w+8+50+j*12+1, y+46+6) == pixel.Info) != want {
			t.Errorf("SPD pip %d lit is not %v", j, want)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if chosen.Peek() != "sage" || changed != 2 || at(tt.Image(), x+60+3, y+3) != pixel.Accent {
		t.Fatalf("Right and Enter chose %s, %d changes, or no Accent corner", chosen.Peek(), changed)
	}
	// The app's choice moves the mark, unedited.
	uitest.Set(tt, chosen, "swift")
	if at(tt.Image(), x+3, y+3) != pixel.Accent || at(tt.Image(), x+60+3, y+3) == pixel.Accent || changed != 2 {
		t.Fatalf("set from outside, the mark did not follow, or %d changes", changed)
	}
	uitest.Set(tt, chosen, "sage")
	uitest.Set(tt, off, true)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if chosen.Peek() != "sage" {
		t.Fatalf("a disabled select chose %s", chosen.Peek())
	}
}

func TestPromptBoxCastsOnEnterOrCast(t *testing.T) {
	draft, cast, edits := ui.NewSignal(""), []string{}, 0
	tt := view(t, 600, 300, newWorld(), func() {
		agent.PromptBox("Prompt", draft, func(p string) { cast = append(cast, p) }, agent.PromptBoxOptions{}).OnChange(func() { edits++ })
	})
	click(tt, "CAST")
	click(tt, "Prompt")
	log := logged(func() {
		tt.Type("fix")
		tt.Key(ui.Shift, ui.KeyEnter)
		tt.Type("it")
		tt.Key(0, ui.KeyEnter)
	})
	if len(cast) != 1 || cast[0] != "fix\nit" || draft.Peek() != "" {
		t.Fatalf("cast %q, draft %q", cast, draft.Peek())
	}
	if !strings.Contains(log, "runes=6") || strings.Contains(log, "fix") {
		t.Fatalf("the log should count, not quote:\n%s", log)
	}
	// Two texts, a line break and the clearing are edits.
	if edits != 4 {
		t.Fatalf("%d edits, want 4", edits)
	}
	tt.Type("ship")
	click(tt, "CAST")
	if len(cast) != 2 || cast[1] != "ship" || draft.Peek() != "" {
		t.Fatalf("cast %q, draft %q", cast, draft.Peek())
	}
	// The app's text shows and casts, unedited.
	was, blank := edits, append([]byte(nil), tt.Image().Pix...)
	uitest.Set(tt, draft, "from the app")
	if edits != was || bytes.Equal(blank, tt.Image().Pix) {
		t.Fatalf("set from outside: %d edits, or no new look", edits-was)
	}
	click(tt, "CAST")
	if len(cast) != 3 || cast[2] != "from the app" || edits != was+1 {
		t.Fatalf("cast %q, %d edits", cast, edits-was)
	}
}

func TestCheckpointsRestoreByName(t *testing.T) {
	wd := newWorld()
	now := uitest.Start
	points := ui.NewSignalFunc([]agent.Checkpoint{{ID: "a", Name: "Before refactor", At: now.Add(-2 * time.Hour)}, {ID: "b", Name: "Tests green", At: now.Add(-5 * time.Minute)}}, slices.Equal[[]agent.Checkpoint])
	restored, off := "", ui.NewSignal(false)
	tt := view(t, 600, 300, wd, func() {
		agent.Checkpoints("Saves", points, func(id string) { restored = id }, agent.CheckpointsOptions{}).Disabled(off)
	})
	find(tt, "5 MIN AGO")
	click(tt, "RESTORE Tests green")
	if restored != "b" {
		t.Fatalf("restored %q", restored)
	}
	// Rows are keyed: losing the first keeps the focus put.
	uitest.Set(tt, points, points.Peek()[1:])
	if !tt.Focused("RESTORE Tests green") {
		t.Fatal("the focus left with the removed row")
	}
	restored = ""
	uitest.Set(tt, off, true)
	click(tt, "RESTORE Tests green")
	if restored != "" {
		t.Fatal("a disabled list restored")
	}
	uitest.Set(tt, points, nil)
	find(tt, "NO ITEMS")
}
