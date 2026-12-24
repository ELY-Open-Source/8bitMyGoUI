package project_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/project"
)

func TestPriorityIconsRiseThenBurn(t *testing.T) {
	levels := []project.Level{project.Low, project.Medium, project.High, project.Critical}
	tt := view(t, 400, 200, func() {
		ui.Row().Children(func() {
			for _, l := range levels {
				project.Priority(pixel.Fixed(l), project.PriorityOptions{})
			}
		})
	})
	// LOW lights one bar, MEDIUM two, HIGH three.
	for _, tc := range []struct {
		name string
		slot pixel.Slot
		dots int
	}{{"LOW", pixel.Good, 12}, {"MEDIUM", pixel.Warn, 33}, {"HIGH", pixel.Bad, 63}} {
		x, y, _, _ := dots(tt.Find(tc.name))
		if n := count(tt, x, y, 12, 12, tc.slot); n != tc.dots {
			t.Errorf("%s has %d dots of %v, want %d", tc.name, n, tc.slot, tc.dots)
		}
	}
	// CRITICAL is the flame: gold at its heart.
	x, y, _, _ := dots(tt.Find("CRITICAL"))
	if count(tt, x, y, 12, 12, pixel.Warn) == 0 {
		t.Fatal("CRITICAL is not on fire")
	}
	uitest.MustPanic(t, "project: unknown level 4", func() {
		view(t, 400, 200, func() { project.Priority(pixel.Fixed(project.Level(4)), project.PriorityOptions{}) })
	})
}

func TestIssueCardOpens(t *testing.T) {
	clicked := 0
	is := ui.NewSignalFunc(project.Issue{ID: "#42", Title: "Save lost", Labels: []project.Label{{Name: "BUG", Slot: pixel.Bad}}, Assignee: "Brom", Priority: project.Critical}, nil)
	tt := view(t, 400, 300, func() {
		project.IssueCard(is.Get, func() { clicked++ }, project.IssueCardOptions{})
	})
	tt.Click("#42 Save lost")
	if clicked != 1 {
		t.Fatalf("a click opened %d times", clicked)
	}
	x, y, _, h := dots(tt.Find("#42 Save lost"))
	// BUG's swatch is Bad on the labels row.
	if count(tt, x+4, y+h-24, 8, 16, pixel.Bad) == 0 {
		t.Fatal("the BUG label has no Bad swatch")
	}
	next := is.Peek()
	next.Title = "Save found"
	uitest.Set(tt, is, next)
	tt.Find("#42 Save found")
}

func TestWorkloadBarWarnsAndOverflows(t *testing.T) {
	loads := []project.Load{{ID: "a", Name: "Aria", Hours: 30}, {ID: "b", Name: "Brom", Hours: 36}, {ID: "c", Name: "Cass", Hours: 44}}
	tt := view(t, 700, 300, func() {
		project.WorkloadBar("Load", loads, project.WorkloadBarOptions{})
	})
	// Meters start past the face, the names and gaps.
	nameW := max(pixel.Measure("Aria"), pixel.Measure("Brom"), pixel.Measure("Cass"))
	for _, tc := range []struct {
		name string
		slot pixel.Slot
	}{{"Aria", pixel.Good}, {"Brom", pixel.Warn}, {"Cass", pixel.Bad}} {
		x, y, _, _ := dots(tt.Find(tc.name))
		if count(tt, x+24+nameW, y, 100, 16, tc.slot) == 0 {
			t.Errorf("%s's meter shows no %v", tc.name, tc.slot)
		}
	}
	// Six dots of meter is too few to read.
	narrow := 16 + nameW + pixel.Measure("44/40 H") + 12 + 6
	uitest.MustPanic(t, fmt.Sprintf("project: WorkloadBar Width %d leaves a 6-dot meter", narrow), func() {
		view(t, 700, 300, func() {
			project.WorkloadBar("L", loads, project.WorkloadBarOptions{Width: narrow})
		})
	})
}

func TestProjectStaysOnThePaletteWhenOff(t *testing.T) {
	builds := map[string]func() ui.Element{
		"board": func() ui.Element {
			return project.QuestBoard("X", ui.NewSignalFunc([3][]input.Option{{{ID: "a", Label: "A"}}, {{ID: "b", Label: "B"}}, {}}, nil), project.QuestBoardOptions{})
		},
		"task": func() ui.Element {
			return project.TaskItem(ui.NewSignal(project.Task{Title: "A", Assignee: "Brom"}))
		},
		"list": func() ui.Element {
			return project.TaskList("X", ui.NewSignalFunc([]project.Task{{ID: "a", Title: "A"}}, nil), project.TaskListOptions{})
		},
		"tomato": func() ui.Element { return project.Pomodoro("X", project.PomodoroOptions{}) },
		"party": func() ui.Element {
			return project.AssigneePicker("X", []input.Option{{ID: "a", Label: "Aria"}}, ui.NewSignal("a"))
		},
		"labels": func() ui.Element {
			return project.LabelPicker("X", []project.Label{{ID: "a", Name: "A", Slot: pixel.Bad}}, ui.NewSignalFunc([]string{"a"}, nil), project.LabelPickerOptions{})
		},
		"time": func() ui.Element {
			es := ui.NewSignalFunc([]project.TimeEntry{{ID: "1", Task: "A", Start: time.Unix(0, 0)}}, nil)
			return project.TimeTracker("X", "A", es, project.TimeTrackerOptions{})
		},
		"issue": func() ui.Element {
			is := project.Issue{ID: "#1", Title: "A", Assignee: "Brom"}
			return project.IssueCard(func() project.Issue { return is }, func() {}, project.IssueCardOptions{})
		},
		"checklist": func() ui.Element {
			return project.Checklist("X", []input.Option{{ID: "a", Label: "A"}}, ui.NewSignalFunc([]string{"a"}, nil), project.ChecklistOptions{})
		},
	}
	ran := 0
	for name, build := range builds {
		for _, inert := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", name, inert), func(t *testing.T) {
				ran++
				tt := uitest.Open(t, 700, 400, uitest.Options{Inert: inert}, func() { build().Disabled(!inert) })
				tt.Dots().Keep()
			})
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}
