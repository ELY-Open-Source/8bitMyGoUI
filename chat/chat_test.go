package chat_test

import (
	"bytes"
	"image"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// view opens build at two pixels a dot.
func view(t *testing.T, w, h float32, o uitest.Options, build func()) *uitest.Window {
	t.Helper()
	return uitest.Open(t, w, h, o, build)
}

// count is how many dots of a box hold s.
func count(img *image.RGBA, x, y, w, h int, s pixel.Slot) int {
	n, want := 0, pixel.SpringDay.Colors[s]
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			if c := img.RGBAAt(2*i, 2*j); c.R == want.R && c.G == want.G && c.B == want.B {
				n++
			}
		}
	}
	return n
}

func mustPanic(t *testing.T, name string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	fn()
}

func TestSpeechBubbleSidesNameAndTime(t *testing.T) {
	at := uitest.Start
	tt := view(t, 300, 200, uitest.Options{}, func() {
		ui.Column().Style(style.Width(pixel.K().D(140))).Children(func() {
			chat.SpeechBubble(chat.Message{From: "Aria", Text: "Hi there", At: at}, chat.SpeechBubbleOptions{Width: 80})
			chat.SpeechBubble(chat.Message{From: "You", Text: "Hello", At: at, Mine: true}, chat.SpeechBubbleOptions{Width: 80})
		})
	})
	theirs, mine := tt.Find("Hi there"), tt.Find("Hello")
	if theirs.X > 40 || mine.X < 140 {
		t.Fatalf("theirs at %v, mine at %v: theirs sit left, yours right", theirs.X, mine.X)
	}
	tt.Find("Aria")
	if !tt.HasText("10:30") {
		t.Fatalf("no time in %q", tt.Texts())
	}
	// Yours fill Accent; theirs Lit.
	img := tt.Image()
	if count(img, int(mine.X/2), int(mine.Y/2), 20, 6, pixel.Accent) == 0 || count(img, int(theirs.X/2), int(theirs.Y/2), 20, 6, pixel.Accent) != 0 {
		t.Fatal("only your bubble is Accent")
	}
}

// openLog opens a log of n lines.
func openLog(t *testing.T) (*uitest.Window, *ui.Signal[int], func(string) bool) {
	n := ui.NewSignal(8)
	tt := view(t, 400, 300, uitest.Options{}, func() {
		chat.ChatLog("Log", chat.ChatLogOptions{Width: 160, Height: 80}, func() {
			lines := func() (out []int) {
				for i := range n.Get() {
					out = append(out, i)
				}
				return out
			}
			pixel.For(lines, func(i int) int { return i }, func(i int) {
				pixel.Text("line "+strings.Repeat("I", i+1), pixel.TextOptions{})
			})
		})
	})
	// Find clips to the view; whole lines are 32 pixels.
	shown := func(label string) bool {
		r, l := tt.Find(label), tt.Find("Log")
		return r.H == 32 && r.Y >= l.Y && r.Y+r.H <= l.Y+l.H
	}
	return tt, n, shown
}

func TestChatLogFollowsItsEndOnlyWhileThere(t *testing.T) {
	tt, n, shown := openLog(t)
	if !shown("line IIIIIIII") {
		t.Fatal("the log did not open at its end")
	}
	uitest.Set(tt, n, 9)
	if !shown("line IIIIIIIII") {
		t.Fatal("at the end, the log did not follow a new line")
	}
	// Scrolled up, a new line leaves the view alone.
	for range 4 {
		tt.Click("SCROLL UP")
	}
	uitest.Set(tt, n, 10)
	if shown("line IIIIIIIIII") {
		t.Fatal("scrolled up, the log jumped to a new line")
	}
}

func TestChatLogKeepsFollowingThroughInert(t *testing.T) {
	tt, n, shown := openLog(t)
	// A line landing while inert shows once the log wakes.
	uitest.Set(tt, tt.Inert, true)
	uitest.Set(tt, n, 9)
	tt.Frame()
	uitest.Set(tt, tt.Inert, false)
	if !shown("line IIIIIIIII") {
		t.Fatal("after Inert the log did not catch up with its end")
	}
	uitest.Set(tt, n, 10)
	if !shown("line IIIIIIIIII") {
		t.Fatal("after Inert the log stopped following")
	}
}

func TestFieldsLogChangesWithoutText(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(old)
	draft, mention := ui.NewSignal(""), ui.NewSignal("")
	tt := view(t, 400, 300, uitest.Options{}, func() {
		chat.Composer("Message", draft, func(string) {}, chat.ComposerOptions{})
		chat.MentionInput("Mention", mention, []string{"Aria"}, chat.MentionInputOptions{})
	})
	tt.Click("Message")
	tt.Type("hi")
	tt.Click("Mention")
	tt.Type("yo")
	out := buf.String()
	for _, want := range []string{"composer changed", "mention input changed", "runes=2"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in the logs:\n%s", want, out)
		}
	}
	if strings.Contains(out, "hi") || strings.Contains(out, "yo") {
		t.Error("the logs carry what was typed")
	}
}

func TestComposerSendsOnEnterOrSend(t *testing.T) {
	draft, sent, edits := ui.NewSignal(""), []string{}, 0
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.Composer("Message", draft, func(s string) { sent = append(sent, s) }, chat.ComposerOptions{}).OnChange(func() { edits++ })
	})
	// Empty, SEND ▶ does nothing.
	if err := tt.Tester.Click("SEND ▶"); len(sent) != 0 || edits != 0 {
		t.Fatalf("an empty SEND sent %q, %d edits, %v", sent, edits, err)
	}
	tt.Click("Message")
	tt.Type("hi")
	if edits != 1 {
		t.Fatalf("typing reported %d edits", edits)
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("all")
	edits = 0
	tt.Key(0, ui.KeyEnter)
	if len(sent) != 1 || sent[0] != "hi\nall" || draft.Peek() != "" || edits != 1 {
		t.Fatalf("sent %q, draft %q, %d edits", sent, draft.Peek(), edits)
	}
	tt.Type("bye")
	tt.Click("SEND ▶")
	if len(sent) != 2 || sent[1] != "bye" || draft.Peek() != "" {
		t.Fatalf("sent %q, draft %q", sent, draft.Peek())
	}
	// The field keeps the focus; next words land there.
	tt.Type("again")
	if draft.Peek() != "again" {
		t.Fatalf("after sending, typing gave %q", draft.Peek())
	}
	edits = 0
	uitest.Set(tt, draft, "")
	r := tt.Find("Message")
	ink := func() int { return count(tt.Image(), int(r.X/2), int(r.Y/2), int(r.W/2), int(r.H/2), pixel.Ink) }
	blank := ink()
	uitest.Set(tt, draft, "from outside")
	if ink() <= blank || edits != 0 {
		t.Fatalf("the app's text: %d edits, %d then %d ink dots", edits, blank, ink())
	}
}

func TestTypingIndicatorHopsUnlessReduced(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := view(t, 200, 100, uitest.Options{Reduce: reduce}, func() { chat.TypingIndicator("Aria", chat.TypingIndicatorOptions{}) })
		r := tt.Find("Aria IS TYPING")
		before := count(tt.Image(), int(r.X/2), int(r.Y/2), 17, 3, pixel.Faint)
		moved := false
		for range 4 {
			tt.Advance(time.Second / 6)
			moved = moved || count(tt.Image(), int(r.X/2), int(r.Y/2), 17, 3, pixel.Faint) != before
		}
		if moved == reduce {
			t.Fatalf("reduce %v: dots hopped %v", reduce, moved)
		}
	}
}

func TestDateSeparatorNamesTheDay(t *testing.T) {
	for _, tc := range []struct {
		zh   bool
		days int
		want string
	}{{false, 0, "TODAY"}, {false, -1, "YESTERDAY"}, {false, -7, "WED 26 AUG"}, {true, -7, "8月26日 周三"}, {true, 0, "今天"}} {
		o := uitest.Options{}
		if tc.zh {
			o.Locale = pixel.Zh
		}
		day := uitest.Start.AddDate(0, 0, tc.days)
		tt := view(t, 400, 100, o, func() { chat.DateSeparator(day, chat.DateSeparatorOptions{}) })
		tt.Find(tc.want)
	}
	// At midnight today turns into yesterday by itself.
	late := time.Date(2026, 9, 2, 23, 59, 59, 0, time.UTC)
	tt := view(t, 400, 100, uitest.Options{Now: late}, func() { chat.DateSeparator(late, chat.DateSeparatorOptions{}) })
	tt.Advance(500 * time.Millisecond)
	tt.Find("TODAY")
	tt.Advance(time.Second)
	tt.Find("YESTERDAY")
	mustPanic(t, "narrow", func() {
		view(t, 100, 100, uitest.Options{}, func() { chat.UnreadDivider(chat.UnreadDividerOptions{Width: 30}) })
	})
}

func TestDividerAndSystemLines(t *testing.T) {
	tt := view(t, 500, 100, uitest.Options{}, func() {
		chat.UnreadDivider(chat.UnreadDividerOptions{})
		chat.SystemMessage("PLAYER 2 HAS JOINED", chat.SystemMessageOptions{})
	})
	r := tt.Find("NEW MESSAGES")
	if count(tt.Image(), int(r.X/2), int(r.Y/2), 200, 16, pixel.Bad) < 100 {
		t.Fatal("the unread rule is not Bad")
	}
	tt.Find("PLAYER 2 HAS JOINED")
}
