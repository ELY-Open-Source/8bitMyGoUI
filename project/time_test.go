package project_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/project"
)

func TestPomodoroWorksRestsAndBanks(t *testing.T) {
	changed, rang := 0, 0
	tt := view(t, 500, 200, func() {
		project.Pomodoro("Tomato", project.PomodoroOptions{Work: time.Minute, Rest: 30 * time.Second, OnRang: func() { rang++ }}).
			OnChange(func() { changed++ })
	})
	tt.Click("START")
	tt.Advance(20 * time.Second)
	tt.Click("PAUSE")
	// Paused, the time holds; started again, it runs on.
	tt.Advance(time.Hour)
	if !tt.HasText("00:40") || changed != 2 {
		t.Fatalf("paused at 20 s: texts %q, changed %d", tt.Texts(), changed)
	}
	x, y, _, _ := dots(tt.Find("FOCUS"))
	awake := badge(tt, x, y, 32)
	tt.Click("START")
	tt.Advance(40 * time.Second)
	tt.Frame()
	if rang != 1 || !tt.HasText("00:30") {
		t.Fatalf("work ran out: rang %d, texts %q", rang, tt.Texts())
	}
	// At rest the tomato shuts its eyes.
	if x, y, _, _ = dots(tt.Find("REST")); badge(tt, x, y, 32) == awake {
		t.Fatal("the tomato looks the same at rest")
	}
	tt.Click("RESET")
	if !tt.HasText("01:00") || changed != 4 {
		t.Fatalf("RESET: texts %q, changed %d", tt.Texts(), changed)
	}
	tt.Find("FOCUS")
}

func TestTimeTrackerStartsStopsAndTotals(t *testing.T) {
	now, changed := uitest.Start, 0
	entries := ui.NewSignalFunc([]project.TimeEntry{{ID: "1", Task: "MAP", Start: now.Add(-time.Hour), Stop: now.Add(-30 * time.Minute)}}, nil)
	tt := view(t, 600, 300, func() {
		project.TimeTracker("Time", "GRIND", entries, project.TimeTrackerOptions{}).OnChange(func() { changed++ })
	})
	tt.Click("START")
	tt.Advance(90 * time.Second)
	es := entries.Peek()
	if len(es) != 2 || !es[1].Stop.IsZero() || !tt.HasText("01:30") || changed != 1 {
		t.Fatalf("90 s after START: %+v, texts %q, changed %d", es, tt.Texts(), changed)
	}
	tt.Click("STOP")
	tt.Advance(time.Minute)
	es = entries.Peek()
	// The click's own steps add to the 90 s.
	if d := es[1].Stop.Sub(es[1].Start); d.Truncate(time.Second) != 90*time.Second || !tt.HasText("31:30") || changed != 2 {
		t.Fatalf("STOP: %+v, texts %q, changed %d", es, tt.Texts(), changed)
	}
	uitest.Set(tt, entries, []project.TimeEntry{{ID: "9", Task: "SWIM", Start: now, Stop: now.Add(time.Hour)}})
	if !tt.HasText("SWIM") || !tt.HasText("1:00:00") || tt.HasText("MAP") {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
	uitest.MustPanic(t, fmt.Sprintf("project: TimeTracker entry 0 of %q runs %v to %v", "A", now, time.Time{}), func() {
		es := ui.NewSignalFunc([]project.TimeEntry{{ID: "1", Task: "A", Start: now}, {ID: "2", Task: "B", Start: now}}, nil)
		view(t, 600, 300, func() { project.TimeTracker("T", "A", es, project.TimeTrackerOptions{}) })
	})
}

func TestSprintPanelCountsDays(t *testing.T) {
	s := project.Sprint{Name: "S7", Start: uitest.Start.AddDate(0, 0, -9), End: uitest.Start.Add(3*24*time.Hour + time.Hour), Done: 18, Total: 30}
	tt := view(t, 600, 300, func() { project.SprintPanel(func() project.Sprint { return s }, project.SprintPanelOptions{}) })
	if !tt.HasText("4 DAYS LEFT") || !tt.HasText("18/30 POINTS") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(3 * 24 * time.Hour)
	if !tt.HasText("LAST DAY") {
		t.Fatalf("an hour left: %q", tt.Texts())
	}
	tt.Advance(2 * time.Hour)
	if !tt.HasText("OVER") {
		t.Fatalf("past the end: %q", tt.Texts())
	}
	bad := s
	bad.Done = 31
	uitest.MustPanic(t, fmt.Sprintf("project: SprintPanel %q from %v to %v, %d of %d", bad.Name, bad.Start, bad.End, 31, 30), func() {
		view(t, 600, 300, func() { project.SprintPanel(func() project.Sprint { return bad }, project.SprintPanelOptions{}) })
	})
}

func TestMilestonesFlagTheNextOne(t *testing.T) {
	d := func(days int) time.Time { return uitest.Start.AddDate(0, 0, days) }
	ms := []project.Milestone{{ID: "a", Title: "A", Date: d(-10), Done: true}, {ID: "b", Title: "B", Date: d(10)}, {ID: "c", Title: "C", Date: d(30)}}
	tt := view(t, 600, 200, func() { project.Milestones("Road", ms, project.MilestonesOptions{Width: 200}) })
	x, y, _, _ := dots(tt.Find("Road"))
	// Done flies Good, next flies Accent, later ones Faint.
	flags := []pixel.Slot{pixel.Good, pixel.Accent, pixel.Faint}
	for i, at := range []int{8, 100, 192} {
		if count(tt, x+at, y+5, 8, 5, flags[i]) == 0 {
			t.Errorf("flag %d at %d is not %v", i, at, flags[i])
		}
	}
	uitest.MustPanic(t, `project: Milestones "B" is untitled, undated or out of order`, func() {
		bad := []project.Milestone{{ID: "a", Title: "A", Date: d(5)}, {ID: "b", Title: "B", Date: d(1)}}
		view(t, 600, 200, func() { project.Milestones("R", bad, project.MilestonesOptions{}) })
	})
}

func TestBurndownJudgesTheLastDay(t *testing.T) {
	for _, tc := range []struct {
		left []float64
		ink  pixel.Slot
	}{{[]float64{10, 9, 9}, pixel.Bad}, {[]float64{10, 7, 4}, pixel.Good}} {
		tt := view(t, 600, 300, func() {
			project.Burndown("Burn", 10, 5, tc.left, project.BurndownOptions{})
		})
		x, y, w, _ := dots(tt.Find("Burn"))
		// The verdict sits top right: BEHIND Bad, AHEAD Good.
		if count(tt, x+w-70, y+3, 66, 16, tc.ink) == 0 {
			t.Errorf("%v: no verdict in slot %v", tc.left, tc.ink)
		}
	}
	uitest.MustPanic(t, "project: Burndown of 10 over 1 days, 3 points", func() {
		view(t, 600, 300, func() { project.Burndown("B", 10, 1, []float64{1, 2, 3}, project.BurndownOptions{}) })
	})
}

func TestRoadmapMarksTodayAndBars(t *testing.T) {
	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	lanes := []project.Lane{{ID: "e", Name: "ENG", Bars: []project.Bar{{ID: "a", Title: "A", Start: from, End: from.AddDate(0, 2, 0)}}}}
	tt := view(t, 700, 200, func() {
		project.Roadmap("Plan", from, lanes, project.RoadmapOptions{Months: 4, MonthWidth: 40})
	})
	x, y, _, h := dots(tt.Find("Plan"))
	// Today, Sep 2, falls in September's column, by its days.
	nameW := pixel.Measure("ENG") + 8
	sep := from.AddDate(0, 1, 0)
	today := x + nameW + 40 + int(40*float64(uitest.Start.Sub(sep))/float64(sep.AddDate(0, 1, 0).Sub(sep)))
	if count(tt, today, y+20, 1, h-20, pixel.Accent) == 0 {
		t.Fatal("no Accent line at today")
	}
	if count(tt, x+nameW+2, y+24, 3, 8, pixel.Info) == 0 {
		t.Fatal("the first bar has no Info cap")
	}
	uitest.MustPanic(t, fmt.Sprintf("project: Roadmap bar %q runs %v to %v", "A", from, from), func() {
		bad := []project.Lane{{Name: "E", Bars: []project.Bar{{Title: "A", Start: from, End: from}}}}
		view(t, 700, 200, func() { project.Roadmap("P", from, bad, project.RoadmapOptions{}) })
	})
}

// badge is the slots of an n-dot square there.
func badge(tt *uitest.Window, x, y, n int) string {
	d := tt.Dots()
	b := make([]byte, 0, n*n)
	for j := y; j < y+n; j++ {
		for i := x; i < x+n; i++ {
			b = append(b, byte(d.At(i, j)))
		}
	}
	return string(b)
}

func TestRoadmapLinesUpWithMonths(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	feb1 := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	lanes := []project.Lane{{ID: "e", Name: "E", Bars: []project.Bar{{ID: "b", Title: "B", Start: feb1, End: feb1.AddDate(0, 0, 14)}}}}
	tt := uitest.Open(t, 900, 200, uitest.Options{Now: feb1}, func() {
		project.Roadmap("Plan", from, lanes, project.RoadmapOptions{Months: 3, MonthWidth: 100})
	})
	x, y, _, _ := dots(tt.Find("Plan"))
	// February, today and B start 100 dots past the names.
	feb, img := x+pixel.Measure("E")+8+100, tt.Dots()
	if img.At(feb, y+18) != pixel.Accent || img.At(feb-1, y+23) != pixel.Back || img.At(feb, y+23) == pixel.Back {
		t.Fatalf("at February's line: today %v; bar %v after %v", img.At(feb, y+18), img.At(feb, y+23), img.At(feb-1, y+23))
	}
}
