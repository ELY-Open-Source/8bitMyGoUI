package input_test

import (
	"bytes"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
)

// logged collects the debug log until the test ends.
func logged(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestLogsCountWhatWasTyped(t *testing.T) {
	buf := logged(t)
	name, tags, hero := ui.NewSignal(""), ui.NewSignalFunc([]string{}, slices.Equal[[]string]), ui.NewSignal("Hero")
	w := view(t, 500, 400, func() {
		input.NameEntry("Initials", name, input.NameEntryOptions{})
		input.TokenField("Tags", tags, input.TokenFieldOptions{})
		input.EditableText("Name", hero, input.EditableTextOptions{})
	})
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyRight)
	for range 4 {
		w.Key(0, ui.KeyEnter)
	}
	w.Key(0, ui.KeyTab)
	w.Type("zork")
	w.Key(0, ui.KeyEnter)
	w.Key(0, ui.KeyTab)
	w.Key(0, ui.KeyEnter)
	w.Type("Quux")
	w.Key(0, ui.KeyEnter)
	if name.Peek() != "BBB" || len(tags.Peek()) != 1 || !strings.HasSuffix(hero.Peek(), "Quux") {
		t.Fatalf("typed %q, %q, %q", name.Peek(), tags.Peek(), hero.Peek())
	}
	if !strings.Contains(buf.String(), "8bit: name entered") || !strings.Contains(buf.String(), "8bit: text edited") {
		t.Fatalf("the edits are not in the log: %s", buf.String())
	}
	for _, s := range []string{"BBB", "zork", "Quux"} {
		if strings.Contains(buf.String(), s) {
			t.Errorf("the log holds %q", s)
		}
	}
}

func TestAutocompleteLogsNoWords(t *testing.T) {
	buf, q := logged(t), ui.NewSignal("")
	w := view(t, 400, 200, func() {
		input.Autocomplete("Find", q, []string{"QuuxSecret"}, input.AutocompleteOptions{})
	})
	w.Key(0, ui.KeyTab)
	w.Type("Quu")
	w.Key(0, ui.KeyTab)
	if q.Peek() != "QuuxSecret" || strings.Contains(buf.String(), "Secret") {
		t.Fatalf("value %q; the log has the word: %v", q.Peek(), strings.Contains(buf.String(), "Secret"))
	}
}

func TestComboboxLogsNoWords(t *testing.T) {
	buf, v := logged(t), ui.NewSignal("")
	w := view(t, 400, 300, func() { input.Combobox("Find", v, []string{"QuuxSecret"}, input.ComboboxOptions{}) })
	w.Key(0, ui.KeyTab)
	w.Type("QuuxSecret")
	w.Key(0, ui.KeyEnter)
	if v.Peek() != "QuuxSecret" || strings.Contains(buf.String(), "QuuxSecret") {
		t.Fatalf("value %q; the log has the word: %v", v.Peek(), strings.Contains(buf.String(), "QuuxSecret"))
	}
}
