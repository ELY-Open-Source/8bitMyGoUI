package gallery

import (
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/8bitMyGoUI/chat"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chatEntries = []Entry{
	{321, "SpeechBubble", "聊天气泡", "chat", "Their words on the left, yours on the right, tails pointing home.", demoSpeechBubble},
	{322, "ChatLog", "聊天记录", "chat", "Scrolls with the talk; at the end, it stays at the end.", demoChatLog},
	{323, "Composer", "输入栏", "chat", "Enter sends, Shift+Enter breaks the line. SEND ▶ works too.", demoComposer},
	{324, "TypingIndicator", "正在输入", "chat", "Three dots hop while someone types. Suspense!", demoTypingIndicator},
	{325, "ChatList", "会话列表", "chat", "Who said what last, and how much you missed.", demoChatList},
	{326, "ReadReceipt", "已读标记", "chat", "One check: sent. Two checks: seen. No excuses.", demoReadReceipt},
	{327, "Reactions", "表情回应", "chat", "Click a chip to add your face to the pile, again to take it back.", demoReactions},
	{328, "EmojiPicker", "表情选择", "chat", "Faces, the world and loot, eight to a row.", demoEmojiPicker},
	{329, "MentionInput", "提及输入", "chat", "Type @ and a few letters; Tab finishes the name.", demoMentionInput},
	{330, "DateSeparator", "日期分隔", "chat", "TODAY, YESTERDAY, then plain dates. Turns over at midnight.", demoDateSeparator},
	{331, "UnreadDivider", "未读分隔", "chat", "Everything under the red line is news.", demoUnreadDivider},
	{332, "SystemMessage", "系统消息", "chat", "Announcements from the game itself.", demoSystemMessage},
	{333, "ChannelList", "频道列表", "chat", "Bright channels with a dot have something new.", demoChannelList},
}

// party talk, before anyone says hi.
func talk(now time.Time) []chat.Message {
	return []chat.Message{
		{From: "Aria", Text: "Ready for the boss?", At: now.Add(-6 * time.Minute)},
		{From: "You", Text: "Potions packed. Lead the way!", At: now.Add(-5 * time.Minute), Mine: true},
		{From: "Brom", Text: "I brought snacks.", At: now.Add(-4 * time.Minute)},
	}
}

func demoSpeechBubble(log func(string)) {
	k := pixel.K()
	msgs := talk(ui.Current().Now())
	ui.Column().Style(style.Width(k.D(220)), style.Gap(k.D(4))).Children(func() {
		chat.SpeechBubble(msgs[0], chat.SpeechBubbleOptions{})
		chat.SpeechBubble(msgs[1], chat.SpeechBubbleOptions{})
	})
}

func demoChatLog(log func(string)) {
	k, c := pixel.K(), ui.Current()
	// A message's place is its ID: the talk only grows.
	msgs := ui.NewSignalFunc(talk(c.Now()), nil)
	places := func() []int {
		out := make([]int, len(msgs.Get()))
		for i := range out {
			out[i] = i
		}
		return out
	}
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		chat.ChatLog("Party chat", chat.ChatLogOptions{Height: 120}, func() {
			chat.DateSeparator(c.Now(), chat.DateSeparatorOptions{Width: 190})
			chat.SystemMessage("BROM HAS JOINED", chat.SystemMessageOptions{})
			pixel.For(places, func(i int) int { return i }, func(i int) {
				if i == 2 {
					chat.UnreadDivider(chat.UnreadDividerOptions{Width: 190})
				}
				chat.SpeechBubble(msgs.Peek()[i], chat.SpeechBubbleOptions{Width: 120})
			})
		})
		input.Button("SAY HI", func() {
			n := len(msgs.Peek())
			msgs.Set(append(slices.Clone(msgs.Peek()), chat.Message{From: "Mittens", Text: fmt.Sprintf("Mew #%d!", n), At: c.Now()}))
			log(fmt.Sprintf("%d messages", n+1))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoComposer(log func(string)) {
	draft := ui.NewSignal("")
	// Counts, not words: logs never hold what was typed.
	box := chat.Composer("Message", draft, func(sent string) {
		log(fmt.Sprintf("sent %d letters", utf8.RuneCountInString(sent)))
	}, chat.ComposerOptions{Placeholder: "Say something…"})
	box.OnChange(func() { log(fmt.Sprintf("draft of %d letters", utf8.RuneCountInString(draft.Peek()))) })
}

func demoTypingIndicator(log func(string)) {
	chat.TypingIndicator("Aria", chat.TypingIndicatorOptions{})
}

func demoChatList(log func(string)) {
	convs := []chat.Conversation{{ID: "Aria", Name: "Aria", Last: "Ready for the boss?", Unread: 2}, {ID: "Brom", Name: "Brom", Last: "I brought snacks."},
		{ID: "Guild Hall", Name: "Guild Hall", Last: "Raid at eight. Bring torches.", Unread: 12}, {ID: "Mittens", Name: "Mittens", Last: "Mew."}}
	conv := ui.NewSignal("Aria")
	list := chat.ChatList("Chats", convs, conv, chat.ChatListOptions{OnSubmit: func(id string) { log("open " + id) }})
	list.OnChange(func() { log("chat with " + conv.Peek()) })
}

func demoReadReceipt(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(10)), style.Align(style.Center)).Children(func() {
		for _, r := range []struct {
			read bool
			text string
		}{{false, "sent"}, {true, "read"}} {
			ui.Row().Style(style.Gap(k.D(3)), style.Align(style.Center)).Children(func() {
				chat.ReadReceipt(r.read, chat.ReadReceiptOptions{Scale: 2})
				pixel.Text(r.text, pixel.TextOptions{Slot: pixel.Faint})
			})
		}
	})
}

func demoReactions(log func(string)) {
	rs := ui.NewSignalFunc([]chat.Reaction{{ID: "love", Emoji: "love", Count: 3}, {ID: "laugh", Emoji: "laugh", Count: 1, Mine: true}, {ID: "fire", Emoji: "fire", Count: 5}}, nil)
	chat.Reactions("Reactions", rs, chat.ReactionsOptions{OnToggle: func(id string) {
		re := rs.Peek()[slices.IndexFunc(rs.Peek(), func(r chat.Reaction) bool { return r.ID == id })]
		log(fmt.Sprintf("%s: %d, yours %v", re.Emoji, re.Count, re.Mine))
	}})
}

func demoEmojiPicker(log func(string)) {
	chat.EmojiPicker("Emoji", func(name string) { log("picked " + name) })
}

func demoMentionInput(log func(string)) {
	text := ui.NewSignal("")
	box := chat.MentionInput("Mention", text, []string{"Aria", "Arthur", "Brom", "Mittens"}, chat.MentionInputOptions{Placeholder: "Try @ar",
		OnMention: func(member string) { log("mentioned " + member) },
		OnSubmit:  func(sent string) { log(fmt.Sprintf("sent %d letters", utf8.RuneCountInString(sent))) },
	})
	box.OnChange(func() { log(fmt.Sprintf("text of %d letters", utf8.RuneCountInString(text.Peek()))) })
}

func demoDateSeparator(log func(string)) {
	k := pixel.K()
	now := ui.Current().Now()
	ui.Column().Style(style.Gap(k.D(4))).Children(func() {
		for _, d := range []int{0, -1, -40} {
			chat.DateSeparator(now.AddDate(0, 0, d), chat.DateSeparatorOptions{})
		}
	})
}

func demoUnreadDivider(log func(string)) {
	chat.UnreadDivider(chat.UnreadDividerOptions{})
}

func demoSystemMessage(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Width(k.D(200)), style.Gap(k.D(4))).Children(func() {
		chat.SystemMessage("PLAYER 2 HAS JOINED", chat.SystemMessageOptions{})
		chat.SystemMessage("The tavern is now open", chat.SystemMessageOptions{Slot: pixel.Good})
	})
}

func demoChannelList(log func(string)) {
	chans := []chat.Channel{{ID: "general", Name: "general", Unread: true}, {ID: "quests", Name: "quests"}, {ID: "trading", Name: "trading", Unread: true}, {ID: "off-topic", Name: "off-topic"}}
	channel := ui.NewSignal("general")
	list := chat.ChannelList("Channels", chans, channel, chat.ChannelListOptions{OnSubmit: func(id string) { log("open # " + id) }})
	list.OnChange(func() { log("# " + channel.Peek()) })
}
