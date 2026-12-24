package gallery

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/project"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var projectEntries = []Entry{
	{421, "QuestBoard", "任务板", "project", "Quests in three columns. Drag a card across, or hold Alt with the arrows.", demoQuestBoard},
	{422, "TaskItem", "任务项", "project", "A box to tick, a title, how urgent, and who.", demoTaskItem},
	{423, "TaskList", "任务列表", "project", "Tasks with OPEN, DONE and URGENT chips to narrow them down.", demoTaskList},
	{424, "Milestones", "里程碑", "project", "Flags along the road. The little hero stands at today.", demoMilestones},
	{425, "Burndown", "冲刺进度", "project", "The straight line is the plan. The other one is what happened.", demoBurndown},
	{426, "Pomodoro", "番茄钟", "project", "Twenty-five minutes of work, five of rest. The tomato naps on the break.", demoPomodoro},
	{427, "Priority", "优先级", "project", "LOW, MEDIUM, HIGH and, for the worst, CRITICAL: it is on fire.", demoPriority},
	{428, "AssigneePicker", "指派", "project", "The party lines up. Pick who takes the quest, or nobody.", demoAssigneePicker},
}

func demoQuestBoard(log func(string)) {
	quests := func(titles ...string) []input.Option {
		var out []input.Option
		for _, t := range titles {
			out = append(out, input.Option{ID: t, Label: t})
		}
		return out
	}
	board := ui.NewSignalFunc([3][]input.Option{quests("SLAY DRAGON", "FIND THE KEY", "SAVE VILLAGE"), quests("GRIND XP"), quests("TALK TO OLD MAN")}, nil)
	project.QuestBoard("Quests", board, project.QuestBoardOptions{}).OnChange(func() {
		b := board.Peek()
		log(fmt.Sprintf("moved: %d to do, %d doing, %d done", len(b[0]), len(b[1]), len(b[2])))
	})
}

func demoTaskItem(log func(string)) {
	task := ui.NewSignal(project.Task{ID: "save", Title: "Fix the save bug", Priority: project.High, Assignee: "Brom"})
	project.TaskItem(task).OnChange(func() { log(fmt.Sprintf("done: %v", task.Peek().Done)) })
}

func demoTaskList(log func(string)) {
	tasks := ui.NewSignalFunc([]project.Task{
		{ID: "slime", Title: "Feed the slime", Priority: project.Low, Assignee: "Aria"},
		{ID: "save", Title: "Fix the save bug", Priority: project.High, Assignee: "Brom", Done: true},
		{ID: "ship", Title: "Ship it", Priority: project.Critical},
		{ID: "map", Title: "Draw the map", Priority: project.Medium, Assignee: "Cass"},
	}, nil)
	changes := 0
	project.TaskList("Tasks", tasks, project.TaskListOptions{}).OnChange(func() {
		changes++
		log(fmt.Sprintf("change %d", changes))
	})
}

func demoMilestones(log func(string)) {
	now := ui.Current().Now()
	d := func(days int) time.Time { return now.AddDate(0, 0, days) }
	project.Milestones("Road", []project.Milestone{
		{ID: "ALPHA", Title: "ALPHA", Date: d(-40), Done: true}, {ID: "BETA", Title: "BETA", Date: d(-12), Done: true},
		{ID: "DEMO", Title: "DEMO", Date: d(9)}, {ID: "LAUNCH", Title: "LAUNCH", Date: d(30)}, {ID: "DLC", Title: "DLC", Date: d(60)},
	}, project.MilestonesOptions{})
}

func demoBurndown(log func(string)) {
	project.Burndown("Sprint 7", 40, 10, []float64{40, 37, 35, 30, 28, 22}, project.BurndownOptions{})
}

func demoPomodoro(log func(string)) {
	project.Pomodoro("Tomato", project.PomodoroOptions{OnRang: func() { log("ring") }}).OnChange(func() { log("button") })
}

func demoPriority(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		for _, l := range []project.Level{project.Low, project.Medium, project.High, project.Critical} {
			ui.Row().Style(style.Gap(k.D(6)), style.Align(style.Center)).Children(func() {
				project.Priority(pixel.Fixed(l), project.PriorityOptions{Scale: 2})
				pixel.Text(k.Msg([]string{"low", "medium", "high", "critical"}[l]), pixel.TextOptions{})
			})
		}
	})
}

func demoAssigneePicker(log func(string)) {
	var members []input.Option
	for _, name := range party[:4] {
		members = append(members, input.Option{ID: name, Label: name})
	}
	assignee := ui.NewSignal("")
	project.AssigneePicker("Party", members, assignee).OnChange(func() {
		who := assignee.Peek()
		if who == "" {
			who = "nobody"
		}
		log("assigned to " + who)
	})
}
