package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var agentEntries = []Entry{
	{451, "AgentCard", "智能体卡", "agent", "A party card. The context window is the HP bar: the more it reads, the less it has left.", demoAgentCard},
	{452, "ToolCall", "工具调用", "agent", "Every tool call is a spell: CAST, a moment of glowing, then OK or FAILED.", demoToolCall},
	{453, "PlanQuest", "计划任务", "agent", "The plan as quest objectives. Finish them all for a fanfare.", demoPlanQuest},
	{454, "ThinkingOrb", "思考水晶球", "agent", "A crystal ball that swirls while the agent thinks.", demoThinkingOrb},
	{455, "TokenMana", "令牌魔力", "agent", "The token budget as MP. Spend it all and the well runs dry.", demoTokenMana},
	{456, "ApprovalPrompt", "授权提示", "agent", "ALLOW SPELL? The agent asks before it runs a command; risky ones come in red.", demoApprovalPrompt},
	{457, "AgentLog", "智能体日志", "agent", "The transcript as a battle log. The newest line types itself out.", demoAgentLog},
	{458, "SubAgentParty", "子智能体", "agent", "Agents summon helpers. The tree shows who summoned whom, and how each is doing.", demoSubAgentParty},
}

func demoAgentCard(log func(string)) {
	k := pixel.K()
	used := ui.NewSignal(64_000)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.AgentCard(func() agent.Agent {
			return agent.Agent{Name: "ROBO", Class: "CODER", Level: 12, Used: used.Get(), Window: 200_000}
		}, agent.AgentCardOptions{})
		agent.AgentCard(pixel.Fixed(agent.Agent{Name: "SAGE", Class: "REVIEWER", Level: 30, Used: 182_000, Window: 200_000}), agent.AgentCardOptions{})
		ui.Row().Style(style.Gap(k.D(6))).Children(func() {
			input.Button("READ A BIG FILE", func() {
				used.Set(min(200_000, used.Peek()+24_000))
				log(fmt.Sprintf("ROBO used %d tokens", used.Peek()))
			}, input.ButtonOptions{Size: input.Small})
			// Compacting is a night at the inn: HP comes back.
			input.Button("COMPACT", func() {
				used.Set(12_000)
				log("ROBO compacted its context")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoToolCall(log func(string)) {
	k, c := pixel.K(), ui.Current()
	grep, cast := ui.NewSignal(agent.OK), ui.NewSignal(time.Time{})
	now := pixel.At(func(time.Time) time.Time {
		if grep.Get() != agent.Casting {
			return time.Time{}
		}
		return cast.Peek().Add(1500 * time.Millisecond)
	})
	ui.Watch(now.Get, func(t, _ time.Time) {
		if grep.Peek() == agent.Casting && !t.Before(cast.Peek().Add(1500*time.Millisecond)) {
			grep.Set(agent.OK)
			log("grep: OK")
		}
	})
	casting := func() bool { return grep.Get() == agent.Casting }
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		agent.ToolCall("read_file", pixel.Fixed(agent.OK), agent.ToolCallOptions{Args: "pixel/canvas.go"})
		agent.ToolCall("grep", grep.Get, agent.ToolCallOptions{Args: `"TODO" in 512 files`})
		agent.ToolCall("bash", pixel.Fixed(agent.Failed), agent.ToolCallOptions{Args: "npm test: 2 tests fainted"})
		button := input.Button("CAST GREP", func() {
			cast.Set(c.Now())
			grep.Set(agent.Casting)
			log("casting grep")
		}, input.ButtonOptions{Size: input.Small}).Disabled(casting)
		pixel.Park(button, casting)
	})
}

func demoPlanQuest(log func(string)) {
	k := pixel.K()
	done := ui.NewSignal(1)
	all := []string{"Reproduce the save bug", "Write a failing test", "Fix the root cause", "Run every test", "Ship it"}
	steps := func() []agent.PlanStep {
		out := make([]agent.PlanStep, len(all))
		for i, t := range all {
			out[i] = agent.PlanStep{Text: t, Done: i < done.Get()}
		}
		return out
	}
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.PlanQuest("The Lost Save", steps, agent.PlanQuestOptions{})
		pixel.Show(func() bool { return done.Get() < len(all) }, func() {
			input.Button("COMPLETE STEP", func() {
				done.Set(done.Peek() + 1)
				log(fmt.Sprintf("objective %d done", done.Peek()))
			}, input.ButtonOptions{Size: input.Small})
		}, func() {
			input.Button("NEW QUEST", func() {
				done.Set(0)
				log("a new quest begins")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoThinkingOrb(log func(string)) {
	k := pixel.K()
	thinking := ui.NewSignal(false)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		agent.ThinkingOrb("Mind", thinking, agent.ThinkingOrbOptions{})
		label := func() string {
			if thinking.Get() {
				return "SNAP OUT OF IT"
			}
			return "PONDER"
		}
		input.Button(label, func() {
			thinking.Set(!thinking.Peek())
			log(fmt.Sprintf("thinking %v", thinking.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoTokenMana(log func(string)) {
	k := pixel.K()
	mana := ui.NewSignal(28_000)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.TokenMana("Token budget", mana.Get, pixel.Fixed(100_000), agent.TokenManaOptions{Width: 160})
		ui.Row().Style(style.Gap(k.D(6))).Children(func() {
			input.Button("CAST (12K)", func() {
				mana.Set(mana.Peek() + 12_000)
				log(fmt.Sprintf("%d tokens spent", mana.Peek()))
			}, input.ButtonOptions{Size: input.Small})
			input.Button("DRINK ETHER", func() {
				mana.Set(0)
				log("MP restored")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoApprovalPrompt(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Gap(k.D(8))).Children(func() {
		for _, cmd := range []struct {
			line   string
			danger bool
		}{{"go test ./...", false}, {"rm -rf ~/saves", true}} {
			agent.ApprovalPrompt(cmd.line, cmd.line, func() { log("allowed: " + cmd.line) }, func() { log("denied: " + cmd.line) },
				agent.ApprovalPromptOptions{Danger: pixel.Fixed(cmd.danger)})
		}
	})
}

// story is what the log demo's agent does, in turn.
var story = []agent.LogStep{
	{Kind: agent.Thought, Text: "the save file looks corrupt"}, {Kind: agent.Cast, Text: "read_file"},
	{Kind: agent.Hit, Text: "a stray byte at 0x2A"}, {Kind: agent.Cast, Text: "edit_file"},
	{Kind: agent.Miss, Text: "one test still fails"}, {Kind: agent.Cast, Text: "edit_file"},
	{Kind: agent.Hit, Text: "all 64 tests pass"}, {Kind: agent.Said, Text: "Fixed! Shall I ship it?"},
}

// told is the story's step n, under its own ID.
func told(n int) agent.LogStep {
	step := story[n%len(story)]
	step.ID = fmt.Sprint(n)
	return step
}

func demoAgentLog(log func(string)) {
	k := pixel.K()
	steps := ui.NewSignalFunc([]agent.LogStep{told(0), told(1), told(2)}, nil)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.AgentLog("Transcript", "ROBO", steps, agent.AgentLogOptions{Width: 260})
		input.Button("NEXT STEP", func() {
			step := told(len(steps.Peek()))
			steps.Set(append(slices.Clone(steps.Peek()), step))
			log(fmt.Sprintf("step %d: %s", len(steps.Peek()), step.Text))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoSubAgentParty(log func(string)) {
	k := pixel.K()
	party := ui.NewSignalFunc([]agent.Member{{Name: "LEAD", Status: agent.Working, Summoned: []agent.Member{
		{Name: "SCOUT", Status: agent.Done}, {Name: "SMITH", Status: agent.Working, Summoned: []agent.Member{{Name: "IMP", Status: agent.Blocked}}},
	}}}, nil)
	full := func() bool { return len(party.Get()[0].Summoned) == 4 }
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.SubAgentParty("Party", party, agent.SubAgentPartyOptions{})
		ui.Row().Style(style.Gap(k.D(6))).Children(func() {
			button := input.Button("SUMMON", func() {
				next := slices.Clone(party.Peek())
				name := []string{"GOLEM", "WISP"}[len(next[0].Summoned)-2]
				next[0].Summoned = append(slices.Clone(next[0].Summoned), agent.Member{Name: name, Status: agent.Working})
				party.Set(next)
				log("LEAD summons " + name)
			}, input.ButtonOptions{Size: input.Small}).Disabled(full)
			pixel.Park(button, full)
			// A turn passes: the blocked wake, the busy finish.
			input.Button("NEXT TURN", func() {
				next := slices.Clone(party.Peek())
				next[0].Summoned = advance(next[0].Summoned)
				party.Set(next)
				log("a turn passes")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

// advance is each summoned member a turn on.
func advance(ms []agent.Member) []agent.Member {
	out := slices.Clone(ms)
	for i := range out {
		switch out[i].Status {
		case agent.Blocked, agent.Idle:
			out[i].Status = agent.Working
		case agent.Working:
			out[i].Status = agent.Done
		}
		out[i].Summoned = advance(out[i].Summoned)
	}
	return out
}
