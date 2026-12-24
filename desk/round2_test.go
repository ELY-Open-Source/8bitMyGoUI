package desk_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/desk"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestTaskbarCursorStaysInView(t *testing.T) {
	windows := make([]desk.TaskWindow, 30)
	for i := range windows {
		windows[i] = desk.TaskWindow{ID: fmt.Sprint(i), Title: fmt.Sprint("W", i)}
	}
	active := ui.NewSignal("")
	tt := view(t, 700, 300, newWorld(), func() {
		desk.Taskbar("Bar", windows, active, desk.TaskbarOptions{})
	})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	x, y, _, h := dots(find(t, tt, "Bar"))
	// The cursor's Accent ring shows inside the bar.
	if count(tt.Image(), x, y, 320, h, pixel.Accent) == 0 {
		t.Fatal("End moved the cursor out of sight")
	}
	tt.Key(0, ui.KeyEnter)
	if active.Peek() != "29" {
		t.Fatalf("Enter chose %q", active.Peek())
	}
}

func TestSnakeStartedByAnArrowSaysSo(t *testing.T) {
	started := 0
	tt := view(t, 400, 300, newWorld(), func() {
		desk.Snake("Snake", desk.SnakeOptions{Seed: 2, OnStart: func() { started++ }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if started != 1 {
		t.Fatalf("an arrow start reported %d starts", started)
	}
}

func TestSizesThatCannotFitPanic(t *testing.T) {
	for name, build := range map[string]func(){
		"boot": func() {
			desk.BootScreen("B", []string{"L"}, desk.BootScreenOptions{Height: 64})
		},
		"room": func() {
			desk.AppWindow("W", ui.NewSignal(0), ui.NewSignal(0), desk.AppWindowOptions{Room: [2]int{320, 100}}, func() {})
		},
	} {
		mustPanic(t, name, func() { view(t, 600, 400, newWorld(), build) })
	}
}
