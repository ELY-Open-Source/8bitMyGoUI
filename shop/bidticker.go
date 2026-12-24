package shop

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/datetime"
	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Bid is an offer by a bidder at a time.
type Bid struct {
	// ID keys the row and lasts with the bid.
	ID     string
	Bidder string
	Amount int
	At     time.Time
}

type BidTickerOptions struct {
	Currency Currency
	// Width is in dots; zero means 240.
	Width int
}

// ranked is a bid and whether it wears the crown.
type ranked struct {
	Bid
	crowned bool
}

// BidTicker lists bids, newest first, crowning the highest.
func BidTicker[V ui.ListValue[Bid]](text string, bids V, o BidTickerOptions) ui.Element {
	need("BidTicker", text, !pixel.IsNil(bids), "bids")
	k, read := pixel.K(), getter[Bid](bids)
	_, word := coin(k, o.Currency)
	width := pixel.Or("BidTicker Width", o.Width, 240)
	// newest is the checked bids, last first.
	newest := func() []ranked {
		all, ids, top := read(), map[string]bool{}, -1
		out := make([]ranked, len(all))
		for i, b := range all {
			amount("BidTicker", b.Amount)
			if b.Bidder == "" || b.At.IsZero() {
				panic(fmt.Sprintf("shop: BidTicker bid %d has no bidder or time", i))
			}
			if ids[b.ID] {
				panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("shop: BidTicker %q", text), b.ID))
			}
			ids[b.ID] = true
			// The first to reach the highest keeps the crown.
			if top < 0 || b.Amount > all[top].Amount {
				top = i
			}
			out[i] = ranked{Bid: b}
		}
		if top >= 0 {
			out[top].crowned = true
		}
		slices.Reverse(out)
		return out
	}
	list := ui.Column().Role(ui.RoleList).Label(text)
	list.Style(style.Width(k.D(width)), style.Gap(k.D(2)))
	list.Description(func() string {
		for _, b := range newest() {
			if b.crowned {
				return fmt.Sprintf(k.Msg("highest"), b.Bidder, b.Amount, word)
			}
		}
		return ""
	})
	return list.Children(func() {
		// New bids come in on top; rows keep keys.
		pixel.For(newest, func(b ranked) string { return b.ID }, func(b ranked) {
			row := ui.Row().Role(ui.RoleListItem)
			row.Style(style.Width(style.Fill), style.Gap(k.D(4)), style.Align(style.Center))
			row.Children(func() {
				crown := ui.Box().Style(style.Width(k.D(12)), style.Height(k.D(12)))
				pixel.Paint(k, crown, func(g pixel.Canvas) {
					if b.crowned {
						g.Sprite(0, 0, icon.Crown, 0, pixel.Ink, 1)
					}
				}, nil)
				ink := pixel.Ink
				if b.crowned {
					ink = pixel.Warn
				}
				pixel.Text(b.Bidder, pixel.TextOptions{Wrap: true, MaxLines: 1, Slot: ink}).Style(style.Grow(1))
				money(k, o.Currency, func() int { return b.Amount }, ink)
				datetime.RelativeTime(b.At, datetime.RelativeTimeOptions{})
			})
		})
		pixel.Show(func() bool { return len(read()) == 0 }, func() {
			pixel.Text(k.Msg("empty"), pixel.TextOptions{Slot: pixel.Faint})
		})
	})
}
