package shop_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/shop"
)

func TestPriceTagStrikesASale(t *testing.T) {
	tt := open(t, 400, 200, func() {
		ui.Column().Children(func() {
			shop.PriceTag(120, shop.PriceTagOptions{})
			shop.PriceTag(75, shop.PriceTagOptions{Was: 150})
		})
	})
	tt.Find("120 GOLD")
	x, y, w, _ := tt.Box("75 GOLD, WAS 150")
	// The strike runs Bad through the old price's middle.
	if tt.Dots().Count(x+13, y+8, w-13, 1, pixel.Bad) < 10 {
		t.Fatal("the old price is not struck")
	}
	for want, o := range map[string]shop.PriceTagOptions{
		"shop: PriceTag sale from 50 to 75 raises it": {Was: 50},
		"shop: unknown currency 2":                    {Currency: 2},
	} {
		uitest.MustPanic(t, want, func() {
			open(t, 400, 200, func() { shop.PriceTag(75, o) })
		})
	}
}

func TestWalletSaysBoth(t *testing.T) {
	gold := ui.NewSignal(950)
	tt := open(t, 400, 200, func() {
		shop.Wallet(gold.Get, func() int { return 3 }, shop.WalletOptions{Digits: 5})
	})
	x, y, w, h := tt.Box("WALLET")
	before := tt.Dots()
	uitest.Set(tt, gold, 12345)
	tt.Advance(3 * time.Second)
	after, changed := tt.Dots(), false
	for j := y; j < y+h; j++ {
		for i := x; i < x+w; i++ {
			changed = changed || before.At(i, j) != after.At(i, j)
		}
	}
	if !changed {
		t.Fatal("new gold did not roll the odometer")
	}
	uitest.MustPanic(t, "shop: PriceTag amount -5 is negative", func() {
		open(t, 400, 200, func() { shop.PriceTag(-5, shop.PriceTagOptions{}) })
	})
}

func TestShopItemBuysUnlessShort(t *testing.T) {
	short, bought := ui.NewSignal(false), 0
	tt := open(t, 400, 300, func() {
		shop.ShopItem(shop.Ware{Name: "POTION", Sprite: icon.Potion, Price: 30}, func() { bought++ }, shop.ShopItemOptions{Short: short.Get})
	})
	tt.Click("BUY POTION")
	uitest.Set(tt, short, true)
	tt.Click("BUY POTION")
	if bought != 1 || !tt.HasText("NOT ENOUGH") {
		t.Fatalf("bought %d times; texts %q", bought, tt.Texts())
	}
}

func TestQuantityStepsWithinLimits(t *testing.T) {
	n, changes := ui.NewSignal(2), 0
	tt := open(t, 400, 200, func() {
		shop.Quantity("Potions", n, shop.QuantityOptions{Min: 1, Max: func() int { return 3 }}).OnChange(func() { changes++ })
	})
	r := tt.Find("Potions")
	tt.ClickAt(ui.Point{X: r.X + 2*4, Y: r.Y + r.H/2})
	tt.ClickAt(ui.Point{X: r.X + 2*4, Y: r.Y + r.H/2})
	if n.Peek() != 1 || changes != 1 {
		t.Fatalf("two clicks on - from 2 gave %d, %d changes", n.Peek(), changes)
	}
	// Pointer on +, Enter and Space still do nothing.
	tt.MoveTo(ui.Point{X: r.X + r.W - 2*4, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyRight)
	if n.Peek() != 2 {
		t.Fatalf("Enter, Space, Right gave %d", n.Peek())
	}
	tt.Key(0, ui.KeyEnd)
	if n.Peek() != 3 {
		t.Fatalf("End gave %d", n.Peek())
	}
	tt.Key(0, ui.KeyUp)
	tt.ClickAt(ui.Point{X: r.X + r.W - 2*4, Y: r.Y + r.H/2})
	if n.Peek() != 3 || changes != 3 {
		t.Fatalf("Up and + past the top gave %d, %d changes", n.Peek(), changes)
	}
	x, y, w, h := tt.Box("Potions")
	top := tt.Dots().Count(x, y, w, h, pixel.Faint)
	uitest.Set(tt, n, 2)
	if now := tt.Dots().Count(x, y, w, h, pixel.Faint); now == top || changes != 3 {
		t.Fatalf("the app's 2 kept %d Faint dots, %d changes", now, changes)
	}
	uitest.MustPanic(t, "shop: Quantity 4 outside 0 to 3", func() {
		open(t, 400, 200, func() {
			shop.Quantity("Q", ui.NewSignal(4), shop.QuantityOptions{Max: func() int { return 3 }})
		})
	})
}

// lines makes a cart signal.
func lines(l ...shop.CartLine) *ui.Signal[[]shop.CartLine] {
	return ui.NewSignalFunc(l, slices.Equal[[]shop.CartLine])
}

func TestCartTotalsAndRemoves(t *testing.T) {
	cart := lines(shop.CartLine{ID: "p", Name: "POTION", Price: 30, Qty: 3}, shop.CartLine{ID: "e", Name: "ETHER", Price: 45, Qty: 1})
	removed, changes := "", 0
	tt := open(t, 600, 300, func() {
		shop.Cart("Cart", cart, shop.CartOptions{OnRemove: func(id string) { removed = id }}).OnChange(func() { changes++ })
	})
	tt.Find("135 GOLD")
	// Tab reaches POTION's quantity first; Right adds one.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if cart.Peek()[0].Qty != 4 || changes != 1 {
		t.Fatalf("Right on POTION's quantity left %+v, %d changes", cart.Peek(), changes)
	}
	tt.Find("165 GOLD")
	// The row stayed, so its quantity kept the focus.
	tt.Key(0, ui.KeyRight)
	if cart.Peek()[0].Qty != 5 || changes != 2 {
		t.Fatalf("a second Right left %+v", cart.Peek())
	}
	tt.Click("REMOVE ETHER")
	if removed != "e" {
		t.Fatalf("REMOVE ETHER gave %q", removed)
	}
	uitest.Set(tt, cart, []shop.CartLine{{ID: "p", Name: "POTION", Price: 30, Qty: 2}})
	if !tt.Shows("60 GOLD") || tt.Shows("REMOVE ETHER") || changes != 2 {
		t.Fatalf("the app's lines show %q, %d changes", tt.Texts(), changes)
	}
	uitest.Set(tt, cart, nil)
	if !tt.HasText("NO ITEMS") {
		t.Fatalf("an emptied cart shows %q", tt.Texts())
	}
	for want, bad := range map[string][]shop.CartLine{
		`shop: Cart line "P", twice true, 1 at 1`:                    {{ID: "a", Name: "P", Price: 1, Qty: 1}, {ID: "b", Name: "P", Price: 1, Qty: 1}},
		`shop: Cart line "P", twice false, 8 at 2305843009213693952`: {{ID: "a", Name: "P", Price: 1 << 61, Qty: 8}},
		`shop: Cart "C" duplicate key a (keys must be unique)`:       {{ID: "a", Name: "P", Price: 1, Qty: 1}, {ID: "a", Name: "Q", Price: 1, Qty: 1}},
	} {
		uitest.MustPanic(t, want, func() {
			open(t, 600, 300, func() { shop.Cart("C", lines(bad...), shop.CartOptions{}) })
		})
	}
}

func TestReceiptReadsLinesAndTotal(t *testing.T) {
	tt := open(t, 500, 400, func() {
		shop.Receipt("ITEM SHOP", []shop.ReceiptLine{{Name: "POTION", Qty: 3, Price: 30}, {Name: "TENT", Qty: 1, Price: 120}}, shop.ReceiptOptions{})
	})
	x, y, w, h := tt.Box("ITEM SHOP")
	// Feed holes run down both edges in Shade.
	if d := tt.Dots(); d.Count(x+3, y, 2, h, pixel.Shade) < 8 || d.Count(x+w-5, y, 2, h, pixel.Shade) < 8 {
		t.Fatal("no feed holes down the sides")
	}
	uitest.MustPanic(t, `shop: Receipt line "A", 0 at 1`, func() {
		open(t, 500, 400, func() {
			shop.Receipt("S", []shop.ReceiptLine{{Name: "A", Qty: 0, Price: 1}}, shop.ReceiptOptions{})
		})
	})
}

func TestSaleBadgeFlashesUnlessReduced(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		tt := uitest.Open(t, 300, 200, uitest.Options{Reduce: reduce}, func() { shop.SaleBadge(50, shop.SaleBadgeOptions{}) })
		x, y, w, h := tt.Box("SALE -50%")
		before := tt.Dots().Count(x, y, w, h, pixel.Warn)
		tt.Advance(time.Second)
		after := tt.Dots().Count(x, y, w, h, pixel.Warn)
		if flashed := before != after; flashed == reduce {
			t.Errorf("reduce %v: Warn dots went %d to %d", reduce, before, after)
		}
	}
	uitest.MustPanic(t, "shop: SaleBadge of 100%", func() {
		open(t, 300, 200, func() { shop.SaleBadge(100, shop.SaleBadgeOptions{}) })
	})
}

func TestCouponCopiesQuietly(t *testing.T) {
	copied := 0
	tt := open(t, 600, 200, func() {
		shop.Coupon("10% OFF", "SECRET42", shop.CouponOptions{OnCopy: func() { copied++ }})
	})
	log := logged(func() { tt.Click("COPY") })
	if tt.Clipboard() != "SECRET42" || copied != 1 || !tt.HasText("COPIED!") || strings.Contains(log, "SECRET42") {
		t.Fatalf("clipboard %q; log:\n%s", tt.Clipboard(), log)
	}
}

func TestCouponSaysCopiedForTwoSeconds(t *testing.T) {
	tt := open(t, 400, 200, func() { shop.Coupon("10% OFF", "UPUP", shop.CouponOptions{}) })
	tt.Click("COPY")
	tt.Advance(1500 * time.Millisecond)
	if !tt.HasText("COPIED!") {
		t.Errorf("after 1.5s the button does not say COPIED!: %q", tt.Texts())
	}
	tt.Advance(600 * time.Millisecond)
	if !tt.HasText("COPY") {
		t.Errorf("after 2.1s the button does not say COPY: %q", tt.Texts())
	}
}
