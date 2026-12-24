package shop

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Tier is a plan: its price and its perks.
type Tier struct {
	Price int
	Perks []string
}

type PricingTiersOptions struct {
	Currency Currency
}

const tierW = 112

var metals = [3]string{"bronze", "silver", "gold"}

// PricingTiers lays bronze, silver and gold plans to choose.
func PricingTiers(text string, tiers [3]Tier, chosen *ui.Signal[int], o PricingTiersOptions) ui.Element {
	need("PricingTiers", text, chosen != nil, "chosen")
	k := pixel.K()
	ui.Effect(func() {
		if v := chosen.Get(); v < -1 || v > 2 {
			panic(fmt.Sprintf("shop: PricingTiers choice %d", v))
		}
	})
	sp, word := coin(k, o.Currency)
	most := 0
	for _, t := range tiers {
		amount("PricingTiers price", t.Price)
		for _, p := range t.Perks {
			if p == "" {
				panic("shop: PricingTiers has an empty perk")
			}
		}
		most = max(most, len(t.Perks))
	}
	// Band, name, price, perks, then the foot line under them.
	h := 8 + pixel.LineHeight + 4 + 2*pixel.LineHeight + 2 + most*pixel.LineHeight + pixel.LineHeight + 7
	root := ui.Row().FocusGroup(ui.Horizontal).Role(ui.RoleRadioGroup).Label(text)
	root.Style(style.Gap(k.D(6)))
	return root.Children(func() {
		for i, t := range tiers {
			name, price := k.Msg(metals[i]), strconv.Itoa(t.Price)
			// The shell draws the card; the radio stays bare.
			el := pixel.Shell(ui.RadioBase(chosen, i).Label(name + ", " + price + " " + word))
			el.Description(strings.Join(t.Perks, ", "))
			el.Style(style.Width(k.D(tierW)), style.Height(k.D(h)))
			el.OnChange(func() {
				slog.Debug("8bit: pricing tier", "label", text, "tier", chosen.Peek())
				root.SetChanged()
			})
			pixel.Paint(k, el, func(g pixel.Canvas) {
				g.Frame(0, 0, tierW, h, pixel.Raised, pixel.Face)
				// A band in medal metal; the name sits on Face.
				band := []pixel.Slot{pixel.Warn, pixel.Lit, pixel.Warn}[i]
				g.Rect(2, 2, tierW-4, 6, band)
				if i == 0 {
					g.Veil(2, 2, tierW-4, 6, pixel.Bad, 8)
				}
				g.Text((tierW-pixel.Measure(name))/2, 10, name, pixel.Ink, 1)
				y := 10 + pixel.LineHeight + 4
				g.Sprite((tierW-pixel.Measure(price)*2-14)/2, y+6, sp, 0, pixel.Ink, 1)
				g.Text((tierW-pixel.Measure(price)*2-14)/2+14, y, price, pixel.Ink, 2)
				y += 2*pixel.LineHeight + 2
				for _, perk := range t.Perks {
					g.Text(6, y, "•", pixel.Accent, 1)
					g.Text(14, y, pixel.Wrap(perk, tierW-18, 1)[0], pixel.Faint, 1)
					y += pixel.LineHeight
				}
				foot, ink := k.Msg("choose"), pixel.Faint
				if chosen.Peek() == i {
					foot, ink = k.Msg("chosen"), pixel.Accent
					g.Rect(0, 0, tierW, 2, pixel.Accent)
					g.Rect(0, h-2, tierW, 2, pixel.Accent)
				}
				g.Text((tierW-pixel.Measure(foot))/2, h-pixel.LineHeight-3, foot, ink, 1)
				g.Finish(g.State(el))
			}, func() { chosen.Get() })
		}
	})
}
