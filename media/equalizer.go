package media

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type EqualizerOptions struct {
	// Height is each fader's travel; zero means 64.
	Height int
	// OnBand hears which band the user moved.
	OnBand func(id string)
}

// Equalizer sets each band's gain, ±12 dB, on faders.
func Equalizer[V ui.ListValue[input.Option]](text string, bands V, gains *ui.Signal[[]float64], o EqualizerOptions) ui.Element {
	need("Equalizer", text, "bands", bands)
	need("Equalizer", text, "gains", gains)
	k, list := pixel.K(), reader[input.Option](bands)
	if len(ui.Untrack(list)) == 0 {
		panic(fmt.Sprintf("media: Equalizer has %d bands and %d gains", 0, len(ui.Untrack(gains.Get))))
	}
	check(func() {
		b, all := list(), gains.Get()
		if len(b) != len(all) {
			panic(fmt.Sprintf("media: Equalizer has %d bands and %d gains", len(b), len(all)))
		}
		for i, g := range all {
			if !(g >= -12 && g <= 12) {
				panic(fmt.Sprintf("media: Equalizer band %q gain %v outside ±12", b[i].Label, g))
			}
		}
	})
	row := ui.Row().Style(style.Gap(k.D(6))).Role(ui.RoleGroup).Label(text)
	return row.Children(func() {
		pixel.For(bands, func(b input.Option) string { return b.ID }, func(b input.Option) {
			at := func() int { return slices.IndexFunc(list(), func(o input.Option) bool { return o.ID == b.ID }) }
			v := ui.NewSignal(0.0)
			ui.Watch(func() float64 {
				if i, all := at(), gains.Get(); i >= 0 && i < len(all) {
					return all[i]
				}
				return 0
			}, func(g, _ float64) { v.Set(g) })
			ui.Column().Style(style.Gap(k.D(2)), style.Align(style.Center)).Children(func() {
				input.Fader(b.Label, v, input.FaderOptions{Min: -12, Max: 12, Height: o.Height}).OnChange(func() {
					i, all := ui.Untrack(at), slices.Clone(gains.Peek())
					if i < 0 || i >= len(all) || all[i] == v.Peek() {
						return
					}
					all[i] = v.Peek()
					gains.Set(all)
					slog.Debug("8bit: equalizer", "label", text, "band", b.Label, "gain", all[i])
					row.SetChanged()
					if o.OnBand != nil {
						o.OnBand(b.ID)
					}
				})
				mark := ui.Box().Style(size(k, pixel.MicroWidth(b.Label), 5))
				pixel.Paint(k, mark, func(g pixel.Canvas) { g.Micro(0, 0, b.Label, pixel.Faint, 1) }, nil)
			})
		})
	})
}
