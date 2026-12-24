package chat_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

func TestChatListBadgesAndChooses(t *testing.T) {
	convs := []chat.Conversation{{ID: "a", Name: "Aria", Last: "Ready?", Unread: 2}, {ID: "b", Name: "Brom", Last: "Snacks."}, {ID: "g", Name: "Guild", Last: "Raid at eight", Unread: 120}}
	sel, changed, submitted := ui.NewSignal("a"), 0, ""
	tt := view(t, 500, 300, uitest.Options{}, func() {
		chat.ChatList("Chats", convs, sel, chat.ChatListOptions{OnSubmit: func(id string) { submitted = id }}).OnChange(func() { changed++ })
	})
	tt.Find("2")
	tt.Find("99+")
	tt.Click("Brom")
	if sel.Peek() != "b" || changed != 1 {
		t.Fatalf("clicking Brom chose %q, changed %d", sel.Peek(), changed)
	}
	// The chosen row is Face, readable in any palette.
	if r := tt.Find("Brom"); count(tt.Image(), int(r.X/2)+30, int(r.Y/2), 40, 8, pixel.Face) < 200 || count(tt.Image(), int(r.X/2)+30, int(r.Y/2), 40, 8, pixel.AccentLit) != 0 {
		t.Fatal("the chosen row is not Face")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "g" || submitted != "g" {
		t.Fatalf("Down and Enter: row %q, submitted %q", sel.Peek(), submitted)
	}
	// Rows are named; typing a name chooses its row.
	tt.Find("Aria: Ready?, 2 UNREAD")
	tt.Key(0, ui.KeyB)
	if sel.Peek() != "b" {
		t.Fatalf("typing b chose row %q", sel.Peek())
	}
	changed = 0
	uitest.Set(tt, sel, "a")
	if r := tt.Find("Aria: Ready?, 2 UNREAD"); count(tt.Image(), int(r.X/2)+40, int(r.Y/2)+1, 40, 8, pixel.Face) < 200 || changed != 0 {
		t.Fatalf("the app's choice: changed %d", changed)
	}
	mustPanic(t, "unread", func() {
		view(t, 300, 200, uitest.Options{}, func() {
			chat.ChatList("Chats", []chat.Conversation{{ID: "a", Unread: -1}}, ui.NewSignal(""), chat.ChatListOptions{})
		})
	})
}

func TestChannelListMarksUnread(t *testing.T) {
	chans := []chat.Channel{{ID: "g", Name: "general", Unread: true}, {ID: "q", Name: "quests"}}
	// None is chosen, so no ▶ adds its Accent.
	sel, changed := ui.NewSignal(""), 0
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.ChannelList("Channels", chans, sel, chat.ChannelListOptions{}).OnChange(func() { changed++ })
	})
	unread, read := tt.Find("general, NEW MESSAGES"), tt.Find("quests")
	// Unread channels get an Accent dot; read ones are Faint.
	img := tt.Image()
	if count(img, int(unread.X/2), int(unread.Y/2), int(unread.W/2), 16, pixel.Accent) == 0 || count(img, int(read.X/2), int(read.Y/2), int(read.W/2), 16, pixel.Accent) != 0 {
		t.Fatal("only unread channels carry a dot")
	}
	if count(img, int(read.X/2), int(read.Y/2), 40, 16, pixel.Faint) == 0 {
		t.Fatal("a read channel is Faint")
	}
	uitest.Set(tt, sel, "q")
	if r := tt.Find("quests"); count(tt.Image(), int(r.X/2)+60, int(r.Y/2)+1, 40, 8, pixel.Face) < 200 || changed != 0 {
		t.Fatalf("the app's choice: changed %d", changed)
	}
	tt.Click("general, NEW MESSAGES")
	if sel.Peek() != "g" || changed != 1 {
		t.Fatalf("chose %q, changed %d", sel.Peek(), changed)
	}
}

func TestMemberListGroupsByPresence(t *testing.T) {
	members := ui.NewSignalFunc([]chat.Member{{ID: "a", Name: "Ari", Status: display.Offline}, {ID: "b", Name: "Bo", Status: display.Busy}, {ID: "c", Name: "Cy", Status: display.Online}}, nil)
	tt := view(t, 400, 300, uitest.Options{}, func() {
		chat.MemberList("Members", members, chat.MemberListOptions{})
	})
	on, off := tt.Find("ONLINE · 2"), tt.Find("OFFLINE · 1")
	if bo, ari := tt.Find("Bo"), tt.Find("Ari"); !(on.Y < bo.Y && bo.Y < off.Y && off.Y < ari.Y) {
		t.Fatal("online members come first, each under its heading")
	}
	tt.Find("BUSY")
	uitest.Set(tt, members, []chat.Member{{ID: "a", Name: "Ari", Status: display.Online}})
	tt.Find("ONLINE · 1")
	if tt.Shows("OFFLINE · 1") || tt.Shows("Bo") {
		t.Fatalf("the list did not follow: %q", tt.Texts())
	}
}

func TestUserCardActions(t *testing.T) {
	clicked := ""
	tt := view(t, 400, 200, uitest.Options{}, func() {
		chat.UserCard("Aria", chat.UserCardOptions{Title: "Mage", Actions: []input.Option{{ID: "m", Label: "MESSAGE"}, {ID: "i", Label: "INVITE"}}, OnAction: func(id string) { clicked = id }})
	})
	tt.Find("Mage")
	tt.Click("INVITE")
	if clicked != "i" {
		t.Fatalf("INVITE reported %q", clicked)
	}
}

func TestMailboxOpensMail(t *testing.T) {
	mails := ui.NewSignalFunc([]chat.Mail{{ID: "g", From: "Guild", Subject: "Rank up", At: uitest.Start}, {ID: "s", From: "Shop", Subject: "Sale", At: uitest.Start, Read: true}}, nil)
	sel, opened, changed := ui.NewSignal(""), "", 0
	tt := view(t, 500, 300, uitest.Options{}, func() {
		chat.Mailbox("Inbox", mails, sel, chat.MailboxOptions{OnOpen: func(id string) { opened = id }}).OnChange(func() { changed++ })
	})
	tt.Click("Guild: Rank up, NEW MESSAGES")
	if sel.Peek() != "g" || changed != 1 {
		t.Fatalf("chose %q, changed %d", sel.Peek(), changed)
	}
	tt.Key(0, ui.KeyEnter)
	if opened != "g" || !mails.Peek()[0].Read || changed != 2 {
		t.Fatalf("Enter opened %q, read %v, changed %d", opened, mails.Peek()[0].Read, changed)
	}
	// Open again: nothing is left to mark.
	tt.Key(0, ui.KeyEnter)
	if changed != 2 {
		t.Fatalf("a read mail changed %d", changed)
	}
	uitest.Set(tt, mails, []chat.Mail{{ID: "n", From: "Aria", Subject: "Hi", At: uitest.Start}})
	tt.Find("Aria: Hi, NEW MESSAGES")
	if changed != 2 {
		t.Fatalf("the app's mail changed %d", changed)
	}
}

func TestMailReaderAndLetter(t *testing.T) {
	m := chat.Mail{From: "Guild", Subject: "Rank up", Body: "Well done.", At: uitest.Start}
	tt := view(t, 500, 400, uitest.Options{}, func() {
		chat.MailReader(m, chat.MailReaderOptions{})
		chat.Letter("Wear the scarf.", chat.LetterOptions{Signature: "Grandpa"})
	})
	for _, s := range []string{"FROM", "Guild", "SUBJECT", "Rank up", "DATE", "2026-09-02 10:30", "Well done."} {
		tt.Find(s)
	}
	r := tt.Find("Wear the scarf. — Grandpa")
	// The parchment darkens to its rim.
	img := tt.Image()
	if count(img, int(r.X/2), int(r.Y/2)+4, 1, int(r.H/2)-8, pixel.Shade) == 0 || count(img, int(r.X/2)+10, int(r.Y/2)+30, 20, 1, pixel.Shade) != 0 {
		t.Fatal("only the letter's edge is dithered")
	}
	mustPanic(t, "narrow letter", func() {
		view(t, 100, 100, uitest.Options{}, func() { chat.Letter("x", chat.LetterOptions{Width: 30}) })
	})
}

func TestReadReceiptSentAndRead(t *testing.T) {
	later := ui.NewSignal(false)
	tt := view(t, 200, 100, uitest.Options{}, func() {
		chat.ReadReceipt(false, chat.ReadReceiptOptions{})
		chat.ReadReceipt(true, chat.ReadReceiptOptions{})
		chat.ReadReceipt(later, chat.ReadReceiptOptions{})
	})
	sent, read := tt.Find("SENT"), tt.Find("READ")
	img := tt.Image()
	if a, b := count(img, int(sent.X/2), int(sent.Y/2), 8, 5, pixel.Faint), count(img, int(read.X/2), int(read.Y/2), 8, 5, pixel.Info); b <= a || a == 0 {
		t.Fatalf("one check of %d dots, two of %d", a, b)
	}
	blue := count(tt.Image(), 0, 0, 100, 50, pixel.Info)
	uitest.Set(tt, later, true)
	if more := count(tt.Image(), 0, 0, 100, 50, pixel.Info); more <= blue {
		t.Fatalf("the receipt did not follow: %d then %d dots", blue, more)
	}
}
