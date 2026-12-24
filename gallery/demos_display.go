package gallery

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var displayEntries = []Entry{
	{41, "Icon", "图标", "display", "A sprite in one ink slot at ×1 to ×4, named for screen readers or hidden.", demoIcon},
	{42, "Sprite", "精灵", "display", "A multi-slot sprite that plays its frames and can face the other way.", demoSprite},
	{43, "Picture", "像素图", "display", "Any image reduced to the palette with Bayer dither. Press P: it recolors.", demoPicture},
	{44, "Avatar", "头像", "display", "A face built from a name: skin, hair, eyes, mouth and background.", demoAvatar},
	{45, "AvatarGroup", "头像组", "display", "Overlapping faces and a chip for the rest.", demoAvatarGroup},
	{46, "Badge", "角标", "display", "A count or a word in a notched pill; counts stop at 99+.", demoBadge},
	{47, "Tag", "标签", "display", "A chip with text, an icon and a remove box.", demoTag},
	{48, "StatusDot", "状态点", "display", "Online, away, busy or offline; a live online dot blinks.", demoStatusDot},
	{49, "Medal", "勋章", "display", "Gold, silver and bronze on ribbons, rank on the face.", demoMedal},
	{50, "Trophy", "金杯", "display", "A gold cup over an engraved plaque.", demoTrophy},
	{51, "Stat", "数据", "display", "A big value, its label and a change up or down.", demoStat},
	{52, "KeyValue", "键值", "display", "A label and a value joined by a dotted leader.", demoKeyValue},
	{53, "Portrait", "立绘框", "display", "A character in a frame over a nameplate.", demoPortrait},
	{54, "Ribbon", "绶带", "display", "A title banner with folded, notched tails.", demoRibbon},
	{55, "Stamp", "印章", "display", "A rubber stamp whose border wore unevenly.", demoStamp},
	{56, "Emoji", "表情", "display", "Sixteen faces placed dot by dot.", demoEmoji},
	{57, "Flag", "旗帜", "display", "A flag on a pole, waving in steps.", demoFlag},
	{58, "Gem", "宝石", "display", "A cut gem for each rarity, with a stepped sparkle.", demoGem},
	{59, "RarityFrame", "稀有度框", "display", "A border by rarity; a legendary one carries a running glint.", demoRarityFrame},
	{60, "Bubble", "气泡", "display", "A speech bubble with its tail on any side.", demoBubble},
	{61, "Swatch", "色板", "display", "The sixteen slots of the palette in use, by name.", demoSwatch},
	{62, "Placeholder", "占位图", "display", "A dithered box with a cross and its size, for art to come.", demoPlaceholder},
	{63, "Figure", "插图", "display", "Content over a caption in Faint.", demoFigure},
	{64, "QRCode", "二维码", "display", "A scannable QR code in the darkest and lightest slots.", demoQRCode},
	{65, "Signpost", "路牌", "display", "A post with up to three boards. Each board is a button.", demoSignpost},
}

// sunset is a smooth picture for Picture to reduce.
var sunset = func() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 96, 64))
	for y := range 64 {
		for x := range 96 {
			t := float64(y) / 63
			c := color.RGBA{uint8(250 - 120*t), uint8(170 - 120*t), uint8(90 + 90*t), 255}
			if dx, dy := float64(x-60), float64(y-34); dx*dx+dy*dy < 14*14 {
				c = color.RGBA{255, 220, 120, 255}
			}
			if float64(y) > 44+6*math.Sin(float64(x)/9) {
				c = color.RGBA{50, 40, 70, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}()

func demoIcon(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.End)).Children(func() {
		for sc := 1; sc <= 4; sc++ {
			display.Icon(icon.Heart, display.IconOptions{Slot: pixel.Bad, Scale: sc, Label: fmt.Sprintf("heart ×%d", sc)})
		}
	})
}

func demoSprite(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12))).Children(func() {
		display.Sprite(slime, display.SpriteOptions{Scale: 3, FPS: 4, Label: "slime"})
		display.Sprite(slime, display.SpriteOptions{Scale: 3, FPS: 4, Mirror: true, Label: "slime, mirrored"})
	})
}

func demoPicture(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.End)).Children(func() {
		display.Picture(pixel.Fixed(sunset), display.PictureOptions{Label: "sunset"})
		display.Picture(pixel.Fixed(sunset), display.PictureOptions{W: 48, H: 32, Label: "small sunset"})
	})
}

var party = []string{"Aria", "Brom", "Cass", "Dax", "Eve", "Finn", "Gus"}

func demoAvatar(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6))).Children(func() {
		for _, n := range party[:5] {
			display.Avatar(n, display.AvatarOptions{Scale: 2})
		}
		display.Avatar("Sunny", display.AvatarOptions{Scale: 2, Picture: pixel.Fixed(sunset)})
	})
}

func demoAvatarGroup(log func(string)) {
	display.AvatarGroup(party, display.AvatarGroupOptions{Scale: 2})
}

func demoBadge(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
		for _, n := range []int{3, 42, 128} {
			display.Badge(pixel.Fixed(n), display.BadgeOptions{})
		}
		display.Badge(pixel.Fixed(0), display.BadgeOptions{Text: "NEW", Slot: pixel.Good})
		display.Badge(pixel.Fixed(0), display.BadgeOptions{Text: "HOT", Slot: pixel.Warn})
	})
}

func demoTag(log func(string)) {
	k := pixel.K()
	type tag struct {
		id   int
		name string
	}
	start := []tag{{1, "fire"}, {2, "ice"}, {3, "thunder"}, {4, "wind"}}
	tags := ui.NewSignalFunc(start, nil)
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(k.D(4))).Children(func() {
			pixel.For(tags, func(t tag) int { return t.id }, func(t tag) {
				display.Tag(t.name, display.TagOptions{Icon: icon.Sparkle, Removable: true, OnRemove: func() {
					tags.Set(slices.DeleteFunc(slices.Clone(tags.Peek()), func(o tag) bool { return o.id == t.id }))
					log("removed " + t.name)
				}})
			})
			display.Tag("locked", display.TagOptions{Icon: icon.Lock, Removable: true}).Disabled(true)
		})
		input.Button("RESET", func() {
			tags.Set(start)
			log("tags reset")
		}, input.ButtonOptions{})
	})
}

func demoStatusDot(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		for i, st := range []display.Status{display.Online, display.Away, display.Busy, display.Offline} {
			ui.Row().Style(s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
				display.StatusDot(pixel.Fixed(st), display.StatusDotOptions{Live: true})
				pixel.Text([]string{"Player 1", "Player 2", "Player 3", "Player 4"}[i], pixel.TextOptions{})
			})
		}
	})
}

func demoMedal(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(10))).Children(func() {
		for _, r := range []display.Rank{display.Gold, display.Silver, display.Bronze} {
			display.Medal(r, display.MedalOptions{Scale: 2})
		}
	})
}

func demoTrophy(log func(string)) {
	display.Trophy("Champion 2026", display.TrophyOptions{Scale: 2})
}

func demoStat(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(24))).Children(func() {
		display.Stat("SCORE", "42,000", display.StatOptions{Delta: pixel.Fixed("12%")})
		display.Stat("LIVES", "2", display.StatOptions{Delta: pixel.Fixed("1"), Down: pixel.Fixed(true)})
	})
}

func demoKeyValue(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Width(k.D(160)), s.Gap(k.D(2))).Children(func() {
		for _, kv := range [][2]string{{"STR", "18"}, {"DEX", "12"}, {"INT", "7"}, {"LUCK", "99"}} {
			display.KeyValue(kv[0], kv[1], display.KeyValueOptions{})
		}
	})
}

func demoPortrait(log func(string)) {
	display.Portrait("Sir Brom", display.PortraitOptions{Size: 48}, func() {
		display.Avatar("Brom", display.AvatarOptions{Scale: 3})
	})
}

func demoRibbon(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(6))).Children(func() {
		display.Ribbon("STAGE 1-1", display.RibbonOptions{})
		display.Ribbon("BONUS ROUND", display.RibbonOptions{Slot: pixel.Info})
	})
}

func demoStamp(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(10))).Children(func() {
		display.Stamp("APPROVED", display.StampOptions{Slot: pixel.Good, Seed: 3})
		display.Stamp("VOID", display.StampOptions{Seed: 9})
	})
}

func demoEmoji(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Wrap(true), s.Gap(k.D(6)), s.Width(k.D(240))).Children(func() {
		for _, name := range display.EmojiNames {
			display.Emoji(name, display.EmojiOptions{Scale: 2})
		}
	})
}

func demoFlag(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12))).Children(func() {
		display.Flag(display.FlagOptions{Scale: 2, Label: "red flag"})
		display.Flag(display.FlagOptions{Slot: pixel.Info, Scale: 2, Label: "blue flag"})
	})
}

func demoGem(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8))).Children(func() {
		for r := display.Common; r <= display.Legendary; r++ {
			display.Gem(r, display.GemOptions{Scale: 2})
		}
	})
}

func demoRarityFrame(log func(string)) {
	k := pixel.K()
	items := []string{"Stick", "Bow", "Rapier", "Dragon Lance", "Excalibur"}
	ui.Row().Style(s.Wrap(true), s.Gap(k.D(6))).Children(func() {
		for r := display.Common; r <= display.Legendary; r++ {
			display.RarityFrame(r, display.RarityFrameOptions{}, func() { pixel.Text(items[r], pixel.TextOptions{}) })
		}
	})
}

func demoBubble(log func(string)) {
	k := pixel.K()
	lines := []string{"Hey!", "Look up.", "Psst.", "Over here."}
	ui.Row().Style(s.Wrap(true), s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		for i, side := range []display.Side{display.Bottom, display.Top, display.Left, display.Right} {
			display.Bubble(display.BubbleOptions{Tail: pixel.Fixed(side)}, func() { pixel.Text(lines[i], pixel.TextOptions{}) })
		}
	})
}

func demoSwatch(log func(string)) {
	display.Swatch(display.SwatchOptions{})
}

func demoPlaceholder(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(8))).Children(func() {
		display.Placeholder(display.PlaceholderOptions{})
		display.Placeholder(display.PlaceholderOptions{W: 120, H: 40})
	})
}

func demoFigure(log func(string)) {
	display.Figure("Fig. 1 — a slime, at rest", display.FigureOptions{}, func() {
		display.Sprite(slime, display.SpriteOptions{Scale: 4, Label: "slime"})
	})
}

func demoQRCode(log func(string)) {
	display.QRCode("https://mygo.egoist.dev/docs/ui", display.QRCodeOptions{})
}

func demoSignpost(log func(string)) {
	boards := []display.Board{{ID: "town", Label: "Town"}, {ID: "dungeon", Label: "Dungeon"}, {ID: "shop", Label: "Shop"}}
	display.Signpost(boards, display.SignpostOptions{OnClick: func(id string) {
		i := slices.IndexFunc(boards, func(b display.Board) bool { return b.ID == id })
		log("to the " + boards[i].Label)
	}})
}
