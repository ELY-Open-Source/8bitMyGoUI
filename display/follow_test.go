package display_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// said is each element's role, name and box.
func said(w *uitest.Window) []string {
	var out []string
	for _, a := range w.AccessAll() {
		out = append(out, fmt.Sprint(a.Role, a.Name, a.Bounds))
	}
	return out
}

// followed counts the cases that ran.
var followed int

// follows changes a value outside: it must look made so.
func follows[T any](t *testing.T, name string, from, to T, build func(read func() T)) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		followed++
		open := func(read func() T) *uitest.Window {
			return uitest.Open(t, 500, 300, uitest.Options{Reduce: true}, func() {
				ui.Row().Style(s.Padding(20), s.Align(s.Start)).Children(func() { build(read) })
			})
		}
		v := ui.NewSignalFunc(from, nil)
		live, want := open(v.Get), open(pixel.Fixed(to))
		before := live.Image().Pix
		uitest.Set(live, v, to)
		if got := live.Image().Pix; !bytes.Equal(got, want.Image().Pix) {
			t.Error("changed from outside, it looks unlike one made with the new value")
		} else if bytes.Equal(got, before) {
			t.Error("both values look alike: the test shows nothing")
		}
		if got, want := said(live), said(want); !slices.Equal(got, want) {
			t.Errorf("it is %q, want %q", got, want)
		}
		live.Dots().Keep()
	})
}

func hi() { pixel.Text("HI", pixel.TextOptions{}) }

func TestValuesFollow(t *testing.T) {
	followed = 0
	follows(t, "avatar name", "Aria", "Dax", func(v func() string) { display.Avatar(v, display.AvatarOptions{Scale: 2}) })
	follows(t, "avatar without a name", "Aria", "", func(v func() string) { display.Avatar(v, display.AvatarOptions{}) })
	face := func(v func() image.Image) { display.Avatar("Aria", display.AvatarOptions{Picture: v}) }
	follows(t, "avatar picture", nil, rainbow(), face)
	follows(t, "avatar picture gone", rainbow(), nil, face)
	party := []string{"Aria", "Brom", "Cass", "Dax", "Eve", "Finn"}
	group := func(v func() []string) { display.AvatarGroup(v, display.AvatarGroupOptions{}) }
	follows(t, "avatar group", party[:2], party, group)
	follows(t, "avatar group emptied", party, nil, group)
	follows(t, "avatar group, joined alike", []string{"Aria, Brom"}, []string{"Aria", "Brom"}, group)
	follows(t, "avatar group, joined alike at one width", []string{"Aria, Brom", "Cass"}, []string{"Aria", "Brom, Cass"}, group)
	follows(t, "badge", 7, 128, func(v func() int) { display.Badge(v, display.BadgeOptions{}) })
	for _, to := range []display.Side{display.Top, display.Left, display.Right} {
		follows(t, "bubble tail", display.Bottom, to, func(v func() display.Side) { display.Bubble(display.BubbleOptions{Tail: v}, hi) })
	}
	follows(t, "bubble at", 0, 20, func(v func() int) {
		display.Bubble(display.BubbleOptions{At: v}, func() { pixel.Text("HI THERE", pixel.TextOptions{}) })
	})
	follows(t, "figure", "Fig. 1", "Fig. 2 — two", func(v func() string) { display.Figure(v, display.FigureOptions{}, hi) })
	follows(t, "key", "STR", "LUCK", func(v func() string) { display.KeyValue(v, "18", display.KeyValueOptions{}) })
	follows(t, "value", "9", "10,000", func(v func() string) { display.KeyValue("STR", v, display.KeyValueOptions{}) })
	// A narrow parent leaves only the least width.
	narrow := func(build func()) { ui.Column().Style(s.Width(10)).Children(build) }
	follows(t, "key in a narrow box", "STR", "LUCK", func(v func() string) {
		narrow(func() { display.KeyValue(v, "18", display.KeyValueOptions{}) })
	})
	follows(t, "value in a narrow box", "9", "10,000", func(v func() string) {
		narrow(func() { display.KeyValue("STR", v, display.KeyValueOptions{}) })
	})
	follows(t, "portrait", "Brom", "Sir Brom", func(v func() string) { display.Portrait(v, display.PortraitOptions{}, hi) })
	// Of one size, only a repaint shows these.
	follows(t, "value of one width", "18", "81", func(v func() string) { display.KeyValue("STR", v, display.KeyValueOptions{}) })
	follows(t, "key of one width", "18", "81", func(v func() string) { display.KeyValue(v, "7", display.KeyValueOptions{}) })
	follows(t, "ribbon of one width", "18", "81", func(v func() string) { display.Ribbon(v, display.RibbonOptions{}) })
	follows(t, "stamp of one width", "18", "81", func(v func() string) { display.Stamp(v, display.StampOptions{}) })
	follows(t, "badge of one width", 18, 81, func(v func() int) { display.Badge(v, display.BadgeOptions{}) })
	follows(t, "trophy of one width", "18", "81", func(v func() string) { display.Trophy(v, display.TrophyOptions{}) })
	follows(t, "QR code of one size", "HELLO", "WORLD", func(v func() string) { display.QRCode(v, display.QRCodeOptions{}) })
	follows(t, "avatar group of one size", []string{"Aria"}, []string{"Dax"}, group)
	// The longer text needs a larger code.
	follows(t, "QR code", "HELLO", "https://mygo.egoist.dev/docs/ui", func(v func() string) { display.QRCode(v, display.QRCodeOptions{}) })
	follows(t, "ribbon", "STAGE 1", "BONUS ROUND", func(v func() string) { display.Ribbon(v, display.RibbonOptions{}) })
	follows(t, "stamp", "VOID", "APPROVED", func(v func() string) { display.Stamp(v, display.StampOptions{}) })
	follows(t, "stat label", "HP", "MANA", func(v func() string) { display.Stat(v, "7", display.StatOptions{}) })
	follows(t, "stat value", "7", "42,000", func(v func() string) { display.Stat("HP", v, display.StatOptions{}) })
	delta := func(v func() string) { display.Stat("HP", "7", display.StatOptions{Delta: v}) }
	follows(t, "stat delta", "", "12%", delta)
	follows(t, "stat delta gone", "12%", "", delta)
	follows(t, "stat down", false, true, func(v func() bool) {
		display.Stat("HP", "7", display.StatOptions{Delta: pixel.Fixed("1"), Down: v})
	})
	follows(t, "status", display.Online, display.Busy, func(v func() display.Status) { display.StatusDot(v, display.StatusDotOptions{}) })
	follows(t, "named status", display.Away, display.Offline, func(v func() display.Status) {
		display.StatusDot(v, display.StatusDotOptions{Label: "Brom"})
	})
	follows(t, "tag", "ice", "thunder", func(v func() string) { display.Tag(v, display.TagOptions{Removable: true}) })
	// The second plaque is beyond the micro font.
	follows(t, "trophy", "Champion", "冠军 É", func(v func() string) { display.Trophy(v, display.TrophyOptions{}) })
	if followed == 0 {
		t.Error("no case ran")
	}
}

// rainbow has colors that land on other slots per palette.
func rainbow() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			img.Set(x, y, color.RGBA{uint8(8 * x), uint8(8 * y), uint8(255 - 8*x), 255})
		}
	}
	return img
}

// each makes every component of the package once.
func each() {
	ui.Row().Style(s.Wrap(true), s.Gap(10), s.Width(780), s.Align(s.Start)).Children(func() {
		display.Icon(icon.Heart, display.IconOptions{Slot: pixel.Bad})
		display.Sprite(pixel.MustSprite("eyr\nsla"), display.SpriteOptions{Scale: 4})
		display.Picture(pixel.Fixed(rainbow()), display.PictureOptions{W: 20, H: 20})
		display.Avatar("Aria", display.AvatarOptions{Scale: 2})
		display.Avatar("Aria", display.AvatarOptions{Picture: pixel.Fixed(rainbow())})
		display.AvatarGroup([]string{"Aria", "Brom"}, display.AvatarGroupOptions{Max: 1})
		display.Badge(pixel.Fixed(7), display.BadgeOptions{})
		display.Tag("fire", display.TagOptions{Icon: icon.Sparkle, Removable: true})
		display.Tag("wide", display.TagOptions{}).Style(s.Width(200))
		display.StatusDot(pixel.Fixed(display.Away), display.StatusDotOptions{})
		display.Medal(display.Bronze, display.MedalOptions{})
		display.Trophy("Champion", display.TrophyOptions{})
		display.Stat("HP", "7", display.StatOptions{Delta: pixel.Fixed("1")})
		display.Ribbon("STAGE", display.RibbonOptions{})
		display.Stamp("VOID", display.StampOptions{})
		display.Emoji("love", display.EmojiOptions{})
		display.Flag(display.FlagOptions{})
		display.Gem(display.Epic, display.GemOptions{})
		display.RarityFrame(display.Legendary, display.RarityFrameOptions{}, hi)
		display.RarityFrame(display.Epic, display.RarityFrameOptions{Padding: 9}, nil)
		display.Bubble(display.BubbleOptions{}, hi)
		display.Bubble(display.BubbleOptions{}, nil)
		display.Swatch(display.SwatchOptions{})
		display.Placeholder(display.PlaceholderOptions{})
		display.Figure("Fig. 1", display.FigureOptions{}, hi)
		display.QRCode("HELLO", display.QRCodeOptions{})
		display.Signpost(boards("Town", "Cave"), display.SignpostOptions{})
		display.Portrait("Brom", display.PortraitOptions{}, hi)
		ui.Column().Style(s.Width(100)).Children(func() { display.KeyValue("STR", "18", display.KeyValueOptions{}) })
	})
}

// A Scope's palette moves alone: only Follow repaints for it.
func TestEveryLookFollowsAScopesPalette(t *testing.T) {
	palette := ui.NewSignal(pixel.SpringDay)
	open := func(p func() *pixel.Palette) *uitest.Window {
		return uitest.Open(t, 800, 800, uitest.Options{Reduce: true}, func() { pixel.Scope(pixel.Settings{Palette: p}, each) })
	}
	live := open(palette.Get)
	for _, p := range []*pixel.Palette{pixel.WinterNight, pixel.AutumnDay} {
		want := open(pixel.Fixed(p))
		uitest.Set(live, palette, p)
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Errorf("%s: the look differs from one made under it", p.Name)
		}
		if !live.Shows(p.Name) {
			t.Errorf("the swatch is not named %s", p.Name)
		}
	}
}

func TestEveryPaletteKeepsWholeDots(t *testing.T) {
	w := uitest.Open(t, 800, 800, uitest.Options{}, each)
	for _, p := range pixel.Palettes {
		uitest.Set(w, w.Palette, p)
		w.Dots().Keep()
	}
}

func TestABadLaterValuePanics(t *testing.T) {
	side, at, status := ui.NewSignal(display.Bottom), ui.NewSignal(8), ui.NewSignal(display.Online)
	code, img := ui.NewSignal("HELLO"), ui.NewSignalFunc[image.Image](gray(9), nil)
	w := uitest.Open(t, 500, 300, uitest.Options{}, func() {
		display.Bubble(display.BubbleOptions{Tail: side.Get, At: at.Get}, hi)
		display.StatusDot(status.Get, display.StatusDotOptions{})
		display.QRCode(code, display.QRCodeOptions{Scale: 1})
		display.Picture(img.Get, display.PictureOptions{Label: "pic"})
	})
	uitest.MustPanic(t, "display: unknown Side 9", func() { uitest.Set(w, side, 9) })
	uitest.Set(w, side, display.Top)
	uitest.MustPanic(t, "pixel: Bubble At -1 is negative", func() { uitest.Set(w, at, -1) })
	uitest.Set(w, at, 4)
	uitest.MustPanic(t, "display: unknown Status 4", func() { uitest.Set(w, status, display.Offline+1) })
	uitest.Set(w, status, display.Busy)
	w.Find("BUSY")
	panicsWith(t, []string{"display: QRCode ", "too long"}, func() { uitest.Set(w, code, strings.Repeat("x", 4000)) })
	uitest.Set(w, code, "AGAIN")
	w.Find("AGAIN")
	uitest.MustPanic(t, `display: Picture "pic" requires non-nil image`, func() { uitest.Set[image.Image](w, img, nil) })
	uitest.Set[image.Image](w, img, gray(200))
}
