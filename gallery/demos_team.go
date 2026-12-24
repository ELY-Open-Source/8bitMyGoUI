package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/project"
	"github.com/egoist/mygo/ui"
)

var teamEntries = []Entry{
	{429, "LabelPicker", "标签选择", "project", "Labels in slots. Toggle the ones that fit.", demoLabelPicker},
	{430, "TimeTracker", "计时记录", "project", "START, STOP, and where the hours went.", demoTimeTracker},
	{431, "Roadmap", "路线图", "project", "Lanes of work laid over the months. The dashed line is today.", demoRoadmap},
	{432, "SprintPanel", "迭代", "project", "Points done and days left. No pressure.", demoSprintPanel},
	{433, "IssueCard", "问题卡", "project", "An issue at a glance: number, title, labels, owner. Click to open.", demoIssueCard},
	{434, "Checklist", "清单", "project", "Small steps under a bar. Finish them all for a fanfare.", demoChecklist},
	{435, "WorkloadBar", "工作量", "project", "Hours per party member. Gold is busy; red is too much.", demoWorkloadBar},
}

var tags = []project.Label{
	{ID: "BUG", Name: "BUG", Slot: pixel.Bad}, {ID: "FEATURE", Name: "FEATURE", Slot: pixel.Good}, {ID: "DOCS", Name: "DOCS", Slot: pixel.Info},
	{ID: "UI", Name: "UI", Slot: pixel.Magic}, {ID: "SPEED", Name: "SPEED", Slot: pixel.Warn}, {ID: "LORE", Name: "LORE", Slot: pixel.Accent},
}

func demoLabelPicker(log func(string)) {
	on := ui.NewSignalFunc([]string{"BUG", "UI"}, nil)
	project.LabelPicker("Labels", tags, on, project.LabelPickerOptions{}).OnChange(func() { log(fmt.Sprintf("%d labels on", len(on.Peek()))) })
}

func demoTimeTracker(log func(string)) {
	now := ui.Current().Now()
	entries := ui.NewSignalFunc([]project.TimeEntry{
		{ID: "1", Task: "GRIND XP", Start: now.Add(-3 * time.Hour), Stop: now.Add(-2*time.Hour - 35*time.Minute)},
		{ID: "2", Task: "MAP THE CAVE", Start: now.Add(-90 * time.Minute), Stop: now.Add(-48 * time.Minute)},
	}, nil)
	project.TimeTracker("Time", "GRIND XP", entries, project.TimeTrackerOptions{}).OnChange(func() {
		if es := entries.Peek(); es[len(es)-1].Stop.IsZero() {
			log("started")
		} else {
			log("stopped")
		}
	})
}

func demoRoadmap(log func(string)) {
	now := ui.Current().Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
	m := func(month, day int) time.Time { return from.AddDate(0, month, day) }
	project.Roadmap("Plan", from, []project.Lane{
		{ID: "ENGINE", Name: "ENGINE", Bars: []project.Bar{{ID: "PALETTES", Title: "PALETTES", Start: m(0, 0), End: m(1, 10)}, {ID: "SPRITES", Title: "SPRITES", Start: m(1, 14), End: m(3, 0)}}},
		{ID: "GAME", Name: "GAME", Bars: []project.Bar{{ID: "LEVEL 1", Title: "LEVEL 1", Start: m(1, 0), End: m(4, 0)}}},
		{ID: "SOUND", Name: "SOUND", Bars: []project.Bar{{ID: "CHIPTUNE", Title: "CHIPTUNE", Start: m(3, 10), End: m(5, 20)}}},
	}, project.RoadmapOptions{})
}

func demoSprintPanel(log func(string)) {
	now := ui.Current().Now()
	project.SprintPanel(pixel.Fixed(project.Sprint{Name: "SPRINT 7: THE DUNGEON", Start: now.AddDate(0, 0, -9), End: now.AddDate(0, 0, 4), Done: 18, Total: 30}), project.SprintPanelOptions{})
}

func demoIssueCard(log func(string)) {
	is := project.Issue{ID: "#42", Title: "Save file vanishes after the boss", Labels: tags[:1], Assignee: "Brom", Priority: project.Critical}
	project.IssueCard(pixel.Fixed(is), func() { log("open " + is.ID) }, project.IssueCardOptions{})
}

func demoChecklist(log func(string)) {
	var items []input.Option
	for _, s := range []string{"Sharpen the sword", "Pack potions", "Tell mom", "Leave the village"} {
		items = append(items, input.Option{ID: s, Label: s})
	}
	done := ui.NewSignalFunc([]string{items[0].ID, items[1].ID}, nil)
	project.Checklist("Before the quest", items, done, project.ChecklistOptions{}).OnChange(func() {
		steps := make([]bool, len(items))
		for i, it := range items {
			steps[i] = slices.Contains(done.Peek(), it.ID)
		}
		log(fmt.Sprintf("steps %v", steps))
	})
}

func demoWorkloadBar(log func(string)) {
	project.WorkloadBar("Load", []project.Load{{ID: "Aria", Name: "Aria", Hours: 32}, {ID: "Brom", Name: "Brom", Hours: 44}, {ID: "Cass", Name: "Cass", Hours: 18}, {ID: "Dax", Name: "Dax", Hours: 39}}, project.WorkloadBarOptions{})
}
