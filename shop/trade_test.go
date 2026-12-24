package shop_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/shop"
)

func TestCheckoutEndsInThanks(t *testing.T) {
	step, done, changes := ui.NewSignal(0), 0, 0
	tt := open(t, 600, 300, func() {
		shop.Checkout("Checkout", step, shop.CheckoutOptions{OnDone: func() { done++ }}, func() {
			pixel.Text([]string{"cart", "pay", "confirm"}[step.Peek()], pixel.TextOptions{})
		}).OnChange(func() { changes++ })
	})
	tt.Click("BACK")
	tt.Click("NEXT ▶")
	tt.Click("NEXT ▶")
	if step.Peek() != 2 || !tt.HasText("confirm") || changes != 2 {
		t.Fatalf("BACK at the start, then NEXT twice: step %d, %d changes", step.Peek(), changes)
	}
	tt.Click("PLACE ORDER")
	if step.Peek() != 3 || done != 1 || changes != 3 || !tt.HasText("THANK YOU!") || tt.HasText("confirm") {
		t.Fatalf("PLACE ORDER: step %d, done %d, texts %q", step.Peek(), done, tt.Texts())
	}
	uitest.Set(tt, step, 1)
	if !tt.HasText("pay") || tt.HasText("THANK YOU!") || changes != 3 || done != 1 {
		t.Fatalf("the app's step 1 shows %q, %d changes", tt.Texts(), changes)
	}
	uitest.MustPanic(t, "shop: Checkout step 4 of 4", func() {
		open(t, 600, 300, func() { shop.Checkout("C", ui.NewSignal(4), shop.CheckoutOptions{}, func() {}) })
	})
}

func TestCurrencyConvertTradesAtTheRate(t *testing.T) {
	gold, gems := ui.NewSignal(350), ui.NewSignal(1)
	got, changes := 0, 0
	tt := open(t, 600, 300, func() {
		shop.CurrencyConvert("Swap", gold, gems, shop.CurrencyConvertOptions{OnConvert: func(n int) { got += n }}).OnChange(func() { changes++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if changes != 0 {
		t.Fatal("picking a quantity edited the balances")
	}
	tt.Click("CONVERT")
	if gold.Peek() != 50 || gems.Peek() != 4 || got != 3 || changes != 1 {
		t.Fatalf("End, CONVERT left %d gold, %d gems, converted %d", gold.Peek(), gems.Peek(), got)
	}
	if !tt.HasText("NOT ENOUGH") {
		t.Fatalf("50 gold buys no gem: %q", tt.Texts())
	}
	tt.Click("CONVERT")
	if gold.Peek() != 50 {
		t.Fatal("CONVERT spent gold it did not have")
	}
	// The app's gold clamps the quantity as it falls.
	uitest.Set(tt, gold, 500)
	tt.Find("100 GOLD")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Find("500 GOLD")
	uitest.Set(tt, gold, 200)
	tt.Find("200 GOLD")
	if changes != 1 {
		t.Fatalf("the app's gold reported %d changes", changes)
	}
}

func TestPricingTiersChooseAndIgnoreTurnOffKeys(t *testing.T) {
	tiers := [3]shop.Tier{{Price: 0, Perks: []string{"ADS"}}, {Price: 5}, {Price: 9, Perks: []string{"A HAT"}}}
	for _, inert := range []bool{false, true} {
		chosen, off, changes := ui.NewSignal(-1), ui.NewSignal(false), 0
		tt := open(t, 800, 300, func() {
			shop.PricingTiers("Plans", tiers, chosen, shop.PricingTiersOptions{}).Disabled(off).OnChange(func() { changes++ })
		})
		tt.Click("SILVER, 5 GOLD")
		if chosen.Peek() != 1 || changes != 1 {
			t.Fatalf("clicking SILVER chose %d, %d changes", chosen.Peek(), changes)
		}
		// Space, sent while on, lands as the plans turn off.
		tt.Key(0, ui.KeyRight)
		changed := changes
		if inert {
			tt.Inert.Set(true)
		} else {
			off.Set(true)
		}
		tt.Key(0, ui.KeySpace)
		if chosen.Peek() != 1 || changes != changed {
			t.Errorf("inert %v: Space as the plans turned off chose %d", inert, chosen.Peek())
		}
		x, y, w, h := tt.Box("GOLD, 9 GOLD")
		was := tt.Dots().Count(x, y, w, h, pixel.Accent)
		uitest.Set(tt, chosen, 2)
		if now := tt.Dots().Count(x, y, w, h, pixel.Accent); now <= was || changes != changed {
			t.Errorf("the app's choice of GOLD drew %d Accent dots from %d", now, was)
		}
	}
	uitest.MustPanic(t, "shop: PricingTiers choice 3", func() {
		open(t, 600, 300, func() { shop.PricingTiers("P", tiers, ui.NewSignal(3), shop.PricingTiersOptions{}) })
	})
}

// marks makes a week of claims.
func marks(m ...bool) *ui.Signal[[]bool] { return ui.NewSignalFunc(m, slices.Equal[[]bool]) }

func TestDailyRewardClaimsToday(t *testing.T) {
	week, claims := marks(true, false, true, false, false, false, false), 0
	tt := open(t, 700, 300, func() {
		shop.DailyReward("Daily", 4, week).OnChange(func() { claims++ })
	})
	tt.Click("CLAIM")
	tt.Click("CLAIM")
	if !week.Peek()[3] || claims != 1 || !tt.HasText("SEE YOU TOMORROW!") {
		t.Fatalf("CLAIM: %v, texts %q", week.Peek(), tt.Texts())
	}
	uitest.Set(tt, week, []bool{true, false, true, false, false, false, false})
	if tt.HasText("SEE YOU TOMORROW!") || claims != 1 {
		t.Fatalf("the app's unclaimed week shows %q", tt.Texts())
	}
	uitest.MustPanic(t, "shop: DailyReward day 5 is claimed before it came", func() {
		open(t, 700, 300, func() {
			shop.DailyReward("D", 4, marks(false, false, false, false, true, false, false))
		})
	})
}

func TestBidTickerCrownsTheFirstHighest(t *testing.T) {
	bid := func(who string, n int) shop.Bid { return shop.Bid{ID: who, Bidder: who, Amount: n, At: uitest.Start} }
	bids := ui.NewSignalFunc([]shop.Bid{bid("Aria", 150), bid("Brom", 150), bid("Cass", 90)}, slices.Equal[[]shop.Bid])
	tt := open(t, 600, 300, func() { shop.BidTicker("Bids", bids, shop.BidTickerOptions{}) })
	// crowned checks the Warn dots left of each bidder.
	crowned := func(who string) {
		t.Helper()
		d := tt.Dots()
		for _, b := range bids.Peek() {
			x, y, _, _ := tt.Box(b.Bidder)
			if got := d.Count(x-16, y, 12, 12, pixel.Warn) > 0; got != (b.Bidder == who) {
				t.Errorf("%s crowned %v, want %s", b.Bidder, got, who)
			}
		}
	}
	// The crown sits left of the first to bid 150.
	crowned("Aria")
	uitest.Set(tt, bids, append(slices.Clone(bids.Peek()), bid("Dana", 200)))
	crowned("Dana")
	uitest.Set(tt, bids, nil)
	if !tt.HasText("NO ITEMS") {
		t.Fatalf("no bids shows %q", tt.Texts())
	}
}

// bag makes an offer signal.
func bag(items ...data.Item) *ui.Signal[[]data.Item] {
	return ui.NewSignalFunc(items, slices.Equal[[]data.Item])
}

func TestTradeWindowNeedsBothAndResetsOnChange(t *testing.T) {
	mine := bag(data.Item{Sprite: icon.Sword, Name: "Sword"})
	trade := ui.NewSignal(shop.Trade{})
	traded, changes := 0, 0
	tt := open(t, 700, 400, func() {
		shop.TradeWindow("Trade", "Brom", mine, []data.Item{{Sprite: icon.Gem, Name: "Gem", Count: 3}}, trade, shop.TradeWindowOptions{OnTrade: func() { traded++ }}).OnChange(func() { changes++ })
	})
	tt.Click("CONFIRM")
	uitest.Set(tt, trade, shop.Trade{Mine: true, Theirs: true})
	tt.Frame()
	if traded != 1 || changes != 1 || !tt.HasText("TRADE DONE!") || !tt.HasText("CANCEL") {
		t.Fatalf("both confirmed: traded %d, texts %q", traded, tt.Texts())
	}
	// A new item on my side takes both confirms back.
	uitest.Set(tt, mine, append(slices.Clone(mine.Peek()), data.Item{Sprite: icon.Potion, Name: "Potion"}))
	if v := trade.Peek(); v.Mine || v.Theirs || changes != 1 || tt.HasText("TRADE DONE!") {
		t.Fatalf("a changed offer kept %+v, %d changes", v, changes)
	}
	uitest.MustPanic(t, `shop: TradeWindow with "B", 9 and 0 items`, func() {
		open(t, 700, 400, func() {
			shop.TradeWindow("T", "B", make([]data.Item, 9), []data.Item(nil), ui.NewSignal(shop.Trade{}), shop.TradeWindowOptions{})
		})
	})
}

func TestVendingMachineVendsByCode(t *testing.T) {
	var full [16]shop.Snack
	full[6] = shop.Snack{Name: "LEAF", Sprite: icon.Leaf, Price: 30, Stock: 1}
	full[7] = shop.Snack{Name: "DROP", Sprite: icon.Drop, Price: 90, Stock: 0}
	slots, credit := ui.NewSignal(full), ui.NewSignal(100)
	vended, changes := -1, 0
	tt := open(t, 700, 400, func() {
		shop.VendingMachine("Machine", slots.Get, credit, shop.VendingMachineOptions{OnVend: func(i int) { vended = i }}).OnChange(func() { changes++ })
	})
	// Keys sit four a row: A-D, 1-4, CLR, OK.
	r := tt.Find("KEYPAD")
	key := func(i int) { tt.ClickAt(ui.Point{X: r.X + 2*float32(i%4*22+11), Y: r.Y + 2*float32(i/4*18+9)}) }
	key(1)
	key(6)
	key(9)
	if vended != 6 || credit.Peek() != 70 || changes != 1 || !tt.HasText("ENJOY!") {
		t.Fatalf("B3 OK: vended %d, credit %d, texts %q", vended, credit.Peek(), tt.Texts())
	}
	key(1)
	key(7)
	key(9)
	if !tt.HasText("SOLD OUT") {
		t.Fatalf("B4 has none: %q", tt.Texts())
	}
	key(9)
	if !tt.HasText("CODE?") || changes != 1 {
		t.Fatalf("OK with no code: %q", tt.Texts())
	}
	x, y, w, h := tt.Box("SNACKS")
	stocked := tt.Dots().Count(x, y, w, h, pixel.Shade)
	full[6].Stock = 0
	uitest.Set(tt, slots, full)
	if now := tt.Dots().Count(x, y, w, h, pixel.Shade); now <= stocked {
		t.Fatalf("an emptied slot drew %d Shade dots from %d", now, stocked)
	}
	uitest.Set(tt, credit, 5)
	tt.Find("5 GOLD")
	if changes != 1 {
		t.Fatalf("the app's Sets reported %d changes", changes)
	}
}

func TestShopStaysOnThePaletteWhenOff(t *testing.T) {
	none := func() {}
	builds := map[string]func() ui.Element{
		"item": func() ui.Element {
			return shop.ShopItem(shop.Ware{Name: "P", Sprite: icon.Potion, Price: 1}, none, shop.ShopItemOptions{})
		},
		"quantity": func() ui.Element { return shop.Quantity("Q", ui.NewSignal(1), shop.QuantityOptions{}) },
		"cart": func() ui.Element {
			return shop.Cart("C", lines(shop.CartLine{ID: "p", Name: "P", Price: 1, Qty: 1}), shop.CartOptions{})
		},
		"checkout": func() ui.Element {
			return shop.Checkout("C", ui.NewSignal(1), shop.CheckoutOptions{}, none)
		},
		"convert": func() ui.Element {
			return shop.CurrencyConvert("X", ui.NewSignal(500), ui.NewSignal(0), shop.CurrencyConvertOptions{})
		},
		"tiers": func() ui.Element {
			return shop.PricingTiers("T", [3]shop.Tier{}, ui.NewSignal(0), shop.PricingTiersOptions{})
		},
		"coupon": func() ui.Element { return shop.Coupon("OFF", "X", shop.CouponOptions{}) },
		"daily": func() ui.Element {
			return shop.DailyReward("D", 2, marks(make([]bool, 7)...))
		},
		"trade": func() ui.Element {
			return shop.TradeWindow("T", "B", []data.Item(nil), []data.Item(nil), ui.NewSignal(shop.Trade{}), shop.TradeWindowOptions{})
		},
		"vending": func() ui.Element {
			return shop.VendingMachine("V", func() (s [16]shop.Snack) { return s }, ui.NewSignal(0), shop.VendingMachineOptions{})
		},
	}
	ran := 0
	for name, build := range builds {
		for _, inert := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				ran++
				tt := uitest.Open(t, 800, 500, uitest.Options{Inert: inert}, func() { build().Disabled(!inert) })
				tt.Advance(time.Second)
				// At fails on a dot off the palette.
				d := tt.Dots()
				b := d.Img.Bounds()
				d.Count(0, 0, b.Dx()/2, b.Dy()/2, pixel.Ink)
			})
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestTradeWindowSeesEveryChangeAndLogsTheTrade(t *testing.T) {
	mine := bag(data.Item{Sprite: icon.Sword, Name: "A", Count: 1})
	trade := ui.NewSignal(shop.Trade{Mine: true, Theirs: true})
	tt := open(t, 700, 400, func() {
		shop.TradeWindow("Trade", "Brom", mine, []data.Item(nil), trade, shop.TradeWindowOptions{})
	})
	// Same name and count, new sprite: a new offer.
	uitest.Set(tt, mine, []data.Item{{Sprite: icon.Shield, Name: "A", Count: 1}})
	if v := trade.Peek(); v.Mine || v.Theirs {
		t.Fatalf("a swapped sprite kept %+v", v)
	}
	uitest.Set(tt, trade, shop.Trade{Mine: true})
	log := logged(func() { uitest.Set(tt, trade, shop.Trade{Mine: true, Theirs: true}) })
	if !strings.Contains(log, "trade") {
		t.Fatalf("the partner's confirm finished the trade unlogged:\n%s", log)
	}
}
