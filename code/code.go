// Package code shows, runs and debugs programs and their data.
package code

import (
	"fmt"
	"go/scanner"
	"go/token"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var (
	builtins = set("any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string " +
		"uint uint8 uint16 uint32 uint64 uintptr append cap clear close complex copy delete imag len make max min new panic print println real recover")
	constants = set("true false nil iota")
)

func set(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

// tidy drops carriage returns and turns tabs into four spaces.
func tidy(src string) string {
	src = strings.ReplaceAll(src, "\r", "")
	return strings.TrimRight(strings.ReplaceAll(src, "\t", "    "), "\n")
}

// paint is the slot of every byte of Go-like source.
func paint(src string) []pixel.Slot {
	slots := make([]pixel.Slot, len(src))
	fs := token.NewFileSet()
	f := fs.AddFile("", -1, len(src))
	var s scanner.Scanner
	s.Init(f, []byte(src), nil, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return slots
		}
		n := len(lit)
		if n == 0 {
			n = len(tok.String())
		}
		var slot pixel.Slot
		switch {
		case tok == token.COMMENT:
			slot = pixel.Faint
		case tok == token.STRING || tok == token.CHAR:
			slot = pixel.Good
		case tok == token.INT || tok == token.FLOAT || tok == token.IMAG:
			slot = pixel.Warn
		case tok.IsKeyword():
			slot = pixel.Accent
		case tok == token.IDENT && builtins[lit]:
			slot = pixel.Info
		case tok == token.IDENT && constants[lit]:
			slot = pixel.Magic
		default:
			continue
		}
		off := f.Offset(pos)
		for i := off; i < min(off+n, len(src)); i++ {
			slots[i] = slot
		}
	}
}

// colored draws s in runs by slot; returns the end.
func colored(g pixel.Canvas, x, y int, s string, slots []pixel.Slot) int {
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && slots[j] == slots[i] {
			j++
		}
		g.Text(x, y, s[i:j], slots[i], 1)
		x += pixel.Measure(s[i:j])
		i = j
	}
	return x
}

// dark is a screen's body, light ink and dim ink.
func dark(p *pixel.Palette) (body, ink, dim pixel.Slot) {
	if p.Night {
		return pixel.Well, pixel.Ink, pixel.Faint
	}
	return pixel.Ink, pixel.Lit, pixel.Shade
}

// need panics on a nil signal, func or pointer.
func need(component, label, what string, v any) {
	if v == nil || pixel.IsNil(v) {
		panic(fmt.Sprintf("code: %s %q requires non-nil %s", component, label, what))
	}
}

// list reads any list value as a func.
func list[T any, V ui.ListValue[T]](items V) func() []T {
	switch x := any(items).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *ui.Signal[[]T]:
		return x.Get
	case *ui.Memo[[]T]:
		return x.Get
	}
	return any(items).(*ui.Async[[]T]).Get
}
