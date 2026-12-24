package gallery

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/shop"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shopEntries = []Entry{
	{436, "PriceTag", "价签", "shop", "A coin and a number. On sale, the old price gets a line through it.", demoPriceTag},
	{437, "Wallet", "钱包", "shop", "Gold and gems. Earn some and watch the digits roll.", demoWallet},
	{438, "ShopItem", "商品卡", "shop", "A ware on the shelf: sprite, name, price, BUY. Short of gold, BUY sits out.", demoShopItem},
	{439, "Cart", "购物车", "shop", "What you are about to buy, how many, and how much it all costs.", demoCart},
	{440, "Receipt", "小票", "shop", "Printed dot by dot, holes down the sides, torn at the bottom.", demoReceipt},
	{441, "Checkout", "结账", "shop", "CART, PAY, CONFIRM, and the shopkeeper says THANK YOU!", demoCheckout},
	{442, "CurrencyConvert", "兑换", "shop", "A hundred gold buys a gem. Pick how many and CONVERT.", demoCurrencyConvert},
	{443, "SaleBadge", "促销角标", "shop", "SALE on a starburst, rim flashing, as shops have always shouted.", demoSaleBadge},
}

func demoPriceTag(log func(string)) {
	k := pixel.K()
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		shop.PriceTag(120, shop.PriceTagOptions{})
		shop.PriceTag(75, shop.PriceTagOptions{Was: 150})
		shop.PriceTag(3, shop.PriceTagOptions{Currency: shop.Gems})
	})
}

func demoWallet(log func(string)) {
	k := pixel.K()
	gold := ui.NewSignal(950)
	ui.Column().Style(style.Gap(k.D(6))).Children(func() {
		shop.Wallet(gold.Get, pixel.Fixed(3), shop.WalletOptions{Digits: 5})
		input.Button("FIND GOLD", func() {
			gold.Set(gold.Peek() + 137)
			log(fmt.Sprintf("gold %d", gold.Peek()))
		}, input.ButtonOptions{Size: input.Small})
	})
}

func demoShopItem(log func(string)) {
	k := pixel.K()
	gold := ui.NewSignal(950)
	ui.Row().Style(style.Gap(k.D(6))).Children(func() {
		for _, w := range []shop.Ware{
			{Name: "POTION", Sprite: icon.Potion, Price: 30},
			{Name: "SWORD", Sprite: icon.Sword, Price: 3000},
			{Name: "SHIELD", Sprite: icon.Shield, Price: 80, Was: 120},
		} {
			shop.ShopItem(w, func() {
				gold.Set(gold.Peek() - w.Price)
				log(fmt.Sprintf("bought %s, %d gold left", w.Name, gold.Peek()))
			}, shop.ShopItemOptions{Short: func() bool { return gold.Get() < w.Price }})
		}
	})
}

func demoCart(log func(string)) {
	lines := ui.NewSignalFunc([]shop.CartLine{
		{ID: "POTION", Name: "POTION", Price: 30, Qty: 3}, {ID: "ETHER", Name: "ETHER", Price: 45, Qty: 1},
		{ID: "PHOENIX FEATHER", Name: "PHOENIX FEATHER", Price: 200, Qty: 2},
	}, nil)
	cart := shop.Cart("Cart", lines, shop.CartOptions{OnRemove: func(id string) {
		log("removed " + id)
		lines.Set(slices.DeleteFunc(slices.Clone(lines.Peek()), func(l shop.CartLine) bool { return l.ID == id }))
	}})
	cart.OnChange(func() { log("quantity changed") })
}

func demoReceipt(log func(string)) {
	shop.Receipt("ITEM SHOP", []shop.ReceiptLine{
		{Name: "POTION", Qty: 3, Price: 30}, {Name: "ETHER", Qty: 1, Price: 45}, {Name: "TENT", Qty: 1, Price: 120},
	}, shop.ReceiptOptions{Time: time.Date(1997, 1, 31, 18, 42, 0, 0, time.UTC)})
}

func demoCheckout(log func(string)) {
	step := ui.NewSignal(0)
	flow := shop.Checkout("Checkout", step, shop.CheckoutOptions{OnDone: func() { log("order placed") }}, func() {
		pixel.Text(func() string {
			return []string{"3 ITEMS, 375 GOLD", "PAY WITH: GOLD", "DELIVER TO: THE INN"}[step.Get()]
		}, pixel.TextOptions{})
	})
	flow.OnChange(func() { log(fmt.Sprintf("step %d", step.Peek()+1)) })
}

func demoCurrencyConvert(log func(string)) {
	gold, gems := ui.NewSignal(950), ui.NewSignal(3)
	shop.CurrencyConvert("Exchange", gold, gems, shop.CurrencyConvertOptions{OnConvert: func(n int) {
		log(fmt.Sprintf("bought %d gems, %d gold left", n, gold.Peek()))
	}})
}

func demoSaleBadge(log func(string)) {
	k := pixel.K()
	ui.Row().Style(style.Gap(k.D(8))).Children(func() {
		shop.SaleBadge(50, shop.SaleBadgeOptions{})
		shop.SaleBadge(10, shop.SaleBadgeOptions{})
	})
}
