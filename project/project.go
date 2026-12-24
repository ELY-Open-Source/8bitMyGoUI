// Package project holds task, planning and team components.
package project

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Level is how urgent a task is.
type Level int

const (
	Low Level = iota
	Medium
	High
	Critical
)

var levels = [...]string{"low", "medium", "high", "critical"}

// word is a level in the locale; unknown ones panic.
func (l Level) word(k pixel.Kit) string {
	if l < Low || l > Critical {
		panic(fmt.Sprintf("project: unknown level %d", l))
	}
	return k.Msg(levels[l])
}

// Label is a named tag in a palette slot.
type Label struct {
	ID, Name string
	Slot     pixel.Slot
}

// month is a month's short name in the frame's locale.
func month(k pixel.Kit, m time.Month) string {
	return strings.Fields(k.Msg("months"))[m-1]
}

// hms prints d as H:MM:SS, or MM:SS under an hour.
func hms(d time.Duration) string {
	d = d.Truncate(time.Second)
	h, m, s := int(d.Hours()), int(d.Minutes())%60, int(d.Seconds())%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

// need panics on a missing required value.
func need(component, label, what string, v any) {
	switch {
	case v != nil && !pixel.IsNil(v):
	case label == "":
		panic(fmt.Sprintf("project: %s requires non-nil %s", component, what))
	default:
		panic(fmt.Sprintf("project: %s %q requires non-nil %s", component, label, what))
	}
}

// unique panics on twin keys, naming the component.
func unique(component, label string, seen map[string]bool, id string) {
	if seen[id] {
		panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", fmt.Sprintf("project: %s %q", component, label), id))
	}
	seen[id] = true
}

// reader reads items, following them in a binding.
func reader[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}

// fixedEmpty tells a plain empty slice; followed lists may empty.
func fixedEmpty[T any](items any) bool {
	x, ok := items.([]T)
	return ok && len(x) == 0
}
