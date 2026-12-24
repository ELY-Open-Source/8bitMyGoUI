package agent_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var followed int

// follows sets from outside and expects the opened look.
func follows[T comparable](t *testing.T, name string, from, to T, build func(s *ui.Signal[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		followed++
		s := ui.NewSignal(from)
		wd := &world{reduce: true}
		live := view(t, 600, 300, wd, func() { build(s) })
		before := append([]byte(nil), live.Image().Pix...)
		uitest.Set(live, s, to)
		want := view(t, 600, 300, wd, func() { build(ui.NewSignal(to)) })
		if bytes.Equal(live.Image().Pix, before) || !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("set from outside, it does not show the new value")
		}
	})
}

func TestFollowedValuesShow(t *testing.T) {
	followed = 0
	no := func() {}
	at := time.Date(2026, 9, 2, 10, 0, 0, 0, time.UTC)
	follows(t, "AgentCard", agent.Agent{Name: "R", Class: "C", Level: 1, Window: 10}, agent.Agent{Name: "S", Class: "D", Level: 2, Used: 9, Window: 10},
		func(s *ui.Signal[agent.Agent]) { agent.AgentCard(s.Get, agent.AgentCardOptions{}) })
	follows(t, "ToolCall", agent.Casting, agent.OK, func(s *ui.Signal[agent.Outcome]) {
		agent.ToolCall("grep", s.Get, agent.ToolCallOptions{})
	})
	follows(t, "AgentStatus", agent.Idle, agent.Done, func(s *ui.Signal[agent.Status]) {
		agent.AgentStatus("S", s.Get, agent.AgentStatusOptions{})
	})
	follows(t, "ThinkingOrb", true, false, func(s *ui.Signal[bool]) { agent.ThinkingOrb("M", s, agent.ThinkingOrbOptions{}) })
	follows(t, "TokenMana", 1, 90, func(s *ui.Signal[int]) {
		agent.TokenMana("M", s.Get, fixed(100), agent.TokenManaOptions{})
	})
	follows(t, "CostCoins", 1, 123456, func(s *ui.Signal[int]) { agent.CostCoins("C", s.Get, agent.CostCoinsOptions{}) })
	follows(t, "ApprovalPrompt", "ls", "a command long enough to take two lines of the well, or more",
		func(s *ui.Signal[string]) { agent.ApprovalPrompt("A", s, no, no, agent.ApprovalPromptOptions{}) })
	follows(t, "ApprovalPrompt danger", false, true, func(s *ui.Signal[bool]) {
		agent.ApprovalPrompt("A", "ls", no, no, agent.ApprovalPromptOptions{Danger: s.Get})
	})
	follows(t, "PlanQuest", "a", "a longer step that wraps onto a second line of the quest", func(s *ui.Signal[string]) {
		agent.PlanQuest("Q", func() []agent.PlanStep { return []agent.PlanStep{{Text: s.Get()}} }, agent.PlanQuestOptions{})
	})
	follows(t, "AgentLog", "one", "two", func(s *ui.Signal[string]) {
		agent.AgentLog("L", "R", func() []agent.LogStep { return []agent.LogStep{{ID: "1", Text: s.Get()}} }, agent.AgentLogOptions{})
	})
	follows(t, "SubAgentParty", 1, 3, func(s *ui.Signal[int]) {
		agent.SubAgentParty("P", func() []agent.Member { return []agent.Member{{Name: "A"}, {Name: "B"}, {Name: "C"}}[:s.Get()] }, agent.SubAgentPartyOptions{})
	})
	follows(t, "DiffScroll", 1, 2, func(s *ui.Signal[int]) {
		agent.DiffScroll("D", func() []agent.FileDiff {
			return []agent.FileDiff{{Path: "a", Added: 1}, {Path: "b", Removed: 2}}[:s.Get()]
		}, agent.DiffScrollOptions{})
	})
	follows(t, "MemoryCrystals", 0, 2, func(s *ui.Signal[int]) {
		agent.MemoryCrystals("M", func() []string { return []string{"a", "b"}[:s.Get()] }, agent.MemoryCrystalsOptions{})
	})
	follows(t, "ModelSelect", 1, 5, func(s *ui.Signal[int]) {
		agent.ModelSelect("M", func() []agent.Model {
			return []agent.Model{{ID: "a", Name: "A", Speed: s.Get(), Power: 1, Cost: 1}}
		}, ui.NewSignal("a"))
	})
	follows(t, "Checkpoints", "a", "b", func(s *ui.Signal[string]) {
		agent.Checkpoints("V", func() []agent.Checkpoint { return []agent.Checkpoint{{ID: s.Get(), Name: s.Get(), At: at}} },
			func(string) {}, agent.CheckpointsOptions{})
	})
	if followed != 15 {
		t.Fatalf("%d cases", followed)
	}
}

func TestEmptiedListsAndBadLaterValues(t *testing.T) {
	// A followed list that empties is runtime data.
	full := ui.NewSignal(true)
	chosen := ui.NewSignal("a")
	of := func(n int) int {
		if full.Get() {
			return n
		}
		return 0
	}
	tt := view(t, 600, 600, newWorld(), func() {
		agent.PlanQuest("Q", func() []agent.PlanStep { return []agent.PlanStep{{Text: "a"}}[:of(1)] }, agent.PlanQuestOptions{})
		agent.SubAgentParty("P", func() []agent.Member { return []agent.Member{{Name: "A"}}[:of(1)] }, agent.SubAgentPartyOptions{})
		agent.DiffScroll("D", func() []agent.FileDiff { return []agent.FileDiff{{Path: "a"}}[:of(1)] }, agent.DiffScrollOptions{})
		agent.ModelSelect("M", func() []agent.Model {
			return []agent.Model{{ID: "a", Name: "A", Speed: 1, Power: 1, Cost: 1}}[:of(1)]
		}, chosen)
		agent.AgentLog("L", "R", func() []agent.LogStep { return []agent.LogStep{{ID: "1", Text: "x"}}[:of(1)] }, agent.AgentLogOptions{})
	})
	uitest.Set(tt, full, false)
	uitest.Set(tt, full, true)
	mustPanic(t, "a later wrong choice", func() { uitest.Set(tt, chosen, "gone") })
	out := ui.NewSignal(agent.OK)
	card := view(t, 600, 100, newWorld(), func() { agent.ToolCall("grep", out.Get, agent.ToolCallOptions{}) })
	uitest.MustPanic(t, `agent: ToolCall "grep" with outcome 9`, func() { uitest.Set(card, out, agent.Outcome(9)) })
}

func TestTypedLineLandsWhole(t *testing.T) {
	steps := ui.NewSignal(1)
	all := []agent.LogStep{{ID: "1", Text: "a"}, {ID: "2", Text: "a much longer thought that takes a while to type out"}}
	tt := view(t, 600, 300, newWorld(), func() {
		agent.AgentLog("L", "R", func() []agent.LogStep { return all[:steps.Get()] }, agent.AgentLogOptions{})
	})
	uitest.Set(tt, steps, 2)
	tt.Advance(5 * time.Second)
	tt.Advance(time.Second)
	want := view(t, 600, 300, newWorld(), func() { agent.AgentLog("L", "R", all, agent.AgentLogOptions{}) })
	x, y, w, h := dots(find(want, "L"))
	// The scroll bar is left out.
	if count(tt.Image(), x, y, w-10, h, pixel.Ink)+count(tt.Image(), x, y, w-10, h, pixel.Faint) !=
		count(want.Image(), x, y, w-10, h, pixel.Ink)+count(want.Image(), x, y, w-10, h, pixel.Faint) {
		t.Error("typed out, the log differs from one opened whole")
	}
	if _, due := tt.NextTimer(); due || tt.FrameRequested() {
		t.Error("typed out, it still asks for frames")
	}
}
