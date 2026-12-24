package shop_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/internal/uitest"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
	"github.com/ELY-Open-Source/8bitMyGoUI/shop"
)

func TestLimitsHoldAtTheEdgeOfInt(t *testing.T) {
	cart := lines(shop.CartLine{ID: "b", Name: "BIG", Price: math.MaxInt/2 + 1, Qty: 1})
	tt := open(t, 600, 300, func() { shop.Cart("Cart", cart, shop.CartOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if q := cart.Peek()[0].Qty; q != 1 {
		t.Fatalf("a raise past int took the cart to %d", q)
	}
	n := ui.NewSignal(math.MaxInt)
	tt = open(t, 600, 200, func() {
		shop.Quantity("Q", n, shop.QuantityOptions{Max: func() int { return math.MaxInt }})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if n.Peek() != math.MaxInt {
		t.Fatalf("+ at the top wrapped to %d", n.Peek())
	}
}

func TestCheckoutTurnsItsContentOff(t *testing.T) {
	pressed := 0
	tt := open(t, 600, 300, func() {
		shop.Checkout("Checkout", ui.NewSignal(0), shop.CheckoutOptions{}, func() {
			input.Button("EDIT CART", func() { pressed++ }, input.ButtonOptions{})
		}).Disabled(true)
	})
	tt.Click("EDIT CART")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if pressed != 0 {
		t.Fatalf("a disabled checkout's content took %d presses", pressed)
	}
}

func TestVendingKeysSpeakTheLocale(t *testing.T) {
	tt := open(t, 700, 400, func() {
		shop.VendingMachine("Machine", func() (s [16]shop.Snack) { return s }, ui.NewSignal(0), shop.VendingMachineOptions{})
	})
	x, y, _, _ := tt.Box("KEYPAD")
	// OK is the last key: a Good check.
	if tt.Dots().Count(x+22, y+36, 22, 18, pixel.Good) == 0 {
		t.Fatal("OK is not drawn as a check")
	}
}

func TestCheckoutKeepsFocusAndVeilsWhenOff(t *testing.T) {
	step := ui.NewSignal(0)
	tt := open(t, 600, 300, func() {
		shop.Checkout("Checkout", step, shop.CheckoutOptions{}, func() {
			// Step two says more, which would move the buttons.
			for range step.Peek() + 1 {
				pixel.Text("line", pixel.TextOptions{})
			}
		})
	})
	tt.Click("NEXT ▶")
	tt.Key(0, ui.KeyEnter)
	if step.Peek() != 2 {
		t.Fatalf("NEXT, then Enter on it, reached step %d", step.Peek())
	}
	shot := func(off bool) int {
		tt := open(t, 600, 300, func() {
			shop.Checkout("Checkout", ui.NewSignal(0), shop.CheckoutOptions{}, func() {
				input.Button("EDIT CART", func() {}, input.ButtonOptions{})
			}).Disabled(off)
		})
		x, y, w, h := tt.Box("EDIT CART")
		return tt.Dots().Count(x, y, w, h, pixel.Face)
	}
	// Off, the content wears the Face checker veil.
	if on, off := shot(false), shot(true); on == off {
		t.Fatalf("EDIT CART looks the same off: %d Face dots", on)
	}
	// The veil follows a checkout turned off later.
	off := ui.NewSignal(false)
	live := open(t, 600, 300, func() {
		shop.Checkout("Checkout", ui.NewSignal(0), shop.CheckoutOptions{}, func() {
			pixel.Text("CART", pixel.TextOptions{})
		}).Disabled(off)
	})
	x, y, w, h := live.Box("CART")
	on := live.Dots().Count(x, y, w, h, pixel.Face)
	uitest.Set(live, off, true)
	if now := live.Dots().Count(x, y, w, h, pixel.Face); now <= on {
		t.Fatalf("turned off, CART has %d Face dots from %d", now, on)
	}
	uitest.Set(live, off, false)
	if now := live.Dots().Count(x, y, w, h, pixel.Face); now != on {
		t.Fatalf("back on, CART has %d Face dots from %d", now, on)
	}
}

func TestMissingPartsPanic(t *testing.T) {
	n := func() int { return 0 }
	cases := map[string]func(){
		"shop: Wallet requires non-nil gold":        func() { shop.Wallet(nil, n, shop.WalletOptions{}) },
		"shop: Wallet requires non-nil gems":        func() { shop.Wallet(n, nil, shop.WalletOptions{}) },
		`shop: Cart "C" requires non-nil lines`:     func() { shop.Cart("C", nil, shop.CartOptions{}) },
		`shop: Quantity "Q" requires non-nil value`: func() { shop.Quantity("Q", nil, shop.QuantityOptions{}) },
	}
	ran := 0
	for want, build := range cases {
		t.Run(want, func(t *testing.T) {
			ran++
			uitest.MustPanic(t, want, func() { open(t, 300, 200, build) })
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestCheckoutStepsStartFresh(t *testing.T) {
	step, sel := ui.NewSignal(0), ui.NewSignal(0)
	rows := make([]int, 60)
	for i := range rows {
		rows[i] = i
	}
	tt := open(t, 600, 400, func() {
		shop.Checkout("Checkout", step, shop.CheckoutOptions{}, func() {
			// Each step shows a long list in the same place.
			at := step.Peek()
			names := func(i int) string { return fmt.Sprintf("%drow %d", at, i) }
			data.List("List", rows, func(i int) int { return i }, sel, data.ListOptions[int]{Height: 60}, names, func(i int) {
				pixel.Text(names(i), pixel.TextOptions{})
			})
		})
	})
	r := tt.Find("List") // a row takes it
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyEnd)
	tt.Click("NEXT ▶")
	// The new step's list starts at its top.
	if !tt.Shows("1row 0") {
		t.Fatalf("step two's list kept the old scroll: %q", tt.Texts())
	}
}
