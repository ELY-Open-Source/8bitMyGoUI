package media_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/media"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// solid is a w by h picture in one slot.
func solid(w, h int, s pixel.Slot) *pixel.Sprite {
	return pixel.SpriteOf(w, h, func(x, y int) (pixel.Slot, bool) { return s, true })
}

func TestImageCompareSplitsWhereDragged(t *testing.T) {
	wd := newWorld()
	split, changed := ui.NewSignal(0.5), 0
	tt := view(t, 300, 200, wd, func() {
		media.ImageCompare("Compare", solid(10, 6, pixel.Good), solid(10, 6, pixel.Bad), split, media.ImageCompareOptions{Scale: 2}).OnChange(func() { changed++ })
	})
	r := tt.Find("Compare")
	x, y, w, h := dots(r)
	img := tt.Image()
	// Row 0 is above the grip.
	if w != 20 || h != 12 || at(img, wd.pal, x+2, y) != pixel.Good || at(img, wd.pal, x+10, y) != pixel.Edge || at(img, wd.pal, x+15, y) != pixel.Bad {
		t.Fatal("before is not left of the split, after right")
	}
	press(tt, r.X+r.W/4, r.Y+2)
	release(tt, r.X+r.W/4, r.Y+2)
	if split.Peek() != 0.25 || changed != 1 || at(tt.Image(), wd.pal, x+7, y) != pixel.Bad {
		t.Fatalf("pressing a quarter in split at %v, %d changes", split.Peek(), changed)
	}
	tt.Key(0, ui.KeyHome)
	if split.Peek() != 0 || at(tt.Image(), wd.pal, x+2, y) != pixel.Bad || at(tt.Image(), wd.pal, x+6, y+h/2) != pixel.Edge {
		t.Fatal("at 0, all is after and the grip stays whole")
	}
	tt.Key(0, ui.KeyEnd)
	if split.Peek() != 1 || at(tt.Image(), wd.pal, x+17, y) != pixel.Good {
		t.Fatal("at 1, all is before")
	}
	changed = 0
	uitest.Set(tt, split, 0.5)
	if at(tt.Image(), wd.pal, x+10, y) != pixel.Edge || changed != 0 {
		t.Fatalf("set from outside: %d changes", changed)
	}
	mustPanic(t, "pictures of two sizes", func() {
		view(t, 300, 200, newWorld(), func() {
			media.ImageCompare("C", solid(2, 2, pixel.Ink), solid(3, 2, pixel.Ink), ui.NewSignal(0.5), media.ImageCompareOptions{})
		})
	})
}

func TestGalleryChoosesByArrowsAndClicks(t *testing.T) {
	wd := newWorld()
	pics := []media.Picture{
		{ID: "g", Name: "Green", Sprite: solid(4, 3, pixel.Good)},
		{ID: "r", Name: "Red", Sprite: solid(4, 3, pixel.Bad)},
		{ID: "b", Name: "Blue", Sprite: solid(4, 3, pixel.Info)},
	}
	chosen, changed := ui.NewSignal("g"), 0
	tt := view(t, 300, 200, wd, func() {
		media.Gallery("Views", pics, chosen, media.GalleryOptions{Scale: 2}).OnChange(func() { changed++ })
	})
	big := func(name string) pixel.Slot {
		x, y, _, _ := dots(tt.Find(name))
		return at(tt.Image(), wd.pal, x+4, y+4)
	}
	if big("Green") != pixel.Good {
		t.Fatal("the big picture is not the chosen one")
	}
	// The middle of the strip is the second thumbnail.
	tt.Click("Views")
	if chosen.Peek() != "r" || changed != 1 || big("Red") != pixel.Bad {
		t.Fatalf("clicking the middle chose %q, %d changes", chosen.Peek(), changed)
	}
	tt.Key(0, ui.KeyRight)
	if chosen.Peek() != "b" || big("Blue") != pixel.Info {
		t.Fatalf("Right chose %q", chosen.Peek())
	}
	changed = 0
	tt.Key(0, ui.KeyRight)
	if chosen.Peek() != "b" || changed != 0 {
		t.Fatalf("Right at the end: %q, %d changes", chosen.Peek(), changed)
	}
	// The chosen thumbnail wears the cursor ring.
	x, y, _, _ := dots(tt.Find("Views"))
	if at(tt.Image(), wd.pal, x+2*10, y) != pixel.Accent || at(tt.Image(), wd.pal, x, y) == pixel.Accent {
		t.Fatal("the ring is not on the chosen thumbnail")
	}
	uitest.Set(tt, chosen, "g")
	if big("Green") != pixel.Good || at(tt.Image(), wd.pal, x, y) != pixel.Accent || changed != 0 {
		t.Fatalf("set from outside: %d changes", changed)
	}
	for name, fn := range map[string]func(){
		"twin pictures": func() {
			media.Gallery("V", []media.Picture{pics[0], pics[0]}, ui.NewSignal("g"), media.GalleryOptions{})
		},
		"a choice past the end": func() {
			media.Gallery("V", pics, ui.NewSignal("x"), media.GalleryOptions{})
		},
	} {
		mustPanic(t, name, func() { view(t, 300, 200, newWorld(), fn) })
	}
}
