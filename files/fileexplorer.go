package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/data"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

// Dir is a named folder of folders and files.
type Dir struct {
	// ID is unique in the whole tree.
	ID    string
	Name  string
	Dirs  []Dir
	Files []File
}

type FileExplorerOptions struct {
	// Height is the file list's in dots; zero means 120.
	Height int
	// OnOpen hears the ID on Enter or a double click.
	OnOpen func(id string)
}

// FileExplorer sets the folder tree beside the chosen folder's files.
func FileExplorer(text string, root func() Dir, dir, file *ui.Signal[string], o FileExplorerOptions) ui.Element {
	need("FileExplorer", text, "root", root)
	need("FileExplorer", text, "dir signal", dir)
	need("FileExplorer", text, "file signal", file)
	k := pixel.K()
	h := pixel.Or("FileExplorer Height", o.Height, 120)
	type shape struct {
		top   data.TreeNode
		wide  int
		found map[string]Dir
	}
	tree := ui.NewMemoFunc(func() shape {
		found := map[string]Dir{}
		top, wide := node(text, root(), 0, found)
		return shape{top, wide, found}
	}, nil)
	here := ui.NewMemoFunc(func() Dir {
		d, ok := tree.Get().found[dir.Get()]
		if !ok {
			panic(fmt.Sprintf("files: FileExplorer has no folder at %q", dir.Get()))
		}
		return d
	}, nil)
	list := checked(func() []File { return here.Get().Files }, func(all []File) {
		for _, f := range all {
			check("FileExplorer", f)
		}
	})
	box := ui.Row().Style(s.Width(s.Fill), s.Gap(k.D(4)), s.Align(s.Start)).Role(ui.RoleGroup).Label(text)
	box.Children(func() {
		nodes := ui.NewMemoFunc(func() []data.TreeNode { return []data.TreeNode{tree.Get().top} }, nil)
		t := data.Tree(k.Msg("folders"), nodes, dir, data.TreeOptions{Width: tree.Peek().wide})
		t.Style(s.Width(func() float32 { return k.D(tree.Get().wide) }))
		t.OnChange(func() {
			// A new folder starts with no file chosen.
			file.Set("")
			slog.Debug("8bit: file explorer folder", "label", text, "path", dir.Peek())
			box.SetChanged()
		})
		opts := data.ListOptions[File]{Height: h, OnSubmit: func(f File) {
			slog.Debug("8bit: file explorer open", "label", text, "file", f.ID)
			if o.OnOpen != nil {
				o.OnOpen(f.ID)
			}
		}}
		name := func() string { return here.Get().Name }
		l := data.List(name, list, fileID, file, opts, func(f File) string { return f.Name }, func(f File) {
			row(k, f, func() { pixel.Text(size(f.Size), pixel.TextOptions{Slot: pixel.Faint}) })
		})
		l.Style(s.Grow(1))
		l.OnChange(func() { box.SetChanged() })
	})
	return box
}

// node makes a folder's tree and the width it needs.
func node(text string, f Dir, depth int, found map[string]Dir) (data.TreeNode, int) {
	if f.Name == "" {
		panic("files: FileExplorer has a folder with no name")
	}
	if _, twin := found[f.ID]; twin {
		who := fmt.Sprintf("files: FileExplorer %q", text)
		panic(fmt.Sprintf("%s duplicate key %v (keys must be unique)", who, f.ID))
	}
	found[f.ID] = f
	// data.Tree indents ten dots a level; the arrow takes twelve.
	n, w := data.TreeNode{ID: f.ID, Label: f.Name}, depth*10+16+pixel.Measure(f.Name)
	for _, sub := range f.Dirs {
		child, cw := node(text, sub, depth+1, found)
		n.Children, w = append(n.Children, child), max(w, cw)
	}
	return n, w
}
