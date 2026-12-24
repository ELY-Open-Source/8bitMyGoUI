package tabletop

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type CardHandOptions struct {
	// OnPlay hears the played card's place in the hand.
	OnPlay func(i int)
}

// pointer is where the pointer is over a hand.
type pointer struct {
	x, y float32
	over bool
}

// fan is how far apart a hand's cards sit.
const fan = 18

// CardHand fans cards; the pointed or chosen lifts; clicks play.
func CardHand[V ui.ListValue[Card]](text string, cards V, o CardHandOptions) ui.Element {
	need("CardHand", text, "cards", cards)
	k, read := pixel.K(), items[Card](cards)
	// hand is the cards, checked at each change.
	hand := ui.NewMemoFunc(func() []Card {
		list := read()
		seen := map[Card]bool{}
		for _, cd := range list {
			cd.check("CardHand")
			if seen[cd] {
				panic(fmt.Sprintf("tabletop: CardHand holds %+v twice", cd))
			}
			seen[cd] = true
		}
		return slices.Clone(list)
	}, nil)
	ui.Untrack(hand.Get)
	ui.Effect(func() { hand.Get() })
	cur, ptr := ui.NewSignal(0), ui.NewSignal(pointer{})
	// A shrunk hand pulls the cursor in.
	ui.Watch(func() int { return len(hand.Get()) }, func(n, _ int) {
		if at := max(0, min(cur.Peek(), n-1)); at != cur.Peek() {
			cur.Set(at)
		}
	})
	// slides lift the cards; rise is as last drawn.
	slides, rise := map[Card]*pixel.Slide{}, map[Card]int{}
	col := ui.Column()
	return col.Children(func() {
		el := pixel.Shell(ui.Box().Focusable().Role(ui.RoleGroup).Label(text))
		el.Style(
			s.Width(func() float32 { return k.D(max(cardW, fan*(len(hand.Get())-1)+cardW)) }),
			s.Height(k.D(cardH+8)),
		)
		// hit is the top card drawn at a point.
		hit := func(x, y float32) int {
			list := ui.Untrack(hand.Get)
			dx, dy := int(x/k.Dot()), int(y/k.Dot())
			for i := len(list) - 1; i >= 0; i-- {
				top := 8 - rise[list[i]]
				if x >= 0 && dx >= i*fan && dx < i*fan+cardW && dy >= top && dy < top+cardH {
					return i
				}
			}
			return -1
		}
		lit := ui.NewMemo(func() int {
			n, p, at := len(hand.Get()), ptr.Get(), cur.Get()
			focus := el.FocusVisible()
			switch {
			case n == 0:
				return -1
			case p.over:
				return hit(p.x, p.y)
			case focus:
				return min(at, n-1)
			}
			return -1
		})
		play := func(i int) {
			slog.Debug("8bit: card played", "label", text, "card", hand.Peek()[i].name(k))
			if o.OnPlay != nil {
				o.OnPlay(i)
			}
		}
		el.OnKey(func(ev ui.KeyEvent) bool {
			n := len(hand.Peek())
			if ev.Mods != 0 || n == 0 {
				return false
			}
			to := cur.Peek()
			switch ev.Key {
			case ui.KeyLeft:
				to--
			case ui.KeyRight:
				to++
			case ui.KeyHome:
				to = 0
			case ui.KeyEnd:
				to = n - 1
			case ui.KeyEnter, ui.KeySpace:
				play(min(to, n-1))
				return true
			default:
				return false
			}
			cur.Set(max(0, min(n-1, to)))
			return true
		})
		// The pointer's place picks the card, so no OnClick.
		el.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerRelease || ev.Button != 0 {
				return
			}
			if i := hit(ev.X, ev.Y); i >= 0 {
				cur.Set(i)
				play(i)
			}
		})
		el.OnPointerMove(func(x, y float32) { ptr.Set(pointer{x, y, true}) })
		el.OnHover(func(in bool) {
			p := ptr.Peek()
			p.over = in
			ptr.Set(p)
		})
		el.Description(func() string {
			list := hand.Get()
			if len(list) == 0 {
				return ""
			}
			said := make([]string, len(list))
			for i, cd := range list {
				said[i] = cd.name(k)
			}
			return said[max(0, min(cur.Get(), len(list)-1))] + "; " + strings.Join(said, ", ")
		})
		// Cards rise in three steps, keyed: cards come and go.
		pixel.For(hand, func(cd Card) Card { return cd }, func(cd Card) {
			slides[cd] = pixel.Toward(el, func() bool {
				i, list := lit.Get(), hand.Get()
				return i >= 0 && i < len(list) && list[i] == cd
			}, 15, 3)
			ui.OnCleanup(func() {
				delete(slides, cd)
				delete(rise, cd)
			})
		})
		pixel.Paint(k, el, func(g pixel.Canvas) {
			st := g.State(el)
			// A hand that takes no input holds no card up.
			off := st.Disabled || k.Inert().Peek()
			for i, cd := range hand.Peek() {
				rise[cd] = 2 * g.Slide(slides[cd])
				if off {
					rise[cd] = 0
				}
				drawCard(g, i*fan, 8-rise[cd], cd, false)
			}
			g.Finish(st)
		}, func() { hand.Get() })
	})
}
