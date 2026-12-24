package display_test

import (
	"bytes"
	"image"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/display"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// waited counts the cases that ran.
var waited int

// waits opens build on a pending value; then v lands.
func waits[T any](t *testing.T, name string, v T, build func(a *ui.Async[T])) {
	t.Helper()
	waitsBut(t, name, v, func() {}, build)
}

// waitsBut is waits where rest shows while the value pends.
func waitsBut[T any](t *testing.T, name string, v T, rest func(), build func(a *ui.Async[T])) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		waited++
		open := func(landed bool) (*uitest.Window, *ui.AsyncSource[T]) {
			var source *ui.AsyncSource[T]
			w := uitest.Open(t, 500, 300, uitest.Options{Reduce: true}, padded(func() {
				var a *ui.Async[T]
				a, source = ui.NewAsyncSource[T]()
				if landed {
					source.Resolve(v)
				}
				build(a)
			}))
			return w, source
		}
		live, source := open(false)
		want, _ := open(true)
		blank := uitest.Open(t, 500, 300, uitest.Options{}, padded(rest)).Image().Pix
		if !bytes.Equal(live.Image().Pix, blank) {
			t.Error("pending, it draws what waits")
		}
		if bytes.Equal(want.Image().Pix, blank) {
			t.Fatal("with its value it draws nothing: the test shows nothing")
		}
		source.Resolve(v)
		live.Frame()
		if !bytes.Equal(live.Image().Pix, want.Image().Pix) {
			t.Error("landed, it looks unlike one made with the value")
		}
		if got, want := said(live), said(want); !slices.Equal(got, want) {
			t.Errorf("landed, it is %q, want %q", got, want)
		}
	})
}

func TestAPendingValueDrawsNothing(t *testing.T) {
	waited = 0
	waits(t, "QR code", "HELLO", func(a *ui.Async[string]) { display.QRCode(a, display.QRCodeOptions{}) })
	waits(t, "trophy", "Champion", func(a *ui.Async[string]) { display.Trophy(a, display.TrophyOptions{}) })
	waits(t, "trophy by a func", "Champion", func(a *ui.Async[string]) {
		display.Trophy(func() string { return a.Get() }, display.TrophyOptions{})
	})
	waits(t, "picture", rainbow(), func(a *ui.Async[image.Image]) { display.Picture(a.Get, display.PictureOptions{Label: "pic"}) })
	waits(t, "sized picture", rainbow(), func(a *ui.Async[image.Image]) {
		display.Picture(a.Get, display.PictureOptions{W: 9, H: 9})
	})
	waits(t, "avatar name", "Aria", func(a *ui.Async[string]) { display.Avatar(a, display.AvatarOptions{}) })
	waits(t, "avatar picture", rainbow(), func(a *ui.Async[image.Image]) {
		display.Avatar("Aria", display.AvatarOptions{Picture: a.Get})
	})
	waits(t, "avatar group", []string{"Aria", "Brom"}, func(a *ui.Async[[]string]) { display.AvatarGroup(a, display.AvatarGroupOptions{}) })
	waits(t, "badge", 7, func(a *ui.Async[int]) { display.Badge(a.Get, display.BadgeOptions{}) })
	waits(t, "key", "STR", func(a *ui.Async[string]) { display.KeyValue(a, "18", display.KeyValueOptions{}) })
	waits(t, "value", "18", func(a *ui.Async[string]) { display.KeyValue("STR", a, display.KeyValueOptions{}) })
	waits(t, "ribbon", "STAGE 1", func(a *ui.Async[string]) { display.Ribbon(a, display.RibbonOptions{}) })
	waits(t, "stamp", "VOID", func(a *ui.Async[string]) { display.Stamp(a, display.StampOptions{}) })
	waits(t, "stat", "7", func(a *ui.Async[string]) { display.Stat(a, a, display.StatOptions{Delta: a.Get}) })
	waits(t, "stat label", "HP", func(a *ui.Async[string]) { display.Stat(a, "", display.StatOptions{}) })
	waits(t, "stat value", "7", func(a *ui.Async[string]) { display.Stat("", a, display.StatOptions{}) })
	waits(t, "stat delta", "12%", func(a *ui.Async[string]) { display.Stat("", "", display.StatOptions{Delta: a.Get}) })
	waits(t, "stat down", true, func(a *ui.Async[bool]) {
		display.Stat("", "", display.StatOptions{Delta: pixel.Fixed("12%"), Down: a.Get})
	})
	waits(t, "figure", "Fig. 1", func(a *ui.Async[string]) { display.Figure(a, display.FigureOptions{}, func() {}) })
	waits(t, "tag", "fire", func(a *ui.Async[string]) { display.Tag(a, display.TagOptions{Removable: true}) })
	waits(t, "tag turned off", "fire", func(a *ui.Async[string]) { display.Tag(a, display.TagOptions{}).Disabled(true) })
	frame := func() {
		k := pixel.K()
		pixel.Paint(k, ui.Box().Style(s.Size(k.D(54))), func(g pixel.Canvas) {
			g.Frame(0, 0, g.W, g.H, pixel.Double, pixel.Well)
		}, nil)
	}
	waitsBut(t, "portrait's plate", "Brom", frame, func(a *ui.Async[string]) { display.Portrait(a, display.PortraitOptions{}, nil) })
	waits(t, "status", display.Online, func(a *ui.Async[display.Status]) { display.StatusDot(a.Get, display.StatusDotOptions{Label: "Brom"}) })
	space := func() { ui.Box().Style(s.Size(60)) }
	waits(t, "bubble tail", display.Top, func(a *ui.Async[display.Side]) { display.Bubble(display.BubbleOptions{Tail: a.Get}, space) })
	waits(t, "bubble at", 9, func(a *ui.Async[int]) { display.Bubble(display.BubbleOptions{At: a.Get}, space) })
	if waited == 0 {
		t.Fatal("no case ran")
	}
}

func TestAPendingPaletteDrawsNothing(t *testing.T) {
	waited = 0
	for _, c := range []struct {
		name  string
		build func()
	}{
		{"icon", func() { display.Icon(icon.Heart, display.IconOptions{}) }},
		{"picture", func() { display.Picture(pixel.Fixed(rainbow()), display.PictureOptions{}) }},
		{"QR code", func() { display.QRCode("HELLO", display.QRCodeOptions{}) }},
		{"bubble", func() { display.Bubble(display.BubbleOptions{}, hi) }},
		{"key and value", func() { display.KeyValue("STR", "18", display.KeyValueOptions{}) }},
		{"ribbon", func() { display.Ribbon("STAGE", display.RibbonOptions{}) }},
		{"portrait", func() { display.Portrait("Brom", display.PortraitOptions{}, hi) }},
		{"rarity frame", func() { display.RarityFrame(display.Legendary, display.RarityFrameOptions{}, hi) }},
		{"signpost", func() { display.Signpost(boards("Town", "Cave"), display.SignpostOptions{}) }},
		{"swatch", func() { display.Swatch(display.SwatchOptions{}) }},
		{"tag", func() { display.Tag("fire", display.TagOptions{Removable: true}) }},
		{"tag turned off", func() { display.Tag("fire", display.TagOptions{}).Disabled(true) }},
	} {
		waits(t, c.name, pixel.WinterNight, func(a *ui.Async[*pixel.Palette]) {
			pixel.Scope(pixel.Settings{Palette: a.Get}, c.build)
		})
	}
	if waited == 0 {
		t.Fatal("no case ran")
	}
}
