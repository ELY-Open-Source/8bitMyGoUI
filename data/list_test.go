package data_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type hero struct {
	id   int
	name string
}

func heroID(h hero) int      { return h.id }
func heroName(h hero) string { return h.name }
func heroRow(h hero)         { pixel.Text(h.name, pixel.TextOptions{}) }

func heroes() []hero {
	return []hero{{10, "Aria"}, {20, "Brom"}, {30, "Cyra"}, {40, "Dax"}, {50, "Eko"}}
}

// many are more rows than any view here holds.
func many() []hero {
	out := make([]hero, 40)
	for i := range out {
		out[i] = hero{i, fmt.Sprintf("row %d", i)}
	}
	return out
}

// party is a list in a window and its reports.
type party struct {
	*uitest.Window
	items   *ui.Signal[[]hero]
	chosen  *ui.Signal[int]
	off     *ui.Signal[bool]
	changes int
	sent    []string
	el      ui.Element
}

func openParty(t *testing.T, items []hero, chosen int, o uitest.Options) *party {
	t.Helper()
	p := &party{items: ui.NewSignalFunc(items, nil), chosen: ui.NewSignal(chosen), off: ui.NewSignal(false)}
	p.Window = uitest.Open(t, 400, 300, o, func() {
		p.el = data.List("Party", p.items, heroID, p.chosen, data.ListOptions[hero]{
			OnSubmit: func(h hero) { p.sent = append(p.sent, h.name) },
		}, heroName, heroRow).Disabled(p.off).OnChange(func() { p.changes++ })
		pixel.Park(p.el, p.off.Get)
	})
	return p
}

// row is the middle of a row.
func (p *party) row(name string) ui.Point { return p.Find(name).Center() }

// face reports whether name's row is drawn as chosen.
func (p *party) face(name string) bool {
	_, y, _, _ := p.Box(name)
	return p.Dots().At(190, y+4) == pixel.Face && p.Dots().At(5, y+9) == pixel.Accent
}

func TestListChoosesByClickAndKeys(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	p.ClickAt(p.row("Cyra"))
	if p.chosen.Peek() != 30 || p.changes != 1 || !p.face("Cyra") || p.face("Aria") {
		t.Fatalf("a click chose %d in %d changes", p.chosen.Peek(), p.changes)
	}
	p.ClickAt(p.row("Cyra"))
	if p.changes != 1 {
		t.Fatalf("a click on the chosen row reported a change")
	}
	p.Key(0, ui.KeyDown)
	p.Key(0, ui.KeyEnter)
	if p.chosen.Peek() != 40 || p.changes != 2 || !slices.Equal(p.sent, []string{"Dax"}) {
		t.Fatalf("Down, Enter: chose %d in %d changes, sent %q", p.chosen.Peek(), p.changes, p.sent)
	}
	for _, c := range []struct {
		key     ui.Key
		chosen  int
		changes int
	}{{ui.KeyHome, 10, 3}, {ui.KeyUp, 10, 3}, {ui.KeyEnd, 50, 4}, {ui.KeyDown, 50, 4}, {ui.KeyUp, 40, 5}} {
		if p.Key(0, c.key); p.chosen.Peek() != c.chosen || p.changes != c.changes {
			t.Fatalf("key %v chose %d in %d changes, want %d in %d", c.key, p.chosen.Peek(), p.changes, c.chosen, c.changes)
		}
	}
	p.Dots().Keep()
}

func TestDoubleClickChoosesAndSubmitsOnce(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	p.ClickCount(p.row("Brom"), 2)
	if p.chosen.Peek() != 20 || p.changes != 1 || !slices.Equal(p.sent, []string{"Brom"}) {
		t.Fatalf("chose %d in %d changes, sent %q", p.chosen.Peek(), p.changes, p.sent)
	}
}

func TestOnlyAPlainEnterStaysInTheList(t *testing.T) {
	for _, c := range []struct {
		name          string
		items         []hero
		chosen, heard int
	}{{"a choice", heroes(), 10, 0}, {"no choice", heroes(), -1, 0}, {"no rows", nil, 10, 1}} {
		heard := map[ui.Modifiers]int{}
		mods := []ui.Modifiers{0, ui.Shift, ui.Alt, ui.Cmd, ui.Cmd | ui.Shift}
		w := uitest.Open(t, 200, 200, uitest.Options{}, func() {
			data.List("Party", c.items, heroID, ui.NewSignal(c.chosen), data.ListOptions[hero]{}, heroName, heroRow)
			for _, m := range mods {
				ui.Shortcut(m, ui.KeyEnter, func() { heard[m]++ })
			}
		})
		if w.Key(0, ui.KeyTab); !w.Focused("Party") {
			t.Fatalf("%s: the list has no focus", c.name)
		}
		for _, m := range mods {
			want := 1
			if m == 0 {
				want = c.heard
			}
			if w.Key(m, ui.KeyEnter); heard[m] != want {
				t.Errorf("%s, modifiers %v: the window heard Enter %d times, want %d", c.name, m, heard[m], want)
			}
		}
	}
}

func TestEnterFollowsTheItemsAndTheChoice(t *testing.T) {
	heard, items, chosen := 0, ui.NewSignalFunc[[]hero](nil, nil), ui.NewSignal(10)
	for name, view := range map[string]func(){
		"a signal": func() { data.List("Party", items, heroID, chosen, data.ListOptions[hero]{}, heroName, heroRow) },
		"a func":   func() { data.List("Party", items.Get, heroID, chosen, data.ListOptions[hero]{}, heroName, heroRow) },
		"a memo": func() {
			data.List("Party", ui.NewMemoFunc(items.Get, nil), heroID, chosen, data.ListOptions[hero]{}, heroName, heroRow)
		},
	} {
		items.Set(nil)
		chosen.Set(10)
		w := uitest.Open(t, 200, 200, uitest.Options{}, func() {
			view()
			ui.Shortcut(0, ui.KeyEnter, func() { heard++ })
		})
		enter := func(when string, want int) {
			t.Helper()
			heard = 0
			if w.Key(0, ui.KeyEnter); heard != want {
				t.Errorf("%s, %s: the window heard Enter %d times, want %d", name, when, heard, want)
			}
		}
		w.Key(0, ui.KeyTab)
		enter("empty", 1)
		uitest.Set(w, items, heroes())
		enter("filled", 0)
		uitest.Set(w, chosen, -1)
		enter("the choice gone", 0)
		uitest.Set(w, items, nil)
		enter("emptied", 1)
	}
}

func TestEnterWaitsForFetchedItems(t *testing.T) {
	for _, called := range []bool{false, true} {
		heard := 0
		var source *ui.AsyncSource[[]hero]
		w := uitest.Open(t, 200, 200, uitest.Options{}, func() {
			var items *ui.Async[[]hero]
			items, source = ui.NewAsyncSource[[]hero]()
			if called {
				data.List("Party", items.Get, heroID, ui.NewSignal(-1), data.ListOptions[hero]{}, heroName, heroRow)
			} else {
				data.List("Party", items, heroID, ui.NewSignal(-1), data.ListOptions[hero]{}, heroName, heroRow)
			}
			ui.Shortcut(0, ui.KeyEnter, func() { heard++ })
		})
		if w.Key(0, ui.KeyTab); !w.Focused("Party") {
			t.Fatalf("called %v: the list has no focus", called)
		}
		if w.Key(0, ui.KeyEnter); heard != 1 {
			t.Errorf("called %v: before the items the window heard Enter %d times, want 1", called, heard)
		}
		source.Resolve(heroes())
		w.Frame()
		if w.Key(0, ui.KeyEnter); heard != 1 || !w.Shows("Aria") {
			t.Errorf("called %v: with items the window heard Enter %d times, want 1", called, heard)
		}
	}
}

func TestListFollowsTheAppsSignals(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	uitest.Set(p.Window, p.chosen, 40)
	if !p.face("Dax") || p.face("Aria") {
		t.Fatal("a choice set outside does not show")
	}
	uitest.Set(p.Window, p.items, append([]hero{{5, "Zed"}}, heroes()[1:]...))
	if !p.face("Dax") || p.Shows("Aria") || !p.Shows("Zed") {
		t.Fatalf("new items show as %q", p.Texts())
	}
	uitest.Set(p.Window, p.items, heroes()[2:])
	if p.chosen.Peek() != 40 || !p.face("Dax") {
		t.Fatal("rows gone above moved the choice")
	}
	uitest.Set(p.Window, p.items, nil)
	p.Key(0, ui.KeyTab)
	p.Key(0, ui.KeyDown)
	if p.chosen.Peek() != 40 || p.changes != 0 {
		t.Fatalf("an empty list chose %d in %d changes", p.chosen.Peek(), p.changes)
	}
}

func TestListFollowsItsLabel(t *testing.T) {
	label := ui.NewSignal("Party")
	w := uitest.Open(t, 200, 200, uitest.Options{}, func() {
		data.List(label, heroes(), heroID, ui.NewSignal(10), data.ListOptions[hero]{}, heroName, heroRow)
	})
	uitest.Set(w, label, "Guild")
	if _, ok := w.AccessByRole(ui.RoleList, "Guild"); !ok || w.Shows("Party") {
		t.Fatal("the list keeps its first label")
	}
}

func TestAnUnknownKeyChoosesNoRow(t *testing.T) {
	p := openParty(t, heroes(), -1, uitest.Options{})
	for _, h := range heroes() {
		if p.face(h.name) {
			t.Errorf("%s shows as chosen", h.name)
		}
	}
	p.Key(0, ui.KeyTab)
	if p.Key(0, ui.KeyEnter); len(p.sent) != 0 {
		t.Fatalf("Enter without a choice sent %q", p.sent)
	}
	if p.Key(0, ui.KeyDown); p.chosen.Peek() != 10 || p.changes != 1 {
		t.Fatalf("Down chose %d in %d changes", p.chosen.Peek(), p.changes)
	}
}

func TestListNamesRowsForReadersAndTyping(t *testing.T) {
	fruit, chosen := []string{"Apple", "Banana", "Cherry"}, ui.NewSignal("Apple")
	w := uitest.Open(t, 300, 200, uitest.Options{}, func() {
		data.List("Fruit", fruit, func(v string) string { return v }, chosen, data.ListOptions[string]{}, func(v string) string { return v + " row" }, func(v string) {
			pixel.Text(v, pixel.TextOptions{})
		})
	})
	if a, ok := w.AccessByRole(ui.RoleList, "Fruit"); !ok || a.SetSize != 3 || !a.Selectable || a.Disabled {
		t.Errorf("the list reads as %+v", a)
	}
	if a, ok := w.AccessByRole(ui.RoleListItem, "Apple row"); !ok || !a.Selected || a.PosInSet != 1 {
		t.Errorf("the chosen row reads as %+v", a)
	}
	if a, ok := w.AccessByRole(ui.RoleListItem, "Banana row"); !ok || a.Selected || a.PosInSet != 2 {
		t.Errorf("another row reads as %+v", a)
	}
	w.ClickAt(w.Find("Apple row").Center())
	w.Key(0, ui.KeyC)
	if w.Key(0, ui.KeyH); chosen.Peek() != "Cherry" {
		t.Fatalf("typing ch chose %q", chosen.Peek())
	}
}

func TestARowLeavesRoomForThePointer(t *testing.T) {
	p := openParty(t, heroes(), 10, uitest.Options{})
	x, y, _, _ := p.Box("Party")
	text, ok := p.AccessByRole(ui.RoleText, "Aria")
	if want := (ui.Point{X: float32(2 * (x + 2 + 12)), Y: float32(2 * (y + 2 + 1))}); !ok || text.Bounds.X != want.X || text.Bounds.Y != want.Y {
		t.Fatalf("found %v, the text is at %v, want %v", ok, text.Bounds, want)
	}
}

func TestListTakesEveryFormOfItems(t *testing.T) {
	sig := ui.NewSignalFunc(heroes(), nil)
	show := func(name string, view func()) {
		w := uitest.Open(t, 200, 200, uitest.Options{}, view)
		if !w.Shows("Aria") || !w.Shows("Eko") {
			t.Errorf("%s shows %q", name, w.Texts())
		}
	}
	o := data.ListOptions[hero]{}
	show("a slice", func() { data.List("Party", heroes(), heroID, ui.NewSignal(0), o, heroName, heroRow) })
	show("a func", func() { data.List("Party", sig.Get, heroID, ui.NewSignal(0), o, heroName, heroRow) })
	show("a signal", func() { data.List("Party", sig, heroID, ui.NewSignal(0), o, heroName, heroRow) })
	show("a memo", func() {
		data.List("Party", ui.NewMemoFunc(sig.Get, nil), heroID, ui.NewSignal(0), o, heroName, heroRow)
	})
}

func TestListMakesOnlyTheRowsInView(t *testing.T) {
	items, made := make([]int, 10_000), 0
	for i := range items {
		items[i] = i
	}
	w := uitest.Open(t, 200, 300, uitest.Options{}, func() {
		data.List("Rows", items, func(i int) int { return i }, ui.NewSignal(0), data.ListOptions[int]{Height: 60}, func(i int) string { return fmt.Sprint(i) }, func(i int) {
			made++
			pixel.Text(fmt.Sprint(i), pixel.TextOptions{})
		})
	})
	if _, _, _, high := w.Box("Rows"); high != 64 || made == 0 || made > 10 {
		t.Fatalf("%d rows made in %d dots", made, high)
	}
}
