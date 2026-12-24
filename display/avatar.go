package display

import (
	"hash/fnv"
	"image"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	head = pixel.MustSprite(`
		................
		................
		................
		....eeeeeeee....
		...e########e...
		..e##########e..
		..e##########e..
		..e##########e..
		..e##########e..
		..e##########e..
		..e##########e..
		..e##########e..
		...e########e...
		....e######e....
		.....eeeeee.....
		................
	`)
	hair = []*pixel.Sprite{pixel.MustSprite(`
		................
		................
		....########....
		...##########...
		..############..
		..##........##..
		..#..........#..
	`), pixel.MustSprite(`
		................
		....#.#..#.#....
		...##########...
		..############..
		..###.####.###..
		..#..........#..
	`), pixel.MustSprite(`
		................
		................
		....########....
		...##########...
		..############..
		..###......###..
		..##........##..
		..##........##..
		..##........##..
		..##........##..
		..##........##..
		...#........#...
	`)}
	eyes = []*pixel.Sprite{pixel.MustSprite(`
		.....#....#.....
		.....#....#.....
	`), pixel.MustSprite(`
		....##....##....
		................
	`), pixel.MustSprite(`
		....#.#..#.#....
		.....#....#.....
	`)}
	mouths = []*pixel.Sprite{pixel.MustSprite(`
		......#..#......
		.......##.......
	`), pixel.MustSprite(`
		................
		......####......
	`), pixel.MustSprite(`
		.......##.......
		.......##.......
	`)}
	backs  = []pixel.Slot{pixel.Info, pixel.Good, pixel.Magic, pixel.Warn, pixel.AccentLit, pixel.Accent}
	skins  = []pixel.Slot{pixel.Lit, pixel.Face, pixel.Shade, pixel.Well}
	colors = []pixel.Slot{pixel.Ink, pixel.Edge, pixel.Bad, pixel.Warn, pixel.Magic, pixel.Faint, pixel.Info}
)

type AvatarOptions struct {
	Scale int
	// Picture follows and replaces the drawn face; nil draws it.
	Picture func() image.Image
}

// Avatar draws a face seeded by name, or a picture.
func Avatar[N ui.StringValue](name N, o AvatarOptions) ui.Element {
	k, sc, seed := pixel.K(), scale(o.Scale), words("Avatar", "name", name)
	side := k.D(16 * sc)
	picture := ui.NewMemo(func() *pixel.Sprite {
		if o.Picture == nil {
			return nil
		}
		img := o.Picture()
		if img == nil {
			return nil
		}
		return Reduce(img, 16*sc, 16*sc, k.Palette().Get())
	})
	return art(k, seed, side, side, func(g pixel.Canvas) {
		if sp := picture.Peek(); sp != nil {
			g.Sprite(0, 0, sp, 0, pixel.Ink, 1)
			return
		}
		Face(g, 0, 0, seed.Peek(), sc)
	}, func() { picture.Get() })
}

// Face paints the face of name at x, y, scaled.
func Face(g pixel.Canvas, x, y int, name string, sc int) {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(name)))
	n := h.Sum32()
	pick := func(k int) int { v := int(n % uint32(k)); n /= uint32(k); return v }
	g.Rect(x, y, 16*sc, 16*sc, backs[pick(len(backs))])
	g.Sprite(x, y, head, 0, skins[pick(len(skins))], sc)
	g.Sprite(x, y, hair[pick(len(hair))], 0, colors[pick(len(colors))], sc)
	g.Sprite(x, y+8*sc, eyes[pick(len(eyes))], 0, pixel.Ink, sc)
	g.Sprite(x, y+11*sc, mouths[pick(len(mouths))], 0, pixel.Ink, sc)
}
