// Package shop holds prices, carts, rewards and trading components.
package shop

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Currency is what a price is counted in.
type Currency int

const (
	Gold Currency = iota
	Gems
)

// coin is a currency's icon and word; unknown ones panic.
func coin(k pixel.Kit, cur Currency) (*pixel.Sprite, string) {
	switch cur {
	case Gold:
		return icon.Coin, k.Msg("coins")
	case Gems:
		return icon.Gem, k.Msg("gems")
	}
	panic(fmt.Sprintf("shop: unknown currency %d", cur))
}

// amount checks n is not negative and prints it.
func amount(name string, n int) string {
	if n < 0 {
		panic(fmt.Sprintf("shop: %s amount %d is negative", name, n))
	}
	return strconv.Itoa(n)
}

// need panics when a component lacks a required part.
func need(component, label string, ok bool, what string) {
	switch {
	case ok:
	case label == "":
		panic(fmt.Sprintf("shop: %s requires non-nil %s", component, what))
	default:
		panic(fmt.Sprintf("shop: %s %q requires non-nil %s", component, label, what))
	}
}

// getter reads any list; a plain slice stays as given.
func getter[T any, V ui.ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	}
	return any(v).(*ui.Async[[]T]).Get
}

// money draws a currency icon and amount, named for readers.
func money(k pixel.Kit, cur Currency, n func() int, slot pixel.Slot) ui.Element {
	sp, word := coin(k, cur)
	s := ui.NewMemo(func() string { return amount("money", n()) })
	el := ui.Box().Role(ui.RoleText).Label(func() string { return s.Get() + " " + word })
	el.Style(style.Width(func() float32 { return k.D(14 + pixel.Measure(s.Get())) }), style.Height(k.D(pixel.LineHeight)))
	pixel.Paint(k, el, func(g pixel.Canvas) {
		g.Sprite(0, 2, sp, 0, pixel.Warn, 1)
		g.Text(14, 0, s.Peek(), slot, 1)
	}, func() { s.Get() })
	return el
}
