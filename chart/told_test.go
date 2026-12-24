package chart_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFixedChartsTellTheirData(t *testing.T) {
	const (
		four  = "MON 1, TUE 2, WED 3, THU 4"
		both  = "HP: MON 10, TUE 30, WED 20, THU 40; MP: MON 5, TUE 5, WED 15, THU 10"
		parts = "A 3, B 1"
	)
	type told struct {
		role       ui.AccessRole
		name, data string
	}
	want := map[string]told{
		"AreaChart":  {ui.RoleImage, "x", four},
		"Axis":       {ui.RoleImage, "0–100", "0, 20, 40, 60, 80, 100"},
		"BarChart":   {ui.RoleImage, "x", four},
		"BoxPlot":    {ui.RoleImage, "x", "HP 10, 17.5, 25, 32.5, 40; MP 5, 5, 7.5, 11.25, 15"},
		"Bubble":     {ui.RoleImage, "x", "(1, 1) 1 (9, 9) 4"},
		"Bullet":     {ui.RoleMeter, "x", "60 / 80"},
		"Candles":    {ui.RoleImage, "x", "A 1, 4, 0, 3"},
		"Crosshair":  {ui.RoleImage, "x", both},
		"Donut":      {ui.RoleImage, "x", parts},
		"Funnel":     {ui.RoleImage, "x", parts},
		"Heatmap":    {ui.RoleImage, "x", "A: X 0, Y 9"},
		"Horizontal": {ui.RoleImage, "x", four},
		"Legend":     {ui.RoleGroup, "x", ""},
		"Pie":        {ui.RoleImage, "x", parts},
		"Polar":      {ui.RoleImage, "x", parts},
		"Pyramid":    {ui.RoleImage, "x", both},
		"Scatter":    {ui.RoleImage, "x", "(1, 1) (9, 9)"},
		"Sparkline":  {ui.RoleImage, "x", "1, 3, 2"},
		"StackedBar": {ui.RoleImage, "x", both},
		"StepChart":  {ui.RoleImage, "x", four},
		"Treemap":    {ui.RoleImage, "x", parts},
		"Waterfall":  {ui.RoleImage, "x", "MON 3, TUE -1, WED 2, THU -2"},
	}
	views := fixed()
	if len(views) != len(want) {
		t.Fatalf("%d charts, %d told", len(views), len(want))
	}
	for name, view := range views {
		w := want[name]
		if a, ok := open(t, 700, 200, view).AccessByRole(w.role, w.name); !ok || a.Description != w.data {
			t.Errorf("%s: told %q (%v), want %q", name, a.Description, ok, w.data)
		}
	}
}
