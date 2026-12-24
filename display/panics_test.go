package display_test

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// panicsWith fails unless fn's panic holds every part.
func panicsWith(t *testing.T, parts []string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		for _, part := range parts {
			if r == nil || !strings.Contains(fmt.Sprint(r), part) {
				t.Errorf("panic %.200v, want %q in it", r, part)
			}
		}
	}()
	fn()
}

func shown(t *testing.T, build func()) func() {
	return func() { uitest.Open(t, 200, 200, uitest.Options{}, build) }
}

func TestPanicsOnBadInput(t *testing.T) {
	for want, build := range map[string]func(){
		`display: no emoji "nope"`:        func() { display.Emoji("nope", display.EmojiOptions{}) },
		"display: unknown Status 9":       func() { display.StatusDot(pixel.Fixed(display.Status(9)), display.StatusDotOptions{}) },
		"display: unknown Rank 9":         func() { display.Medal(9, display.MedalOptions{}) },
		"display: unknown Rarity 9":       func() { display.Gem(9, display.GemOptions{}) },
		"display: unknown Rarity 5":       func() { display.RarityFrame(5, display.RarityFrameOptions{}, hi) },
		"display: unknown Side 9":         func() { display.Bubble(display.BubbleOptions{Tail: pixel.Fixed(display.Side(9))}, hi) },
		"display: Scale 5 outside 1–4":    func() { display.Icon(icon.Star, display.IconOptions{Scale: 5}) },
		"pixel: Scale -1 is negative":     func() { display.Flag(display.FlagOptions{Scale: -1}) },
		"pixel: Picture W -1 is negative": func() { display.Picture(pixel.Fixed[image.Image](gray(1)), display.PictureOptions{W: -1}) },
	} {
		uitest.MustPanic(t, want, shown(t, build))
	}
	panicsWith(t, []string{"display: QRCode ", "too long"}, shown(t, func() { display.QRCode(string(make([]byte, 4000)), display.QRCodeOptions{}) }))
}

func TestMissingPartsPanicWithTheComponentsName(t *testing.T) {
	var text *ui.Signal[string]
	for _, c := range []struct {
		name, part string
		build      func()
	}{
		{"Avatar", "name", func() { display.Avatar(text, display.AvatarOptions{}) }},
		{"AvatarGroup", "names", func() { display.AvatarGroup((func() []string)(nil), display.AvatarGroupOptions{}) }},
		{`Badge "NEW"`, "n", func() { display.Badge(nil, display.BadgeOptions{Text: "NEW"}) }},
		{"Figure", "caption", func() { display.Figure(text, display.FigureOptions{}, hi) }},
		{`Figure "Fig. 1"`, "content", func() { display.Figure("Fig. 1", display.FigureOptions{}, nil) }},
		{`Icon "star"`, "sp", func() { display.Icon(nil, display.IconOptions{Label: "star"}) }},
		{"KeyValue", "key", func() { display.KeyValue(text, "18", display.KeyValueOptions{}) }},
		{`KeyValue "STR"`, "value", func() { display.KeyValue("STR", text, display.KeyValueOptions{}) }},
		{`Picture "pic"`, "img", func() { display.Picture(nil, display.PictureOptions{Label: "pic"}) }},
		{`Picture "pic"`, "image", func() { display.Picture(pixel.Fixed[image.Image](nil), display.PictureOptions{Label: "pic"}) }},
		{"Portrait", "name", func() { display.Portrait(text, display.PortraitOptions{}, hi) }},
		{"QRCode", "text", func() { display.QRCode(text, display.QRCodeOptions{}) }},
		{"Ribbon", "title", func() { display.Ribbon(text, display.RibbonOptions{}) }},
		{"Sprite", "sp", func() { display.Sprite(nil, display.SpriteOptions{}) }},
		{"Stamp", "text", func() { display.Stamp(text, display.StampOptions{}) }},
		{"Stat", "label", func() { display.Stat(text, "7", display.StatOptions{}) }},
		{`Stat "HP"`, "value", func() { display.Stat("HP", text, display.StatOptions{}) }},
		{`StatusDot "Brom"`, "status", func() { display.StatusDot(nil, display.StatusDotOptions{Label: "Brom"}) }},
		{"Tag", "label", func() { display.Tag(text, display.TagOptions{}) }},
		{"Trophy", "plaque", func() { display.Trophy(text, display.TrophyOptions{}) }},
	} {
		uitest.MustPanic(t, "display: "+c.name+" requires non-nil "+c.part, shown(t, c.build))
	}
}

func TestSlotsOutsideThePalettePanic(t *testing.T) {
	const bad = pixel.Slot(pixel.Slots)
	for name, build := range map[string]func(){
		`Badge "NEW"`:     func() { display.Badge(pixel.Fixed(0), display.BadgeOptions{Text: "NEW", Slot: bad}) },
		"Bubble":          func() { display.Bubble(display.BubbleOptions{Fill: bad}, hi) },
		`Figure "Fig. 1"`: func() { display.Figure("Fig. 1", display.FigureOptions{Slot: bad}, hi) },
		`Flag "red"`:      func() { display.Flag(display.FlagOptions{Label: "red", Slot: bad}) },
		"Icon":            func() { display.Icon(icon.Star, display.IconOptions{Slot: bad}) },
		`KeyValue "STR"`:  func() { display.KeyValue("STR", "18", display.KeyValueOptions{Slot: bad}) },
		`Ribbon "STAGE"`:  func() { display.Ribbon("STAGE", display.RibbonOptions{Slot: bad}) },
		"Sprite":          func() { display.Sprite(icon.Star, display.SpriteOptions{Slot: bad}) },
		`Stamp "VOID"`:    func() { display.Stamp("VOID", display.StampOptions{Slot: bad}) },
		`Tag "fire"`:      func() { display.Tag("fire", display.TagOptions{Slot: bad}) },
	} {
		uitest.MustPanic(t, "display: "+name+" invalid slot 16 (0 to 15)", shown(t, build))
	}
}

func TestSpriteChecksItsFPSBeforeItDraws(t *testing.T) {
	for _, fps := range []int{3, 16} {
		uitest.MustPanic(t, fmt.Sprintf(`display: Sprite "star" invalid fps %d (4 to 15)`, fps), shown(t, func() {
			// Hidden, it never draws.
			display.Sprite(icon.Star, display.SpriteOptions{FPS: fps, Label: "star"}).Hidden(true)
		}))
	}
}

// v0.8.3 took nil children for none.
func TestFramesTakeNoChildren(t *testing.T) {
	shown(t, func() {
		display.Bubble(display.BubbleOptions{}, nil)
		display.RarityFrame(display.Rare, display.RarityFrameOptions{}, nil)
		display.Portrait("Brom", display.PortraitOptions{}, nil)
	})()
}
