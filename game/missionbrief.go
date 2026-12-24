package game

import (
	"log/slog"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// MissionBrief sets the map beside the objectives and START.
func MissionBrief[R ui.ListValue[string], M ui.ListValue[Marker]](q func() Quest, area R, at func() Spot, marks M, onStart func()) ui.Element {
	k := pixel.K()
	need("MissionBrief", "", "non-nil q", q)
	need("MissionBrief", "", "non-nil onStart", onStart)
	title := func() string { return q().Title }
	row := ui.Row().Style(style.Gap(k.D(10)), style.Align(style.Start)).Role(ui.RoleGroup).Label(title)
	return row.Children(func() {
		// The map's name follows the quest's title.
		Minimap(ui.Untrack(title), area, nil, at, marks, MinimapOptions{Cell: 5}).Label(title)
		ui.Column().Style(style.Gap(k.D(8))).Children(func() {
			QuestTracker(q, QuestTrackerOptions{})
			input.Button(k.Msg("start"), func() {
				slog.Debug("8bit: mission start", "quest", title())
				onStart()
			}, input.ButtonOptions{Variant: pixel.Fixed(input.Primary)})
		})
	})
}
