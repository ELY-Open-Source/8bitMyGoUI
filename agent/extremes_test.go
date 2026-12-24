package agent_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestBadInputPanics(t *testing.T) {
	no := func() {}
	big := pixel.MustSprite("#############\n" + "#############")
	ok := agent.Agent{Name: "R", Class: "C", Level: 1, Window: 10}
	deep := []agent.Member{{Name: "A", Summoned: []agent.Member{{Name: "B", Summoned: []agent.Member{{Name: "C"}}}}}}
	n := 0
	for name, build := range map[string]func(){
		"over window": func() { a := ok; a.Used = 11; agent.AgentCard(fixed(a), agent.AgentCardOptions{}) },
		"level 0":     func() { a := ok; a.Level = 0; agent.AgentCard(fixed(a), agent.AgentCardOptions{}) },
		"no class":    func() { a := ok; a.Class = ""; agent.AgentCard(fixed(a), agent.AgentCardOptions{}) },
		"big face":    func() { agent.AgentCard(fixed(ok), agent.AgentCardOptions{Portrait: big}) },
		"no tool":     func() { agent.ToolCall("", fixed(agent.OK), agent.ToolCallOptions{}) },
		"outcome":     func() { agent.ToolCall("t", fixed(agent.Outcome(9)), agent.ToolCallOptions{}) },
		"thin card":   func() { agent.ToolCall("t", fixed(agent.OK), agent.ToolCallOptions{Width: 40}) },
		"no steps":    func() { agent.PlanQuest("Q", []agent.PlanStep(nil), agent.PlanQuestOptions{}) },
		"blank step":  func() { agent.PlanQuest("Q", []agent.PlanStep{{}}, agent.PlanQuestOptions{}) },
		"thin quest": func() {
			agent.PlanQuest("Q", []agent.PlanStep{{Text: "a"}}, agent.PlanQuestOptions{Width: 30})
		},
		"negative mana": func() { agent.TokenMana("M", fixed(-1), fixed(10), agent.TokenManaOptions{}) },
		"no budget":     func() { agent.TokenMana("M", fixed(0), fixed(0), agent.TokenManaOptions{}) },
		"thin mana":     func() { agent.TokenMana("M", fixed(0), fixed(10), agent.TokenManaOptions{Width: 10}) },
		"no command":    func() { agent.ApprovalPrompt("A", "", no, no, agent.ApprovalPromptOptions{}) },
		"thin prompt":   func() { agent.ApprovalPrompt("A", "ls", no, no, agent.ApprovalPromptOptions{Width: 50}) },
		"no agent":      func() { agent.AgentLog("L", "", []agent.LogStep(nil), agent.AgentLogOptions{}) },
		"kind": func() {
			agent.AgentLog("L", "R", []agent.LogStep{{Kind: agent.Kind(9), Text: "x"}}, agent.AgentLogOptions{})
		},
		"blank line": func() { agent.AgentLog("L", "R", []agent.LogStep{{}}, agent.AgentLogOptions{}) },
		"nobody":     func() { agent.SubAgentParty("P", []agent.Member(nil), agent.SubAgentPartyOptions{}) },
		"nameless":   func() { agent.SubAgentParty("P", []agent.Member{{}}, agent.SubAgentPartyOptions{}) },
		"too deep":   func() { agent.SubAgentParty("P", deep, agent.SubAgentPartyOptions{Width: 80}) },
		"status":     func() { agent.AgentStatus("S", fixed(agent.Status(7)), agent.AgentStatusOptions{}) },
		"full shelf": func() {
			agent.MemoryCrystals("M", []string{"a", "b"}, agent.MemoryCrystalsOptions{Slots: 1})
		},
		"blank mem": func() { agent.MemoryCrystals("M", []string{""}, agent.MemoryCrystalsOptions{}) },
		"no files":  func() { agent.DiffScroll("D", []agent.FileDiff(nil), agent.DiffScrollOptions{}) },
		"minus lines": func() {
			agent.DiffScroll("D", []agent.FileDiff{{Path: "a", Added: -1}}, agent.DiffScrollOptions{})
		},
		"line flood": func() {
			agent.DiffScroll("D", []agent.FileDiff{{Path: "a", Added: math.MaxInt}, {Path: "b", Added: 1}}, agent.DiffScrollOptions{Width: 2000})
		},
		"thin scroll": func() {
			agent.DiffScroll("D", []agent.FileDiff{{Path: "a"}}, agent.DiffScrollOptions{Width: 60})
		},
		"chosen": func() {
			agent.ModelSelect("M", []agent.Model{{ID: "a", Name: "A", Speed: 1, Power: 1, Cost: 1}}, ui.NewSignal("b"))
		},
		"stat 6": func() {
			agent.ModelSelect("M", []agent.Model{{ID: "a", Name: "A", Speed: 6, Power: 1, Cost: 1}}, ui.NewSignal("a"))
		},
		"minus cost": func() { agent.CostCoins("C", fixed(-1), agent.CostCoinsOptions{}) },
		"undated": func() {
			agent.Checkpoints("S", []agent.Checkpoint{{Name: "A"}}, func(string) {}, agent.CheckpointsOptions{})
		},
	} {
		n++
		mustPanic(t, name, func() { view(t, 600, 300, newWorld(), build) })
	}
	if n != 32 {
		t.Fatalf("%d cases", n)
	}
}

func TestCheckpointsRefuseTwins(t *testing.T) {
	defer func() {
		if r := fmt.Sprint(recover()); !strings.Contains(r, "agent: Checkpoints") {
			t.Fatalf("twins panicked with %q", r)
		}
	}()
	at := time.Unix(1, 0)
	view(t, 600, 300, newWorld(), func() {
		agent.Checkpoints("S", []agent.Checkpoint{{Name: "A", At: at}, {Name: "A", At: at}}, func(string) {}, agent.CheckpointsOptions{})
	})
}
