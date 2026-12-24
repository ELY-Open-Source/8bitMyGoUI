package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var mailEntries = []Entry{
	{334, "MemberList", "成员列表", "chat", "Who is around, who is away, who logged off for dinner.", demoMemberList},
	{335, "UserCard", "用户卡", "chat", "A face, a name, a title and things to do with them.", demoUserCard},
	{336, "Mailbox", "信箱", "chat", "Closed envelopes are new. Enter opens one.", demoMailbox},
	{337, "MailReader", "读信", "chat", "Who, what, when; then the letter itself.", demoMailReader},
	{338, "Letter", "信笺", "chat", "Parchment with worn, dithered edges and a signature.", demoLetter},
	{339, "NotificationBell", "通知铃", "chat", "Rings in steps when news arrives. Click to read it all.", demoNotificationBell},
	{340, "CallControls", "通话控制", "chat", "Mute, camera, and the big red button.", demoCallControls},
	{341, "VoiceMeter", "语音电平", "chat", "Green when you talk, red when you shout.", demoVoiceMeter},
	{342, "AttachmentChip", "附件", "chat", "A file's icon, name and size; × takes it off.", demoAttachmentChip},
	{343, "LinkPreview", "链接预览", "chat", "Title, site and a thumbnail to come. A click opens it.", demoLinkPreview},
	{344, "Poll", "投票", "chat", "Click to vote; click another to change your mind.", demoPoll},
	{345, "StickerPicker", "贴纸选择", "chat", "Big faces for big feelings.", demoStickerPicker},
}

// mailbag is the demo inbox.
func mailbag(now time.Time) []chat.Mail {
	return []chat.Mail{
		{ID: "rank", From: "The Guild", Subject: "Your rank went up!", Body: "Congratulations, adventurer. Collect your new badge at the front desk.", At: now.Add(-time.Hour)},
		{ID: "boss", From: "Aria", Subject: "Re: boss fight", Body: "Same time tomorrow? Bring more potions this time.", At: now.Add(-3 * time.Hour)},
		{ID: "sale", From: "Shopkeeper", Subject: "Sale on shields", Body: "Two for one, today only.", At: now.Add(-26 * time.Hour), Read: true},
	}
}

func demoMemberList(log func(string)) {
	chat.MemberList("Members", []chat.Member{{ID: "Aria", Name: "Aria", Status: display.Online}, {ID: "Brom", Name: "Brom", Status: display.Away},
		{ID: "Mittens", Name: "Mittens", Status: display.Busy}, {ID: "Arthur", Name: "Arthur", Status: display.Offline}, {ID: "Old Sage", Name: "Old Sage", Status: display.Offline}}, chat.MemberListOptions{})
}

func demoUserCard(log func(string)) {
	actions := []input.Option{{ID: "MESSAGE", Label: "MESSAGE"}, {ID: "INVITE", Label: "INVITE"}}
	chat.UserCard("Aria", chat.UserCardOptions{Title: "Level 12 Mage", Actions: actions, OnAction: log})
}

func demoMailbox(log func(string)) {
	mails := ui.NewSignalFunc(mailbag(ui.Current().Now()), nil)
	mail, last := ui.NewSignal(""), ""
	subject := func(id string) string {
		return mails.Peek()[slices.IndexFunc(mails.Peek(), func(m chat.Mail) bool { return m.ID == id })].Subject
	}
	box := chat.Mailbox("Inbox", mails, mail, chat.MailboxOptions{OnOpen: func(id string) { log("opened " + subject(id)) }})
	// Reading is a change too; only new choices log.
	box.OnChange(func() {
		if id := mail.Peek(); id != last {
			last = id
			log("mail " + subject(id))
		}
	})
}

func demoMailReader(log func(string)) {
	chat.MailReader(mailbag(ui.Current().Now())[0], chat.MailReaderOptions{})
}

func demoLetter(log func(string)) {
	chat.Letter("Dear hero, the cave is colder than it looks. Wear the red scarf. Come home for supper.", chat.LetterOptions{Signature: "Grandpa"})
}

func demoNotificationBell(log func(string)) {
	k := pixel.K()
	news := ui.NewSignal(0)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		chat.NotificationBell("Notifications", news.Get, func() {
			news.Set(0)
			log("all read")
		})
		input.Button("NEWS!", func() {
			news.Set(news.Peek() + 1)
			log(fmt.Sprintf("%d new", news.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoCallControls(log func(string)) {
	muted, camera := ui.NewSignal(false), ui.NewSignal(true)
	call := chat.CallControls("Call", muted, camera, func() { log("hung up") })
	call.OnChange(func() { log(fmt.Sprintf("muted %v, camera %v", muted.Peek(), camera.Peek())) })
}

func demoVoiceMeter(log func(string)) {
	k := pixel.K()
	level := ui.NewSignal(0.6)
	ui.Row().Style(style.Gap(k.D(8)), style.Align(style.Center)).Children(func() {
		chat.VoiceMeter("Voice", level, chat.VoiceMeterOptions{})
		input.Slider("Level", level, input.SliderOptions{}).OnChange(func() { log(fmt.Sprintf("level %.2f", level.Peek())) })
	})
}

func demoAttachmentChip(log func(string)) {
	k := pixel.K()
	all := []string{"world-map.png", "battle-theme.mp3", "notes.txt"}
	files := ui.NewSignalFunc(all, nil)
	sizes := map[string]int64{"world-map.png": 2_516_582, "battle-theme.mp3": 4_404_019, "notes.txt": 812}
	ui.Column().Style(style.Gap(k.D(3)), style.Align(style.Start)).Children(func() {
		// Keys keep each chip's state as earlier ones go.
		pixel.For(files, func(f string) string { return f }, func(f string) {
			chat.AttachmentChip(f, sizes[f], chat.AttachmentChipOptions{OnRemove: func() {
				files.Set(slices.DeleteFunc(slices.Clone(files.Peek()), func(x string) bool { return x == f }))
				log("removed " + f)
			}})
		})
		pixel.Show(func() bool { return len(files.Get()) == 0 }, func() {
			input.Button("RESTORE", func() {
				files.Set(all)
				log("restored")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

func demoLinkPreview(log func(string)) {
	chat.LinkPreview("https://mygo.egoist.dev/docs/ui", "MyGo UI: native widgets, written in Go", "mygo.egoist.dev",
		chat.LinkPreviewOptions{OnClick: func() { log("opened mygo.egoist.dev") }})
}

func demoPoll(log func(string)) {
	polls := ui.NewSignalFunc([]chat.PollOption{{ID: "Mage", Text: "Mage", Votes: 4}, {ID: "Knight", Text: "Knight", Votes: 6}, {ID: "Rogue", Text: "Rogue", Votes: 3}, {ID: "Bard", Text: "Bard", Votes: 1}}, nil)
	vote := ui.NewSignal("Knight")
	chat.Poll("Best class for the dungeon?", polls, vote, chat.PollOptions{OnVote: func(id string) { log("voted " + id) }})
}

func demoStickerPicker(log func(string)) {
	chat.StickerPicker("Stickers", func(name string) { log("sticker " + name) })
}
