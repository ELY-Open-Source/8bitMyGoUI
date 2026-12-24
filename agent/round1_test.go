package agent_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestPromptBoxHoldsUnderAVeil(t *testing.T) {
	wd := newWorld()
	draft, cast := ui.NewSignal(""), 0
	tt := view(t, 600, 300, wd, func() {
		agent.PromptBox("Prompt", draft, func(string) { cast++ }, agent.PromptBoxOptions{})
	})
	click(tt, "Prompt")
	tt.Type("wait")
	uitest.Set(tt, tt.Inert, true)
	tt.Key(0, ui.KeyEnter)
	if cast != 0 || draft.Peek() != "wait" {
		t.Fatalf("a veiled box cast %d times, draft %q", cast, draft.Peek())
	}
}

func TestFocusedCellsKeepTheirArt(t *testing.T) {
	n := ui.NewSignal("a")
	tt := view(t, 600, 300, newWorld(), func() {
		agent.MemoryCrystals("Memory", []string{"a"}, agent.MemoryCrystalsOptions{})
		agent.ModelSelect("Models", []agent.Model{{ID: "a", Name: "A", Speed: 1, Power: 1, Cost: 1}}, n)
	})
	tt.Key(0, ui.KeyTab)
	x, y, _, _ := dots(find(tt, "Memory"))
	// The cursor lights the cell; the art shows on it.
	if !tt.Focused("Memory") || count(tt.Image(), x, y, 26, 30, pixel.Magic) == 0 || count(tt.Image(), x, y, 26, 30, pixel.Accent) == 0 {
		t.Error("the cursor hides the crystal, or is missing")
	}
	tt.Key(0, ui.KeyTab)
	x, y, _, _ = dots(find(tt, "Models"))
	if !tt.Focused("Models") || count(tt.Image(), x, y, 30, 30, pixel.Ink) == 0 || count(tt.Image(), x, y, 30, 30, pixel.Lit) < 200 {
		t.Error("the cursor hides the portrait, or is missing")
	}
}

func TestExtremesStayInside(t *testing.T) {
	no := func() {}
	long, at := strings.Repeat("W", 80), time.Unix(1, 0)
	quest := pixel.Measure("QUEST COMPLETE!")
	saves := 12 + 4 + 96 + 4 + pixel.Measure("RESTORE") + 8
	for _, tc := range []struct {
		label string
		build func()
	}{
		{long, func() {
			agent.AgentCard(fixed(agent.Agent{Name: long, Class: long, Level: 99999, Used: math.MaxInt, Window: math.MaxInt}), agent.AgentCardOptions{})
		}},
		{"CAST " + long, func() { agent.ToolCall(long, fixed(agent.Failed), agent.ToolCallOptions{Args: long}) }},
		{"Q", func() {
			agent.PlanQuest("Q", []agent.PlanStep{{Text: long, Done: true}}, agent.PlanQuestOptions{Width: quest})
		}},
		{"M", func() { agent.TokenMana("M", fixed(math.MaxInt), fixed(math.MaxInt), agent.TokenManaOptions{}) }},
		{"A", func() {
			agent.ApprovalPrompt("A", long+long, no, no, agent.ApprovalPromptOptions{Danger: fixed(true)})
		}},
		{"P", func() {
			agent.SubAgentParty("P", []agent.Member{{Name: long, Summoned: []agent.Member{{Name: long}}}}, agent.SubAgentPartyOptions{})
		}},
		{"S", func() { agent.AgentStatus("S", fixed(agent.Blocked), agent.AgentStatusOptions{}) }},
		{"D", func() {
			agent.DiffScroll("D", []agent.FileDiff{{Path: long, Added: math.MaxInt, Removed: math.MaxInt}}, agent.DiffScrollOptions{Width: 400})
		}},
		{"C", func() { agent.CostCoins("C", fixed(math.MaxInt), agent.CostCoinsOptions{}) }},
		{"V", func() {
			agent.Checkpoints("V", []agent.Checkpoint{{Name: long, At: at}}, func(string) {}, agent.CheckpointsOptions{Width: saves})
		}},
	} {
		tt := view(t, 1400, 700, newWorld(), tc.build)
		x, y, w, h := dots(find(tt, tc.label))
		if n := spill(tt.Image(), x, y, w, h); n > 0 {
			t.Errorf("%.12s spills %d dots", tc.label, n)
		}
	}
}

func TestTooNarrowPanics(t *testing.T) {
	for name, build := range map[string]func(){
		"level": func() {
			agent.AgentCard(fixed(agent.Agent{Name: "R", Class: "C", Level: math.MaxInt, Window: 1}), agent.AgentCardOptions{})
		},
		"quest": func() {
			agent.PlanQuest("Q", []agent.PlanStep{{Text: "a", Done: true}}, agent.PlanQuestOptions{Width: 64})
		},
		"saves": func() {
			agent.Checkpoints("V", []agent.Checkpoint(nil), func(string) {}, agent.CheckpointsOptions{Width: 1})
		},
	} {
		mustPanic(t, name, func() { view(t, 600, 300, newWorld(), build) })
	}
}
