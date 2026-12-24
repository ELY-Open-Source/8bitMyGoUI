package text

import (
	"fmt"
	"unicode"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type HighlightOptions struct {
	Slot pixel.Slot
	// Mark is the marker slot; zero means Warn.
	Mark pixel.Slot
}

// Highlight marks each match of query in s, ignoring case.
func Highlight[S, Q ui.StringValue](s S, query Q, o HighlightOptions) ui.Element {
	k, read := pixel.K(), words("Highlight", s, o.Slot, o.Mark)
	find := words(fmt.Sprintf("Highlight %q query", read.Peek()), query)
	mark := slotOr(o.Mark, pixel.Warn)
	return block(k, read, wide(1, 0), pixel.LineHeight, func(g pixel.Canvas, s string) {
		rs := []rune(s)
		for _, sp := range matches(rs, []rune(find.Peek())) {
			x0, x1 := pixel.Measure(string(rs[:sp[0]])), pixel.Measure(string(rs[:sp[1]]))
			g.Veil(x0, 2, x1-x0, pixel.LineHeight-4, mark, 10)
		}
		g.Text(0, 0, s, o.Slot, 1)
	}, func() { find.Get() })
}

// matches are the rune spans of q in s.
func matches(s, q []rune) [][2]int {
	var out [][2]int
	if len(q) == 0 {
		return nil
	}
	for i := 0; i+len(q) <= len(s); {
		same := true
		for j := range q {
			if unicode.ToLower(s[i+j]) != unicode.ToLower(q[j]) {
				same = false
				break
			}
		}
		if same {
			out = append(out, [2]int{i, i + len(q)})
			i += len(q)
		} else {
			i++
		}
	}
	return out
}
