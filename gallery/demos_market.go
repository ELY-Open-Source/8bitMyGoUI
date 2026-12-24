package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/shop"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var marketEntries = []Entry{
	{444, "Quantity", "数量", "shop", "- and + within limits. The side at its limit fades.", demoQuantity},
	{445, "PricingTiers", "价格方案", "shop", "Bronze, silver and gold. Gold comes with a hat.", demoPricingTiers},
	{446, "Coupon", "优惠码", "shop", "A ticket with notched edges. COPY takes the code.", demoCoupon},
	{447, "DailyReward", "每日福利", "shop", "Seven days, seven chests. Come back daily; today's is ready.", demoDailyReward},
	{448, "BidTicker", "竞价", "shop", "The latest bids on top; the highest wears the crown.", demoBidTicker},
	{449, "TradeWindow", "交易框", "shop", "Two offers. Both must confirm, and any change takes the confirms back.", demoTradeWindow},
	{450, "VendingMachine", "自动售货机", "shop", "Type a code like B3 and press OK. Credit first, snacks after.", demoVendingMachine},
}

func demoQuantity(log func(string)) {
	qty := ui.NewSignal(1)
	shop.Quantity("Potions", qty, shop.QuantityOptions{Min: 1, Max: pixel.Fixed(9)}).OnChange(func() {
		log(fmt.Sprintf("%d potions", qty.Peek()))
	})
}

func demoPricingTiers(log func(string)) {
	tier := ui.NewSignal(-1)
	shop.PricingTiers("Plans", [3]shop.Tier{
		{Price: 0, Perks: []string{"1 SAVE SLOT", "ADS"}},
		{Price: 5, Perks: []string{"3 SAVE SLOTS", "NO ADS"}},
		{Price: 9, Perks: []string{"99 SLOTS", "NO ADS", "A HAT"}},
	}, tier, shop.PricingTiersOptions{Currency: shop.Gems}).OnChange(func() {
		log([]string{"bronze", "silver", "gold"}[tier.Peek()])
	})
}

func demoCoupon(log func(string)) {
	shop.Coupon("10% OFF", "UPUPDOWNDOWN", shop.CouponOptions{OnCopy: func() { log("code copied") }})
}

func demoDailyReward(log func(string)) {
	days := ui.NewSignalFunc([]bool{true, false, true, false, false, false, false}, nil)
	shop.DailyReward("Rewards", 4, days).OnChange(func() { log("claimed day 4") })
}

func demoBidTicker(log func(string)) {
	now := ui.Current().Now()
	shop.BidTicker("Bids", []shop.Bid{
		{ID: "1", Bidder: "Aria", Amount: 120, At: now.Add(-9 * time.Minute)},
		{ID: "2", Bidder: "Brom", Amount: 150, At: now.Add(-6 * time.Minute)},
		{ID: "3", Bidder: "Cass", Amount: 140, At: now.Add(-40 * time.Second)},
	}, shop.BidTickerOptions{})
}

func demoTradeWindow(log func(string)) {
	k := pixel.K()
	mine := ui.NewSignalFunc([]data.Item{{Sprite: icon.Sword, Name: "Sword"}}, nil)
	trade := ui.NewSignal(shop.Trade{})
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		window := shop.TradeWindow("Trade", "Brom", mine, []data.Item{{Sprite: icon.Gem, Name: "Gem", Count: 3}}, trade,
			shop.TradeWindowOptions{OnTrade: func() { log("traded") }})
		window.OnChange(func() { log(fmt.Sprintf("you %v, Brom %v", trade.Peek().Mine, trade.Peek().Theirs)) })
		ui.Row().Style(style.Gap(k.D(6))).Children(func() {
			input.Button("BROM CONFIRMS", func() {
				t := trade.Peek()
				t.Theirs = true
				trade.Set(t)
				log("Brom confirms")
			}, input.ButtonOptions{Size: input.Small})
			input.Button("ADD POTION", func() {
				mine.Set(append(slices.Clone(mine.Peek()), data.Item{Sprite: icon.Potion, Name: "Potion"}))
				log("you add a potion")
			}, input.ButtonOptions{Size: input.Small})
		})
	})
}

// snacks fill the machine: A1 to D4, three of each.
var snacks = func() (out [16]shop.Snack) {
	sprites := []*pixel.Sprite{icon.Potion, icon.Gem, icon.Heart, icon.Star, icon.Coin, icon.Flower, icon.Leaf, icon.Drop, icon.Sun, icon.Moon, icon.Cloud, icon.Snowflake, icon.Bolt, icon.Gift, icon.Book, icon.Key}
	names := []string{"POTION", "GEM", "HEART", "STAR", "COIN", "FLOWER", "LEAF", "DROP", "SUN", "MOON", "CLOUD", "SNOW", "BOLT", "GIFT", "BOOK", "KEY"}
	for i := range out {
		out[i] = shop.Snack{Name: names[i], Sprite: sprites[i], Price: 10 + i%4*10, Stock: 3 - i%5/4*3}
	}
	return out
}()

func demoVendingMachine(log func(string)) {
	k := pixel.K()
	credit := ui.NewSignal(100)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		shop.VendingMachine("Machine", pixel.Fixed(snacks), credit, shop.VendingMachineOptions{OnVend: func(i int) {
			log(fmt.Sprintf("vended %s, credit %d", snacks[i].Name, credit.Peek()))
		}})
		input.Button("INSERT COIN", func() {
			credit.Set(credit.Peek() + 10)
			log(fmt.Sprintf("credit %d", credit.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}
