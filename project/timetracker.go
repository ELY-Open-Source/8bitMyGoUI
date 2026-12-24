package project

import (
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// TimeEntry is time on a task; zero Stop is running.
type TimeEntry struct {
	ID          string
	Task        string
	Start, Stop time.Time
}

type TimeTrackerOptions struct {
	// Width is in dots; zero means 220.
	Width int
}

// running tells whether the last entry still runs.
func running(es []TimeEntry) bool { return len(es) > 0 && es[len(es)-1].Stop.IsZero() }

// freeID is a number no entry holds yet.
func freeID(es []TimeEntry) string {
	for n := len(es) + 1; ; n++ {
		id := strconv.Itoa(n)
		if !slices.ContainsFunc(es, func(e TimeEntry) bool { return e.ID == id }) {
			return id
		}
	}
}

// TimeTracker starts and stops entries and totals them.
func TimeTracker[T ui.StringValue](text string, task T, entries *ui.Signal[[]TimeEntry], o TimeTrackerOptions) ui.Element {
	need("TimeTracker", text, "task", task)
	need("TimeTracker", text, "entries signal", entries)
	k, c, name := pixel.K(), ui.Current(), pixel.Str(task)
	read := ui.NewMemoFunc(func() []TimeEntry {
		es, seen := entries.Get(), map[string]bool{}
		if name.Get() == "" {
			panic("project: TimeTracker has no task")
		}
		for i, e := range es {
			// Only the last entry may still run.
			if e.Task == "" || e.Start.IsZero() || e.Stop.IsZero() && i < len(es)-1 || !e.Stop.IsZero() && e.Stop.Before(e.Start) {
				panic(fmt.Sprintf("project: TimeTracker entry %d of %q runs %v to %v", i, e.Task, e.Start, e.Stop))
			}
			unique("TimeTracker", text, seen, e.ID)
		}
		return es
	}, nil)
	read.Peek()
	now := pixel.At(func(now time.Time) time.Time {
		es := read.Get()
		if !running(es) {
			return time.Time{}
		}
		return now.Add(time.Second - max(0, now.Sub(es[len(es)-1].Start))%time.Second)
	})
	live := ui.NewMemo(func() bool { return running(read.Get()) })
	// spent is an entry's time, to now if running.
	spent := func(e TimeEntry) time.Duration {
		if e.Stop.IsZero() {
			// A start ahead of now, as clocks drift, reads zero.
			return max(0, now.Get().Sub(e.Start))
		}
		return e.Stop.Sub(e.Start)
	}
	col := ui.Column().Style(s.Width(k.D(pixel.Or("TimeTracker Width", o.Width, 220))), s.Gap(k.D(4))).Role(ui.RoleGroup).Label(text)
	press := func() {
		es, at := entries.Peek(), c.Now()
		if running(es) {
			// A stop before a drifted start ends it there.
			es = slices.Clone(es)
			last := &es[len(es)-1]
			last.Stop = at
			if at.Before(last.Start) {
				last.Stop = last.Start
			}
		} else {
			es = append(slices.Clone(es), TimeEntry{ID: freeID(es), Task: name.Peek(), Start: at})
		}
		entries.Set(es)
		slog.Debug("8bit: time tracker", "label", text, "running", running(es), "entries", len(es))
		col.SetChanged()
	}
	return col.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(6)), s.Align(s.Center)).Children(func() {
			pixel.Text(func() string {
				if es := read.Get(); running(es) {
					return hms(spent(es[len(es)-1]))
				}
				return hms(0)
			}, pixel.TextOptions{Scale: 2}).Style(s.Grow(1))
			input.Button(func() string {
				if live.Get() {
					return k.Msg("stop")
				}
				return k.Msg("start")
			}, press, input.ButtonOptions{Variant: func() input.Variant {
				if live.Get() {
					return input.Danger
				}
				return input.Primary
			}})
		})
		// Newest first; the total counts the running one too.
		ids := ui.NewMemoFunc(func() []string {
			es := read.Get()
			ids := make([]string, len(es))
			for i, e := range es {
				ids[len(es)-1-i] = e.ID
			}
			return ids
		}, slices.Equal[[]string])
		pixel.For(ids.Get, func(id string) string { return id }, func(id string) {
			entry := ui.NewMemo(func() TimeEntry {
				es := read.Get()
				if i := slices.IndexFunc(es, func(e TimeEntry) bool { return e.ID == id }); i >= 0 {
					return es[i]
				}
				return TimeEntry{}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Children(func() {
				pixel.Text(func() string { return entry.Get().Task }, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(s.Grow(1))
				pixel.Text(func() string { return hms(spent(entry.Get())) }, pixel.TextOptions{Pick: func(*pixel.Palette) pixel.Slot {
					if entry.Get().Stop.IsZero() {
						return pixel.Accent
					}
					return pixel.Faint
				}})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4))).Children(func() {
			pixel.Text(k.Msg("total"), pixel.TextOptions{}).Style(s.Grow(1))
			pixel.Text(func() string {
				total := time.Duration(0)
				for _, e := range read.Get() {
					// Centuries of entries saturate instead of wrapping.
					total += min(spent(e), math.MaxInt64-total)
				}
				return hms(total)
			}, pixel.TextOptions{})
		})
	})
}
