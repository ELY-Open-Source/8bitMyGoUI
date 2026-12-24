package project_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/project"
)

// opts makes items whose IDs are their labels.
func opts(names ...string) []input.Option {
	var out []input.Option
	for _, n := range names {
		out = append(out, input.Option{ID: n, Label: n})
	}
	return out
}

func titles(cards []input.Option) []string {
	out := []string{}
	for _, c := range cards {
		out = append(out, c.ID)
	}
	return out
}

func TestQuestBoardMovesCardsByKeysAndDrags(t *testing.T) {
	for _, off := range []bool{false, true} {
		cols, moved := ui.NewSignalFunc([3][]input.Option{opts("A", "B"), opts("C"), nil}, nil), 0
		tt := view(t, 700, 400, func() {
			project.QuestBoard("Board", cols, project.QuestBoardOptions{}).Disabled(off).OnChange(func() { moved++ })
		})
		is := func(a, b, c []string) bool {
			now := cols.Peek()
			return slices.Equal(titles(now[0]), a) && slices.Equal(titles(now[1]), b) && slices.Equal(titles(now[2]), c)
		}
		tt.Key(0, ui.KeyTab)
		// Alt carries A to DOING; Down, Alt takes C on.
		tt.Key(ui.Alt, ui.KeyRight)
		tt.Key(0, ui.KeyDown)
		tt.Key(ui.Alt, ui.KeyRight)
		ok := is([]string{"B"}, []string{"A"}, []string{"C"})
		if off {
			ok = is([]string{"A", "B"}, []string{"C"}, nil)
		}
		if !ok || off != (moved == 0) {
			t.Fatalf("off %v: keys left %v, moved %d", off, cols.Peek(), moved)
		}
		if off {
			continue
		}
		// The last card can go no lower.
		tt.Key(ui.Alt, ui.KeyDown)
		if moved != 2 {
			t.Fatalf("Alt+Down on the last card moved it: %d", moved)
		}
		// Columns are 100 dots apart; cards 20 down, 38 tall.
		r := tt.Find("Board")
		drag := func(x0, y0, x1, y1 float32) {
			tt.PressButton(ui.Point{X: r.X + 2*x0, Y: r.Y + 2*y0}, 0, 1)
			tt.MoveTo(ui.Point{X: r.X + 2*x1, Y: r.Y + 2*y1})
			tt.ReleaseButton(ui.Point{X: r.X + 2*x1, Y: r.Y + 2*y1}, 0)
		}
		drag(150, 60, 40, 30)
		drag(40, 30, 240, 68)
		if !is(nil, []string{"A"}, []string{"C", "B"}) {
			t.Fatalf("a press on nothing, then B dropped under C, left %v", cols.Peek())
		}
		// Left walks to A; Alt+Left takes it home.
		tt.Key(0, ui.KeyLeft)
		tt.Key(ui.Alt, ui.KeyLeft)
		if !is([]string{"A"}, nil, []string{"C", "B"}) {
			t.Fatalf("Left, Alt+Left left %v", cols.Peek())
		}
		uitest.Set(tt, cols, [3][]input.Option{nil, nil, opts("Z")})
		x, y, _, _ := dots(tt.Find("Board"))
		if count(tt, x+203, y+21, 90, 36, pixel.Face) == 0 {
			t.Fatal("the card set from outside is not drawn")
		}
	}
	uitest.MustPanic(t, "project: QuestBoard has a card with no title", func() {
		view(t, 700, 400, func() {
			project.QuestBoard("B", ui.NewSignalFunc([3][]input.Option{{{ID: "a"}}}, nil), project.QuestBoardOptions{})
		})
	})
}

func TestTaskItemTicksAndShowsWho(t *testing.T) {
	task := ui.NewSignal(project.Task{Title: "Slay", Priority: project.High, Assignee: "Brom"})
	changed := 0
	tt := view(t, 500, 200, func() {
		project.TaskItem(task).OnChange(func() { changed++ })
	})
	for _, s := range []string{"HIGH", "Brom"} {
		tt.Find(s)
	}
	tt.Click("Slay")
	if !task.Peek().Done || changed != 1 {
		t.Fatalf("clicking the task did not tick it: %d", changed)
	}
	// The check follows the task, ticked or not.
	ticked := func() bool {
		x, y, _, _ := dots(tt.Find("Slay"))
		return count(tt, x+1, y+5, 6, 6, pixel.Accent) > 0
	}
	if !ticked() {
		t.Fatal("the ticked task shows no check")
	}
	open := task.Peek()
	open.Done = false
	uitest.Set(tt, task, open)
	if ticked() || changed != 1 {
		t.Fatalf("set open from outside: ticked %v, changed %d", ticked(), changed)
	}
	next := task.Peek()
	next.Assignee, next.Priority, next.Title = "", project.Low, "Rest"
	uitest.Set(tt, task, next)
	tt.Find("NOBODY")
	tt.Find("LOW")
	tt.Find("Rest")
}

func TestTaskListFiltersAndKeepsRows(t *testing.T) {
	list := []project.Task{
		{ID: "1", Title: "Low open", Priority: project.Low},
		{ID: "2", Title: "High done", Priority: project.High, Done: true},
		{ID: "3", Title: "Critical open", Priority: project.Critical},
	}
	tasks, changed := ui.NewSignalFunc(list, nil), 0
	tt := view(t, 600, 400, func() {
		project.TaskList("Tasks", tasks, project.TaskListOptions{}).OnChange(func() { changed++ })
	})
	shown := func() (out []string) {
		for _, tk := range list {
			if tt.Shows(tk.Title) {
				out = append(out, tk.Title)
			}
		}
		return out
	}
	tt.Click("OPEN")
	if got := shown(); !slices.Equal(got, []string{"Low open", "Critical open"}) || changed != 1 {
		t.Fatalf("OPEN shows %q, changed %d", got, changed)
	}
	tt.Click("URGENT")
	if got := shown(); !slices.Equal(got, []string{"Critical open"}) {
		t.Fatalf("OPEN and URGENT show %q", got)
	}
	// The row that stayed still ticks its own task.
	tt.Click("Critical open")
	if now := tasks.Peek(); !now[2].Done || now[0].Done || changed != 3 {
		t.Fatalf("the tick landed on %+v, changed %d", now, changed)
	}
	tt.Click("OPEN")
	tt.Click("URGENT")
	tt.Click("DONE")
	if got := shown(); !slices.Equal(got, []string{"High done", "Critical open"}) {
		t.Fatalf("DONE shows %q", got)
	}
	tt.Click("DONE")
	tt.Click("URGENT")
	next := slices.Clone(tasks.Peek())
	next[2].Done = false
	uitest.Set(tt, tasks, next)
	if got := shown(); !slices.Equal(got, []string{"High done", "Critical open"}) {
		t.Fatalf("URGENT shows %q", got)
	}
	uitest.Set(tt, tasks, next[:1])
	if !tt.HasText("NO ITEMS") {
		t.Fatalf("nothing urgent left: %q", tt.Texts())
	}
}

func TestChecklistCountsAndCheers(t *testing.T) {
	done, changed := ui.NewSignalFunc([]string{"Pack"}, nil), 0
	tt := view(t, 500, 300, func() {
		project.Checklist("Prep", opts("Pack", "Go"), done, project.ChecklistOptions{}).OnChange(func() { changed++ })
	})
	if !tt.HasText("1/2") || tt.HasText("QUEST COMPLETE!") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Click("Go")
	if !slices.Equal(done.Peek(), []string{"Pack", "Go"}) || changed != 1 || !tt.HasText("2/2") || !tt.HasText("QUEST COMPLETE!") {
		t.Fatalf("after Go: %v, changed %d, texts %q", done.Peek(), changed, tt.Texts())
	}
	uitest.Set(tt, done, nil)
	if !tt.HasText("0/2") || tt.HasText("QUEST COMPLETE!") {
		t.Fatalf("set from outside: %q", tt.Texts())
	}
	uitest.MustPanic(t, "project: Checklist has 0 items and 0 marks", func() {
		view(t, 500, 300, func() {
			project.Checklist("P", []input.Option{}, ui.NewSignalFunc([]string(nil), nil), project.ChecklistOptions{})
		})
	})
	uitest.MustPanic(t, `project: Checklist "P" duplicate key A (keys must be unique)`, func() {
		view(t, 500, 300, func() {
			project.Checklist("P", opts("A", "A"), done, project.ChecklistOptions{})
		})
	})
}

func TestAssigneePickerSeatsAndEmpties(t *testing.T) {
	who, changed := ui.NewSignal(""), 0
	tt := view(t, 600, 200, func() {
		project.AssigneePicker("Party", opts("Aria", "Brom"), who).OnChange(func() { changed++ })
	})
	// The chosen seat wears Accent at its top edge.
	marked := func(label string) bool {
		x, y, _, _ := dots(tt.Find(label))
		return tt.Dots().At(x+20, y) == pixel.Accent
	}
	tt.Click("Brom")
	if who.Peek() != "Brom" || changed != 1 || !marked("Brom") {
		t.Fatalf("Brom chose %q, changed %d", who.Peek(), changed)
	}
	tt.Click("NOBODY")
	if who.Peek() != "" || changed != 2 {
		t.Fatalf("NOBODY chose %q", who.Peek())
	}
	uitest.Set(tt, who, "Aria")
	if !marked("Aria") || marked("NOBODY") {
		t.Fatal("the seat set from outside is not marked")
	}
	uitest.MustPanic(t, `project: AssigneePicker has 2 members, "C" chosen`, func() {
		view(t, 600, 200, func() {
			project.AssigneePicker("P", opts("A", "B"), ui.NewSignal("C"))
		})
	})
}

func TestLabelPickerTogglesSlots(t *testing.T) {
	labels := []project.Label{{ID: "bug", Name: "BUG", Slot: pixel.Bad}, {ID: "ui", Name: "UI", Slot: pixel.Magic}, {ID: "docs", Name: "DOCS", Slot: pixel.Info}, {ID: "lore", Name: "LORE"}}
	on, changed := ui.NewSignalFunc([]string(nil), nil), 0
	tt := view(t, 600, 200, func() {
		project.LabelPicker("Labels", labels, on, project.LabelPickerOptions{}).OnChange(func() { changed++ })
	})
	tt.Key(0, ui.KeyTab)
	// Three slots a row: Down from BUG is LORE.
	tt.Key(0, ui.KeyDown)
	if changed != 0 {
		t.Fatalf("moving the cursor reported %d edits", changed)
	}
	tt.Key(0, ui.KeyEnter)
	r := tt.Find("Labels")
	tt.ClickAt(ui.Point{X: r.X + 2*(76+38), Y: r.Y + 2*11})
	if !slices.Equal(on.Peek(), []string{"lore", "ui"}) || changed != 2 {
		t.Fatalf("Down, Enter, then a click on UI gave %v, changed %d", on.Peek(), changed)
	}
	x, y, _, _ := dots(r)
	checked := func() bool { return count(tt, x+61, y+5, 8, 8, pixel.Good) > 0 }
	if checked() {
		t.Fatal("BUG shows a check")
	}
	uitest.Set(tt, on, []string{"bug"})
	if !checked() {
		t.Fatal("BUG set from outside shows no check")
	}
	uitest.MustPanic(t, "project: LabelPicker has 0 labels and 0 marks", func() {
		view(t, 600, 200, func() {
			project.LabelPicker("L", []project.Label{}, ui.NewSignalFunc([]string(nil), nil), project.LabelPickerOptions{})
		})
	})
	uitest.MustPanic(t, "project: LabelPicker has a label with no name", func() {
		view(t, 600, 200, func() {
			project.LabelPicker("L", []project.Label{{}}, on, project.LabelPickerOptions{})
		})
	})
}

func TestPickersIgnoreKeysAsTheyTurnOff(t *testing.T) {
	for _, inert := range []bool{false, true} {
		who, off := ui.NewSignal(""), ui.NewSignal(false)
		tt := view(t, 600, 200, func() {
			project.AssigneePicker("Party", opts("Aria"), who).Disabled(off)
		})
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		// Space, sent while on, lands as the picker turns off.
		if inert {
			tt.Inert.Set(true)
		} else {
			off.Set(true)
		}
		tt.Key(0, ui.KeySpace)
		if who.Peek() != "" {
			t.Errorf("inert %v: Space as the picker turned off chose %q", inert, who.Peek())
		}
	}
}

func TestLabelPickerSurvivesFewerLabels(t *testing.T) {
	labels := ui.NewSignalFunc([]project.Label{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}, {ID: "d", Name: "D"}}, nil)
	on := ui.NewSignalFunc([]string(nil), nil)
	tt := view(t, 600, 200, func() {
		project.LabelPicker("Labels", labels, on, project.LabelPickerOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	uitest.Set(tt, labels, labels.Peek()[:1])
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(on.Peek(), []string{"a"}) {
		t.Fatalf("Enter on the one label left gave %v", on.Peek())
	}
}
