package navigation

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/icon"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Pagination steps through pages; the current one is sunken.
func Pagination(text string, page *ui.Signal[int], total int) ui.Element {
	needs("Pagination", text, page != nil, "non-nil page signal")
	k := pixel.K()
	check(page.Peek(), total)
	root := ui.Row().Style(style.Gap(k.D(2)), style.Align(style.Center)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(text)
	ui.Effect(func() { check(page.Get(), total) })
	set := func(p int) {
		if p != page.Peek() {
			page.Set(p)
			slog.Debug("8bit: page", "label", text, "page", p)
			root.SetChanged()
		}
	}
	arrow := func(art *pixel.Sprite, name string, d int, end func() bool) {
		el := input.IconButton(pixel.Fixed(art), name, func() { set(page.Peek() + d) }, input.IconButtonOptions{Size: input.Small})
		el.Disabled(ui.NewMemo(end))
		pixel.Park(el, end)
	}
	root.Children(func() {
		arrow(icon.ChevronLeft, k.Msg("prev"), -1, func() bool { return page.Get() == 1 })
		// Keys keep each button's focus as the pages shift.
		pixel.For(func() []int { return pages(page.Get(), total) }, func(p int) int { return p }, func(p int) {
			if p < 0 {
				pixel.Text("…", pixel.TextOptions{Slot: pixel.Faint})
				return
			}
			on := ui.NewSignal(p == page.Peek())
			ui.Watch(func() bool { return page.Get() == p }, func(now, _ bool) { on.Set(now) })
			input.Toggle(strconv.Itoa(p), on, input.ToggleOptions{Size: input.Small}).OnChange(func() {
				on.Set(true)
				set(p)
			})
		})
		arrow(icon.ChevronRight, k.Msg("next"), 1, func() bool { return page.Get() == total })
	})
	return root
}

// pages lists 1, those round p, n; gaps negative.
func pages(p, n int) []int {
	var out []int
	for i := 1; i <= n; i++ {
		switch {
		case i == 1 || i == n || i >= p-1 && i <= p+1:
			out = append(out, i)
		case len(out) > 0 && out[len(out)-1] > 0:
			gap := -2
			if out[len(out)-1] == 1 {
				gap = -1
			}
			out = append(out, gap)
		}
	}
	return out
}

// check panics on a page outside 1 to total.
func check(page, total int) {
	if total < 1 || page < 1 || page > total {
		panic(fmt.Sprintf("navigation: page %d of %d", page, total))
	}
}
