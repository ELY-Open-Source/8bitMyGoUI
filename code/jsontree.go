package code

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

type JSONTreeOptions struct {
	// Width is in dots; zero means 200.
	Width int
	// OnToggle hears a branch the user opens or closes.
	OnToggle func(id string, open bool)
}

// JSONTree shows JSON; selected holds a path, "0/2".
func JSONTree[V ui.StringValue](text string, doc V, selected *ui.Signal[string], o JSONTreeOptions) ui.Element {
	need("JSONTree", text, "doc", doc)
	need("JSONTree", text, "selected signal", selected)
	read := pixel.Str(doc)
	roots := ui.NewMemoFunc(func() []data.TreeNode { return parse(read.Get()) }, nil)
	roots.Peek()
	return data.Tree(text, roots, selected, data.TreeOptions{Width: pixel.Or("JSONTree Width", o.Width, 200), OnToggle: o.OnToggle})
}

// parse reads one JSON value as numbered tree rows.
func parse(doc string) []data.TreeNode {
	dec := json.NewDecoder(strings.NewReader(doc))
	dec.UseNumber()
	root := node(dec, "")
	if _, err := dec.Token(); err != io.EOF {
		panic(fmt.Sprintf("code: JSONTree: after the value, %v", err))
	}
	// An empty container or lone value is its own row.
	roots := root.Children
	if len(roots) == 0 {
		roots = []data.TreeNode{root}
	}
	number(roots, "")
	return roots
}

// number gives each node its path of places as ID.
func number(nodes []data.TreeNode, at string) {
	for i := range nodes {
		nodes[i].ID = at + strconv.Itoa(i)
		number(nodes[i].Children, nodes[i].ID+"/")
	}
}

// node reads the next value under label; bad JSON panics.
func node(dec *json.Decoder, label string) data.TreeNode {
	tok, err := dec.Token()
	if err != nil {
		panic(fmt.Sprintf("code: JSONTree: %v", err))
	}
	n := data.TreeNode{Label: label, Slot: pixel.Faint}
	switch v := tok.(type) {
	case json.Delim:
		end := "]"
		if v == '{' {
			end = "}"
		}
		for i := 0; dec.More(); i++ {
			key := strconv.Itoa(i)
			if v == '{' {
				t, _ := dec.Token()
				key = t.(string)
			}
			n.Children = append(n.Children, node(dec, key))
		}
		dec.Token()
		n.Value = fmt.Sprintf("%c%d%s", v, len(n.Children), end)
		// An empty object or array still opens nothing.
		if n.Children == nil {
			n.Children = []data.TreeNode{}
		}
	case string:
		n.Value, n.Slot = strconv.QuoteToGraphic(v), pixel.Good
	case json.Number:
		n.Value, n.Slot = v.String(), pixel.Warn
	case bool:
		n.Value, n.Slot = strconv.FormatBool(v), pixel.Info
	case nil:
		n.Value = "null"
	}
	return n
}
