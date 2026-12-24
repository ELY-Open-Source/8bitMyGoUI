package code

import (
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type FPSMeterOptions struct {
	// Width and Height are dots; zeros mean 120 by 40.
	Width, Height int
}

// frameStats are the shown frames and what they tell.
type frameStats struct {
	shown         []time.Duration
	p50, p95, top time.Duration
	head          string
}

// FPSMeter draws frame times as bars, newest right, with percentiles.
func FPSMeter[V ui.ListValue[time.Duration]](text string, frames V, o FPSMeterOptions) ui.Element {
	need("FPSMeter", text, "frames", frames)
	k, all := pixel.K(), list[time.Duration](frames)
	w, h := pixel.Or("FPSMeter Width", o.Width, 120), pixel.Or("FPSMeter Height", o.Height, 40)
	stats := ui.NewMemoFunc(func() frameStats {
		frames := all()
		for _, f := range frames {
			if f < 0 {
				panic(fmt.Sprintf("code: FPSMeter frame of %v", f))
			}
		}
		// Two dots a bar; the oldest scroll off the left.
		s := frameStats{shown: slices.Clone(frames[max(0, len(frames)-(w-4)/2):]), head: "P50 -  P95 -", top: 2 * time.Second / 60}
		s.p50, s.p95 = percentile(s.shown, 50), percentile(s.shown, 95)
		if len(s.shown) > 0 {
			s.head = fmt.Sprintf("P50 %.1fMS  P95 %.1fMS", ms(s.p50), ms(s.p95))
			s.top = max(s.top, slices.Max(s.shown))
		}
		return s
	}, nil)
	stats.Peek()
	el := ui.Box().Style(style.Size(k.D(w), style.Length(k.D(h+8)))).Role(ui.RoleImage).Label(text).
		Description(func() string { return stats.Get().head })
	pixel.Paint(k, el, func(g pixel.Canvas) {
		s := stats.Peek()
		body, ink, _ := dark(k.Palette().Peek())
		g.Micro(0, 0, s.head, pixel.Faint, 1)
		g.Rect(0, 8, w, h, body)
		y := func(d time.Duration) int { return 8 + h - 2 - int(int64(h-4)*int64(d)/int64(s.top)) }
		for i, f := range s.shown {
			slot := pixel.Good
			switch {
			case f > time.Second/30:
				slot = pixel.Bad
			case f > time.Second/60:
				slot = pixel.Warn
			}
			g.Rect(2+2*i, y(f), 1, 8+h-2-y(f), slot)
		}
		if len(s.shown) > 0 {
			for x := 2; x < w-2; x += 2 {
				g.Dot(x, y(s.p50), ink)
				g.Dot(x+1, y(s.p95), pixel.Warn)
			}
		}
	}, func() { stats.Get() })
	return el
}

// percentile is the nearest-rank q of ds; empty is 0.
func percentile(ds []time.Duration, q int) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(ds))
	return s[max(0, (q*len(s)+99)/100-1)]
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
