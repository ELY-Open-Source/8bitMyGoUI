// Package files holds browsing, storage and sharing components.
package files

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// File is an entry in a folder.
type File struct {
	// ID is unique in its list; it keys the file.
	ID   string
	Name string
	Kind Kind
	// Size is in bytes.
	Size              int64
	Created, Modified time.Time
}

// size says n bytes in B, KB, MB, GB, TB.
func size(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	v, i := float64(n)/1024, 0
	// From 999.5 KB it reads 1.0 MB, not 1000 KB.
	for v >= 999.5 && i < 4 {
		v, i = v/1024, i+1
	}
	if v < 9.95 {
		return fmt.Sprintf("%.1f %cB", v, "KMGTP"[i])
	}
	return fmt.Sprintf("%.0f %cB", v, "KMGTP"[i])
}

// check panics on a nameless file, bad kind or size.
func check(name string, f File) {
	look(f.Kind)
	if f.Name == "" || f.Size < 0 {
		panic(fmt.Sprintf("files: %s file %q of %d bytes", name, f.Name, f.Size))
	}
}

// need panics on a nil a component requires.
func need(name, label, what string, v any) {
	needPart(fmt.Sprintf("%s %q", name, label), what, v)
}

// needPart is need for a component without a label.
func needPart(who, what string, v any) {
	if pixel.IsNil(v) {
		panic(fmt.Sprintf("files: %s requires non-nil %s", who, what))
	}
}

// reader reads items of any list value, following them.
func reader[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	}
	return any(items).(interface{ Get() []T }).Get
}

// checked is items that passed check, again as they change.
func checked[T any](read func() []T, check func([]T)) *ui.Memo[[]T] {
	m := ui.NewMemoFunc(func() []T {
		list := read()
		check(list)
		return list
	}, nil)
	ui.Effect(func() { m.Get() })
	m.Peek()
	return m
}

// byID follows one item, keeping it as it leaves.
func byID[T comparable](list *ui.Memo[[]T], key func(T) string, id string) *ui.Memo[T] {
	var last T
	return ui.NewMemo(func() T {
		for _, it := range list.Get() {
			if key(it) == id {
				last = it
			}
		}
		return last
	})
}

// row sets a file's icon, name and a note.
func row(k pixel.Kit, f File, note func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Center)).Children(func() {
		FileIcon(f.Kind, FileIconOptions{})
		pixel.Text(f.Name, pixel.TextOptions{Wrap: true, MaxLines: 1}).Style(s.Grow(1))
		note()
	})
}

func fileID(f File) string { return f.ID }
