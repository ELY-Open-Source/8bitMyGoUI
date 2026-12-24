package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/8bitMyGoUI/agent"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var guildEntries = []Entry{
	{459, "MemoryCrystals", "记忆水晶", "agent", "Memory slots as crystals. Lit ones hold something; the arrows peek inside.", demoMemoryCrystals},
	{460, "AgentStatus", "状态环", "agent", "A ring that says it all: sleepy, busy, stuck or done.", demoAgentStatus},
	{461, "DiffScroll", "改动卷轴", "agent", "What changed, on a scroll: each file with lines added and removed.", demoDiffScroll},
	{462, "ModelSelect", "模型选择", "agent", "Pick a model like a fighter: stats on the right, a flag on your pick.", demoModelSelect},
	{463, "PromptBox", "咒语输入", "agent", "Write the spell, then CAST. Enter casts; Shift+Enter starts a new line.", demoPromptBox},
	{464, "CostCoins", "花费", "agent", "What it cost, in coins: gold dollars, silver dimes, bronze cents.", demoCostCoins},
	{465, "Checkpoints", "存档点", "agent", "Save points along the way. RESTORE takes you back.", demoCheckpoints},
}

func demoMemoryCrystals(log func(string)) {
	memories := []string{"Prefers tabs", "Tests before commits", "Never force-push", "Coffee: black", "Hates dark patterns"}
	agent.MemoryCrystals("Memories", memories, agent.MemoryCrystalsOptions{OnPick: func(i int) {
		if i < len(memories) {
			log("recalled: " + memories[i])
			return
		}
		log(fmt.Sprintf("crystal %d is empty", i+1))
	}})
}

func demoAgentStatus(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(8))).Children(func() {
		for _, s := range []agent.Status{agent.Idle, agent.Working, agent.Blocked, agent.Done} {
			agent.AgentStatus(fmt.Sprintf("Robo %d", s+1), pixel.Fixed(s), agent.AgentStatusOptions{})
		}
	})
}

func demoDiffScroll(log func(string)) {
	agent.DiffScroll("Changes", []agent.FileDiff{
		{Path: "pixel/canvas.go", Added: 42, Removed: 7},
		{Path: "agent/agentstatus.go", Added: 88},
		{Path: "README.md", Added: 3, Removed: 1},
		{Path: "old/clever_hack.go", Removed: 120},
	}, agent.DiffScrollOptions{Width: 260})
}

func demoModelSelect(log func(string)) {
	models := []agent.Model{
		{ID: "SPRITE", Name: "SPRITE", Portrait: icon.Bolt, Speed: 5, Power: 2, Cost: 1},
		{ID: "KNIGHT", Name: "KNIGHT", Portrait: icon.Shield, Speed: 3, Power: 4, Cost: 3},
		{ID: "WIZARD", Name: "WIZARD", Portrait: icon.Sparkle, Speed: 2, Power: 5, Cost: 5},
		{ID: "BARD", Name: "BARD", Portrait: icon.Music, Speed: 4, Power: 3, Cost: 2},
	}
	chosen := ui.NewSignal("KNIGHT")
	agent.ModelSelect("Models", models, chosen).OnChange(func() { log(chosen.Peek() + " joins the party") })
}

func demoPromptBox(log func(string)) {
	prompt := ui.NewSignal("")
	// Prompts can hold secrets, so the log only counts.
	box := agent.PromptBox("Prompt", prompt, func(cast string) {
		log(fmt.Sprintf("cast %d runes", utf8.RuneCountInString(cast)))
	}, agent.PromptBoxOptions{Placeholder: "Describe the quest…"})
	box.OnChange(func() { log(fmt.Sprintf("%d runes written", utf8.RuneCountInString(prompt.Peek()))) })
}

func demoCostCoins(log func(string)) {
	k := pixel.K()
	cents := ui.NewSignal(1234)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.End)).Children(func() {
		agent.CostCoins("Spent", cents.Get, agent.CostCoinsOptions{})
		ui.Column().Style(style.Gap(k.D(4))).Children(func() {
			input.Button("RUN THE AGENT", func() {
				cents.Set(cents.Peek() + 37)
				log(fmt.Sprintf("spent $%d.%02d", cents.Peek()/100, cents.Peek()%100))
			}, input.ButtonOptions{Size: input.Small})
			input.Button("NEW MONTH", func() {
				cents.Set(0)
				log("the bill is paid")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoCheckpoints(log func(string)) {
	k, c := pixel.K(), ui.Current()
	now := c.Now()
	saves := ui.NewSignalFunc([]agent.Checkpoint{
		{ID: "1", Name: "Project start", At: now.Add(-50 * time.Hour)},
		{ID: "2", Name: "Before the refactor", At: now.Add(-3 * time.Hour)},
		{ID: "3", Name: "Tests green", At: now.Add(-5 * time.Minute)},
	}, nil)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		agent.Checkpoints("Save points", saves, func(id string) {
			i := slices.IndexFunc(saves.Peek(), func(p agent.Checkpoint) bool { return p.ID == id })
			log("restored: " + saves.Peek()[i].Name)
		}, agent.CheckpointsOptions{})
		input.Button("SAVE HERE", func() {
			n := len(saves.Peek()) + 1
			saves.Set(append(slices.Clone(saves.Peek()), agent.Checkpoint{ID: fmt.Sprint(n), Name: fmt.Sprintf("Save %d", n), At: c.Now()}))
			log("saved")
		}, input.ButtonOptions{Size: input.Small})
	})
}
