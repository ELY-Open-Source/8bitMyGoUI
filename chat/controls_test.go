package chat_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestReactionsToggleYours(t *testing.T) {
	rs := ui.NewSignalFunc([]chat.Reaction{{ID: "l", Emoji: "love", Count: 3}, {ID: "f", Emoji: "fire", Count: 1, Mine: true}}, nil)
	toggled, edits := "", 0
	tt := view(t, 300, 100, uitest.Options{}, func() {
		chat.Reactions("Reactions", rs, chat.ReactionsOptions{OnToggle: func(id string) { toggled = id }}).OnChange(func() { edits++ })
	})
	tt.Click("love 3")
	if got := rs.Peek()[0]; !got.Mine || got.Count != 4 || toggled != "l" || edits != 1 {
		t.Fatalf("after a click: %+v, toggled %q, %d edits", got, toggled, edits)
	}
	// The chip keeps the focus through its own edit.
	tt.Key(0, ui.KeySpace)
	if got := rs.Peek()[0]; got.Mine || got.Count != 3 || edits != 2 {
		t.Fatalf("Space on the same chip: %+v, %d edits", got, edits)
	}
	tt.Click("fire 1")
	if got := rs.Peek()[1]; got.Mine || got.Count != 0 || toggled != "f" || edits != 3 {
		t.Fatalf("taking yours back: %+v", got)
	}
	uitest.Set(tt, rs, []chat.Reaction{{ID: "f", Emoji: "fire", Count: 7, Mine: true}})
	r := tt.Find("fire 7")
	if tt.Shows("love 3") || count(tt.Image(), int(r.X/2), int(r.Y/2), int(r.W/2), int(r.H/2), pixel.Accent) == 0 || edits != 3 {
		t.Fatalf("the app's reactions: %d edits in %q", edits, tt.Texts())
	}
	for name, bad := range map[string]chat.Reaction{"negative": {ID: "a", Emoji: "love", Count: -1}, "mine at zero": {ID: "a", Emoji: "love", Mine: true}, "no such emoji": {ID: "a", Emoji: "nope", Count: 1}} {
		mustPanic(t, name, func() {
			view(t, 300, 100, uitest.Options{}, func() {
				chat.Reactions("R", ui.NewSignalFunc([]chat.Reaction{bad}, nil), chat.ReactionsOptions{})
			})
		})
	}
}

func TestEmojiPickerPicksByKeysAcrossCategories(t *testing.T) {
	picked := ""
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.EmojiPicker("Emoji", func(name string) { picked = name })
	})
	// A click picks the face under it: the grid's middle.
	tt.Click("Emoji")
	if picked != "dead" {
		t.Fatalf("the click picked %q", picked)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	// A row of eight below grin is angry.
	if picked != "angry" {
		t.Fatalf("picked %q", picked)
	}
	// From the last face, a shorter category starts over.
	tt.Key(0, ui.KeyEnd)
	tt.Click("ITEMS")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if picked != "coin" {
		t.Fatalf("the items tab picked %q", picked)
	}
}

func TestStickerPickerPicksBigFaces(t *testing.T) {
	picked := ""
	tt := view(t, 400, 400, uitest.Options{}, func() {
		chat.StickerPicker("Stickers", func(name string) { picked = name })
	})
	if r := tt.Find("Stickers"); r.W != 2*4*40 {
		t.Fatalf("four 40-dot stickers a row, got %v wide", r.W)
	}
	tt.Click("Stickers")
	if picked != "sleep" {
		t.Fatalf("the click picked %q", picked)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if picked != "love" {
		t.Fatalf("picked %q", picked)
	}
}

func TestMentionInputCompletesMembers(t *testing.T) {
	v, mentioned, edits := ui.NewSignal(""), "", 0
	members := ui.NewSignalFunc([]string{"Aria", "Arthur", "Brom"}, nil)
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.MentionInput("Mention", v, members, chat.MentionInputOptions{OnMention: func(m string) { mentioned = m }}).OnChange(func() { edits++ })
	})
	tt.Click("Mention")
	tt.Type("hi @ar")
	if edits != 1 {
		t.Fatalf("typing reported %d edits", edits)
	}
	tt.Find("@Aria  @Arthur")
	uitest.Set(tt, members, []string{"Aria", "Brom"})
	tt.Find("@Aria")
	uitest.Set(tt, members, []string{"Aria", "Arthur", "Brom"})
	tt.Key(0, ui.KeyTab)
	if v.Peek() != "hi @Aria " || mentioned != "Aria" || edits != 2 {
		t.Fatalf("value %q, mentioned %q, %d edits", v.Peek(), mentioned, edits)
	}
	// Past a space the word is done: nothing is suggested.
	tt.Type("ok")
	if tt.Shows("@Aria  @Arthur") {
		t.Fatal("suggestions outlived the mention")
	}
	edits = 0
	uitest.Set(tt, v, "@br")
	if !tt.Shows("@Brom") || edits != 0 {
		t.Fatalf("the app's text: %d edits in %q", edits, tt.Texts())
	}
}

func TestNotificationBellRingsOnlyWhenNewsArrives(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		n, clicks := ui.NewSignal(0), 0
		tt := view(t, 200, 100, uitest.Options{Reduce: reduce}, func() {
			chat.NotificationBell("Bell", n.Get, func() { clicks++ })
		})
		bell := tt.Find("Bell")
		rest := count(tt.Image(), int(bell.X/2), int(bell.Y/2)+5, 3, 12, pixel.Ink)
		swung := func() bool { return count(tt.Image(), int(bell.X/2), int(bell.Y/2)+5, 3, 12, pixel.Ink) != rest }
		uitest.Set(tt, n, 3)
		if swung() == reduce {
			t.Fatalf("reduce %v: the bell swung %v on news", reduce, !reduce)
		}
		tt.Advance(time.Second)
		uitest.Set(tt, n, 1)
		if swung() {
			t.Fatalf("reduce %v: fewer notes rang the bell", reduce)
		}
		tt.Click("Bell")
		if clicks != 1 {
			t.Fatal("the bell did not report its click")
		}
	}
	full := ui.NewSignal(3)
	tt := view(t, 200, 100, uitest.Options{}, func() { chat.NotificationBell("Bell", full.Get, func() {}) })
	bell := tt.Find("Bell")
	mounted := count(tt.Image(), int(bell.X/2), int(bell.Y/2)+5, 3, 12, pixel.Ink)
	tt.Advance(time.Second)
	if rest := count(tt.Image(), int(bell.X/2), int(bell.Y/2)+5, 3, 12, pixel.Ink); rest != mounted {
		t.Fatalf("the bell rang as it mounted: %d dots, %d at rest", mounted, rest)
	}
	mustPanic(t, "negative", func() {
		view(t, 100, 100, uitest.Options{}, func() { chat.NotificationBell("Bell", func() int { return -1 }, func() {}) })
	})
}

func TestCallControlsToggleAndHangUp(t *testing.T) {
	muted, camera, hung, edits := ui.NewSignal(false), ui.NewSignal(true), 0, 0
	tt := view(t, 300, 100, uitest.Options{}, func() {
		chat.CallControls("Call", muted, camera, func() { hung++ }).OnChange(func() { edits++ })
	})
	tt.Click("MUTE")
	tt.Click("CAMERA")
	tt.Click("HANG UP")
	if !muted.Peek() || camera.Peek() || hung != 1 || edits != 2 {
		t.Fatalf("muted %v, camera %v, hung up %d, %d edits", muted.Peek(), camera.Peek(), hung, edits)
	}
	r := tt.Find("MUTE")
	slash := func() int { return count(tt.Image(), int(r.X/2), int(r.Y/2), 22, 22, pixel.Bad) }
	uitest.Set(tt, muted, false)
	off := slash()
	uitest.Set(tt, muted, true)
	if slash() <= off || edits != 2 {
		t.Fatalf("the app's mute: %d then %d slash dots, %d edits", off, slash(), edits)
	}
}

func TestVoiceMeterLightsBars(t *testing.T) {
	level := ui.NewSignal(0.0)
	tt := view(t, 100, 50, uitest.Options{}, func() { chat.VoiceMeter("Voice", level, chat.VoiceMeterOptions{}) })
	for _, tc := range []struct {
		level           float64
		good, warn, hot int
	}{{0, 0, 0, 0}, {0.5, 4, 0, 0}, {1, 6, 1, 1}} {
		uitest.Set(tt, level, tc.level)
		img := tt.Image()
		// Each lit bar shows one dot on the bottom row.
		if g, w, b := count(img, 0, 11, 23, 1, pixel.Good)/2, count(img, 0, 11, 23, 1, pixel.Warn)/2, count(img, 0, 11, 23, 1, pixel.Bad)/2; g != tc.good || w != tc.warn || b != tc.hot {
			t.Fatalf("level %v lit %d, %d, %d bars", tc.level, g, w, b)
		}
	}
	for _, bad := range []float64{-0.1, 1.1, math.NaN()} {
		mustPanic(t, "level", func() {
			view(t, 100, 50, uitest.Options{}, func() { chat.VoiceMeter("Voice", bad, chat.VoiceMeterOptions{}) })
		})
	}
}

func TestAttachmentChipSizesAndRemoves(t *testing.T) {
	removed := 0
	tt := view(t, 500, 200, uitest.Options{}, func() {
		for _, f := range []struct {
			name string
			size int64
		}{{"map.png", 2_516_582}, {"song.mp3", 12 << 20}, {"a.txt", 812}, {"b.bin", 1024}} {
			chat.AttachmentChip(f.name, f.size, chat.AttachmentChipOptions{OnRemove: func() { removed++ }})
		}
	})
	for _, s := range []string{"2.4 MB", "12 MB", "812 B", "1.0 KB"} {
		tt.Find(s)
	}
	tt.Click("REMOVE a.txt")
	if removed != 1 {
		t.Fatal("× did not remove")
	}
}

func TestLinkPreviewOpensItsURL(t *testing.T) {
	clicks := 0
	tt := view(t, 500, 200, uitest.Options{}, func() {
		chat.LinkPreview("https://example.com/a", "A long title that wraps over two lines here", "example.com", chat.LinkPreviewOptions{OnClick: func() { clicks++ }})
	})
	r := tt.Find("A long title that wraps over two lines here")
	if r.H < 2*44 {
		t.Fatalf("a two-line title needs room for the site: %v high", r.H)
	}
	tt.Click("A long title that wraps over two lines here")
	tt.Key(0, ui.KeyEnter)
	if got := tt.OpenedURLs(); len(got) != 2 || got[0] != "https://example.com/a" {
		t.Fatalf("opened %q", got)
	}
	if clicks != 2 {
		t.Fatalf("%d clicks reported", clicks)
	}
}

func TestPollMovesYourVote(t *testing.T) {
	opts := ui.NewSignalFunc([]chat.PollOption{{ID: "m", Text: "Mage", Votes: 2}, {ID: "k", Text: "Knight", Votes: 1}}, nil)
	mine, voted, edits := ui.NewSignal(""), "", 0
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.Poll("Class?", opts, mine, chat.PollOptions{OnVote: func(id string) { voted = id }}).OnChange(func() { edits++ })
	})
	tt.Click("Knight, 1")
	if mine.Peek() != "k" || opts.Peek()[1].Votes != 2 || voted != "k" || edits != 1 {
		t.Fatalf("first vote: mine %q, %+v", mine.Peek(), opts.Peek())
	}
	tt.Click("Mage, 2")
	if mine.Peek() != "m" || opts.Peek()[0].Votes != 3 || opts.Peek()[1].Votes != 1 || edits != 2 {
		t.Fatalf("moved vote: mine %q, %+v", mine.Peek(), opts.Peek())
	}
	voted = ""
	tt.Click("Mage, 3")
	if voted != "" || opts.Peek()[0].Votes != 3 || edits != 2 {
		t.Fatal("voting again for your choice counted twice")
	}
	tt.Find("4 VOTES")
	uitest.Set(tt, opts, []chat.PollOption{{ID: "m", Text: "Mage", Votes: 9}, {ID: "k", Text: "Knight", Votes: 1}})
	tt.Find("Mage, 9")
	tt.Find("10 VOTES")
	if edits != 2 {
		t.Fatalf("the app's votes: %d edits", edits)
	}
	// The only vote moves off and back.
	uitest.Set(tt, mine, "k")
	uitest.Set(tt, opts, []chat.PollOption{{ID: "m", Text: "Mage"}, {ID: "k", Text: "Knight", Votes: 1}})
	tt.Click("Mage, 0")
	tt.Click("Knight, 0")
	if mine.Peek() != "k" || opts.Peek()[0].Votes != 0 || opts.Peek()[1].Votes != 1 {
		t.Fatalf("the only vote: mine %q, %+v", mine.Peek(), opts.Peek())
	}
	uitest.MustPanic(t, `chat: Poll "Twins" duplicate key a (keys must be unique)`, func() {
		view(t, 300, 100, uitest.Options{}, func() {
			chat.Poll("Twins", ui.NewSignalFunc([]chat.PollOption{{ID: "a"}, {ID: "a"}}, nil), ui.NewSignal(""), chat.PollOptions{})
		})
	})
	mustPanic(t, "lone option", func() {
		view(t, 300, 100, uitest.Options{}, func() {
			chat.Poll("Q", ui.NewSignalFunc(opts.Peek()[:1], nil), ui.NewSignal(""), chat.PollOptions{})
		})
	})
}
