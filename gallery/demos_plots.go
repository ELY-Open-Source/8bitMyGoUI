package gallery

import (
	"fmt"
	"math"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/chart"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var plotEntries = []Entry{
	{231, "BulletChart", "子弹图", "chart", "Progress against a goal, over bands of poor, fine and great.", demoBulletChart},
	{232, "Funnel", "漏斗图", "chart", "From SEEN to BOUGHT at the item shop. Most just window-shop.", demoFunnel},
	{233, "Waterfall", "瀑布图", "chart", "Your wallet through a day: green steps up, red steps down.", demoWaterfall},
	{234, "Treemap", "矩形树图", "chart", "The bag by weight, tiled into near squares.", demoTreemap},
	{235, "Candlestick", "K线图", "chart", "Potion prices. Green days rose, red days fell.", demoCandlestick},
	{236, "BoxPlot", "箱线图", "chart", "Rolls by die: the middle half in the box, the ends on whiskers.", demoBoxPlot},
	{237, "StepChart", "阶梯图", "chart", "Hero level by week. It only ever steps.", demoStepChart},
	{238, "ProgressRing", "进度环", "chart", "Clockwise from twelve, a pixel arc at a time.", demoProgressRing},
	{239, "Legend", "图例", "chart", "Click a hero to hide or show their line.", demoLegend},
	{240, "Axis", "坐标轴", "chart", "Ticks and micro labels, across or down.", demoAxis},
	{241, "Crosshair", "十字线", "chart", "Hover the chart; the crosshair reads every line.", demoCrosshair},
	{242, "PolarArea", "极坐标图", "chart", "Equal turns, each reaching out by its value.", demoPolarArea},
	{243, "Pyramid", "金字塔图", "chart", "Heroes and monsters back to back, by level.", demoPyramid},
	{244, "SpectrumBars", "频谱条", "chart", "Bars dance in segments; peak dots fall behind them.", demoSpectrumBars},
	{245, "WinLoss", "胜负图", "chart", "Wins up, losses down, draws a dash. PLAY for one more.", demoWinLoss},
}

func demoBulletChart(log func(string)) {
	k := pixel.K()
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		pixel.Text("Quest XP: 62 of 80", pixel.TextOptions{Slot: pixel.Faint})
		chart.BulletChart("Quest XP", 62, 80, []float64{40, 70, 100}, chart.BulletChartOptions{Width: 200})
	})
}

func demoFunnel(log func(string)) {
	chart.Funnel("Item shop", []chart.Slice{{Name: "SEEN", Value: 120}, {Name: "CLICKED", Value: 64}, {Name: "IN CART", Value: 30},
		{Name: "BOUGHT", Value: 12}}, chart.FunnelOptions{Width: 200})
}

func demoWaterfall(log func(string)) {
	chart.Waterfall("Wallet", []string{"QUEST", "INN", "SHOP", "LOOT", "TAX"}, []float64{40, -8, -25, 18, -5}, chart.WaterfallOptions{Width: 200, Height: 90})
}

func demoTreemap(log func(string)) {
	chart.Treemap("Bag weight", []chart.Slice{{Name: "ARMOR", Value: 10}, {Name: "SWORD", Value: 8}, {Name: "SHIELD", Value: 6},
		{Name: "HERBS", Value: 2}, {Name: "KEYS", Value: 1}, {Name: "MAP", Value: 1}}, chart.TreemapOptions{Width: 200, Height: 90})
}

func demoCandlestick(log func(string)) {
	chart.Candlestick("Potion price", []chart.Candle{
		{Label: "MON", Open: 10, High: 14, Low: 9, Close: 13}, {Label: "TUE", Open: 13, High: 15, Low: 8, Close: 9},
		{Label: "WED", Open: 9, High: 12, Low: 7, Close: 11}, {Label: "THU", Open: 11, High: 18, Low: 11, Close: 17},
		{Label: "FRI", Open: 17, High: 17, Low: 12, Close: 13},
	}, chart.CandlestickOptions{Width: 200, Height: 90})
}

func demoBoxPlot(log func(string)) {
	chart.BoxPlot("Rolls", []chart.Series{
		{ID: "d6", Name: "D6", Values: []float64{1, 2, 3, 3, 4, 5, 6}},
		{ID: "d8", Name: "D8", Values: []float64{1, 3, 4, 5, 5, 7, 8}},
		{ID: "d12", Name: "D12", Values: []float64{2, 4, 6, 7, 9, 11, 12}},
	}, chart.BoxPlotOptions{Width: 200, Height: 90})
}

func demoStepChart(log func(string)) {
	chart.StepChart("Level", []string{"W1", "W2", "W3", "W4", "W5", "W6"}, []float64{1, 3, 3, 4, 7, 8}, chart.StepChartOptions{Width: 200, Height: 90, Slot: pixel.Magic})
}

func demoProgressRing(log func(string)) {
	k := pixel.K()
	since := ui.NewSignal(time.Time{})
	const step, steps = time.Second / 10, 40
	now := pixel.At(func(now time.Time) time.Time {
		if d := max(0, now.Sub(since.Get())); d < steps*step {
			return now.Add(step - d%step)
		}
		return now
	})
	// The pretend download takes four seconds.
	done := func() int { return int(min(max(0, now.Get().Sub(since.Get()))/step, steps)) }
	busy := func() bool { return done() < steps }
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.ProgressRing("Download", func() float64 { return float64(done()) / steps }, chart.ProgressRingOptions{Size: 48})
		c := ui.Current()
		start := input.Button("DOWNLOAD", func() {
			since.Set(c.Now())
			log("downloading more RAM")
		}, input.ButtonOptions{}).Disabled(busy)
		pixel.Park(start, busy)
	})
}

func demoLegend(log func(string)) {
	k := pixel.K()
	hidden := ui.NewSet[string]()
	shown := func() []chart.Series {
		var out []chart.Series
		for _, h := range heroes {
			if !hidden.Has(h.ID) {
				out = append(out, h)
			}
		}
		return out
	}
	ui.Column().Style(s.Gap(k.D(4))).Children(func() {
		chart.Legend("Heroes", heroes, hidden).OnChange(func() {
			off := make([]bool, len(heroes))
			for i, h := range heroes {
				off[i] = hidden.PeekHas(h.ID)
			}
			log(fmt.Sprintf("hidden %v", off))
		})
		chart.LineChart("Hero HP", week, shown, chart.LineChartOptions{Width: 200, Height: 90})
	})
}

func demoAxis(log func(string)) {
	k := pixel.K()
	ui.Row().Style(s.Gap(k.D(12)), s.Align(s.Center)).Children(func() {
		chart.Axis(chart.AxisOptions{Labels: []string{"LOW", "MID", "HIGH"}, Vertical: true, Length: 60})
		chart.Axis(chart.AxisOptions{Min: 0, Max: 250, Length: 160})
	})
}

func demoCrosshair(log func(string)) {
	chart.Crosshair("Hero HP", week, heroes, chart.CrosshairOptions{Width: 200, Height: 90})
}

func demoPolarArea(log func(string)) {
	chart.PolarArea("Rain", []chart.Slice{{Name: "SPRING", Value: 6, Slot: pixel.Good}, {Name: "SUMMER", Value: 3, Slot: pixel.Warn},
		{Name: "AUTUMN", Value: 8, Slot: pixel.Bad}, {Name: "WINTER", Value: 4, Slot: pixel.Info}}, chart.PolarAreaOptions{Size: 80})
}

func demoPyramid(log func(string)) {
	chart.Pyramid("By level", []string{"LV 1-9", "LV 10-19", "LV 20-29", "LV 30+"},
		chart.Series{ID: "heroes", Name: "HEROES", Values: []float64{40, 26, 12, 4}, Slot: pixel.Info},
		chart.Series{ID: "monsters", Name: "MONSTERS", Values: []float64{60, 30, 18, 9}, Slot: pixel.Bad}, chart.PyramidOptions{Width: 220})
}

func demoSpectrumBars(log func(string)) {
	k := pixel.K()
	play := ui.NewSignal(true)
	moving := func() bool { return play.Get() && !k.Reduce().Get() }
	now := pulse(8, moving)
	levels := func() []float64 {
		n := 0
		if moving() {
			n = int(now.Get().UnixNano() / int64(time.Second/8))
		}
		levels := make([]float64, 12)
		for i := range levels {
			// A made-up song: a slow swell times a quick wobble.
			t, f := float64(n), float64(i)
			levels[i] = 0.5 + 0.45*math.Sin(t*0.7+f*1.3)*math.Sin(t*0.13+f*0.4)
		}
		return levels
	}
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.SpectrumBars("Music", levels, chart.SpectrumBarsOptions{Segments: 12})
		input.Toggle("PLAY", play, input.ToggleOptions{Size: input.Small}).OnChange(func() {
			log(fmt.Sprintf("play %v", play.Peek()))
		})
	})
}

// pulse is the time at each fps frame while on.
func pulse(fps int, on func() bool) ui.Reader[time.Time] {
	d := time.Second / time.Duration(fps)
	return pixel.At(func(now time.Time) time.Time {
		if !on() {
			return now
		}
		return now.Add(d - time.Duration(now.UnixNano())%d)
	})
}

func demoWinLoss(log func(string)) {
	k := pixel.K()
	dice, _ := chartDice()
	matches := ui.NewSignalFunc([]int{1, 1, -1, 1, 0, -1, 1, 1}, nil)
	ui.Row().Style(s.Gap(k.D(8)), s.Align(s.Center)).Children(func() {
		chart.WinLoss("Arena", matches, chart.WinLossOptions{})
		input.Button("PLAY", func() {
			r := dice.IntN(3) - 1
			// The strip keeps the last twenty matches.
			old := matches.Peek()
			matches.Set(append(slices.Clone(old[max(0, len(old)-19):]), r))
			log([]string{"lost", "draw", "won"}[r+1])
		}, input.ButtonOptions{Size: input.Small})
	})
}
