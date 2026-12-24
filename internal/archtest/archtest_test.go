// Package archtest checks the rules of AGENTS.md on every package.
package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const module = "github.com/ELY-Open-Source/8bitMyGoUI/"

var tiers = map[string]int{
	"pixel": 0, "icon": 1,
	"layout": 2, "text": 2, "display": 2,
	"input": 3, "feedback": 4,
	"navigation": 5, "data": 5, "overlay": 5, "datetime": 5, "chart": 5, "fx": 5, "diagram": 5,
	"game": 6, "chat": 6, "media": 6, "code": 6, "account": 6, "files": 6,
	"project": 6, "shop": 6, "agent": 6, "desk": 6, "tabletop": 6,
	"gallery": 7, "cmd/gallery": 8, "cmd/web": 8,
}

func set(s string) map[string]bool {
	out := map[string]bool{}
	for _, f := range strings.Fields(s) {
		out[f] = true
	}
	return out
}

type goFile struct {
	path string
	ast  *ast.File
	src  string
}

func (f goFile) test() bool { return strings.HasSuffix(f.path, "_test.go") }

// goPackage is one folder's files, tests among them.
type goPackage struct {
	path  string
	files []goFile
	// broken are the files that do not parse.
	broken []string
}

// code is the package without its tests.
func (p goPackage) code() goPackage {
	files := slices.DeleteFunc(slices.Clone(p.files), goFile.test)
	return goPackage{p.path, files, p.broken}
}

var fset = token.NewFileSet()

func at(n ast.Node) string {
	pos := fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", pos.Filename, pos.Line)
}

func parse(file, src string) (goFile, error) {
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	return goFile{file, f, src}, err
}

// module's packages, parsed once.
var packages = sync.OnceValues(func() ([]goPackage, error) {
	var out []goPackage
	count := 0
	err := filepath.WalkDir("../..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != "../.." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("../..", p)
		if err != nil {
			return err
		}
		f, bad := parse(filepath.ToSlash(rel), string(src))
		dir := path.Dir(f.path)
		i := slices.IndexFunc(out, func(p goPackage) bool { return p.path == dir })
		if i < 0 {
			i = len(out)
			out = append(out, goPackage{path: dir})
		}
		if count++; bad != nil {
			out[i].broken = append(out[i].broken, bad.Error())
			return nil
		}
		out[i].files = append(out[i].files, f)
		return nil
	})
	if err == nil && count < 20 {
		err = fmt.Errorf("found %d Go files; the walk is broken", count)
	}
	return out, err
})

// rule counts what it looked at and lists the faults.
type rule func(p goPackage) (seen int, faults []string)

// grade adds unparsed files, and a rule that saw nothing.
func grade(r rule, p goPackage) []string {
	seen, faults := r(p)
	faults = append(faults, p.broken...)
	if seen == 0 {
		faults = append(faults, p.path+": the check matched nothing")
	}
	return faults
}

// each runs a subtest per item, and fails without any.
func each[T any](t *testing.T, items []T, name func(T) string, check func(*testing.T, T)) {
	t.Helper()
	ran := 0
	for _, it := range items {
		t.Run(name(it), func(t *testing.T) {
			ran++
			check(t, it)
		})
	}
	if ran == 0 {
		t.Errorf("%s: the check matched nothing", t.Name())
	}
}

func pathOf(p goPackage) string { return p.path }

// sweep grades more and every package that in takes.
func sweep(t *testing.T, r rule, in func(path string) bool, more ...goPackage) {
	t.Helper()
	all, err := packages()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if in(p.path) {
			more = append(more, p)
		}
	}
	each(t, more, pathOf, func(t *testing.T, p goPackage) {
		for _, f := range grade(r, p) {
			t.Error(f)
		}
	})
}

func everywhere(string) bool { return true }

// shipped leaves out tools and this package.
func shipped(path string) bool {
	return !strings.HasPrefix(path, "tools/") && !strings.HasPrefix(path, "internal/")
}

// ruleCase is source and the faults expected, in order.
type ruleCase struct {
	name, path, src string
	want            []string
}

func runCases(t *testing.T, r rule, cases []ruleCase) {
	t.Helper()
	each(t, cases, func(c ruleCase) string { return c.name }, func(t *testing.T, c ruleCase) {
		f, err := parse(c.path, c.src)
		if err != nil {
			t.Fatal(err)
		}
		_, got := r(goPackage{path: path.Dir(c.path), files: []goFile{f}})
		same := slices.EqualFunc(got, c.want, strings.Contains)
		if !same {
			t.Errorf("got faults %q, want %q", got, c.want)
		}
	})
}

func TestAFilterMatchingNothingFails(t *testing.T) {
	for _, c := range []struct {
		test, sub string
		empty     bool
	}{
		{"TestImportsPointDown", "pixel", false},
		{"TestImportsPointDown", "pixle", true},
		{"TestNobodyChainsOwnedHandlers", "docs", false},
		{"TestNobodyChainsOwnedHandlers", "gallery", false},
		{"TestNobodyChainsOwnedHandlers", "cmd/gallery", false},
		{"TestNobodyChainsOwnedHandlers", "cmd/web", false},
		{"TestNobodyChainsOwnedHandlers", "tools/fontpack", false},
		{"TestNobodyChainsOwnedHandlers", "dosc", true},
		{"TestNobodyChainsOwnedHandlers", "input", true},
		{"TestNoBannedCalls", "pixel", false},
		{"TestNoBannedCalls", "pixle", true},
		{"TestSplitsSetGap", "pixle", true},
		{"TestImportCases", "down", false},
		{"TestImportCases", "dwon", true},
		{"TestOwnedForms", "field", false},
		{"TestOwnedForms", "feild", true},
		{"TestScriptCases", "short", false},
		{"TestScriptCases", "shrot", true},
	} {
		out, err := exec.Command(os.Args[0], "-test.v", "-test.run=^"+c.test+"$/^"+c.sub+"$").CombinedOutput()
		// A subtest's own faults are its test's to report.
		ran := strings.Contains(string(out), "=== RUN   "+c.test+"/"+c.sub+"\n")
		empty := err != nil && strings.Contains(string(out), c.test+": the check matched nothing")
		if ran == c.empty || empty != c.empty {
			t.Errorf("%s/%s: %v, ran %v, matched nothing %v, in:\n%s", c.test, c.sub, err, ran, empty, out)
		}
	}
}

func TestEveryCheckFailsOnNothing(t *testing.T) {
	blank, err := parse("input/blank.go", "package input")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		r rule
		p goPackage
	}{
		"imports":    {importsPointDown, goPackage{path: "input", files: []goFile{blank}}},
		"calls":      {bannedCalls, goPackage{path: "input", files: []goFile{blank}}},
		"splits":     {splitsSetGap, goPackage{path: "input", files: []goFile{blank}}},
		"components": {componentShape, goPackage{path: "input", files: []goFile{blank}}},
		"handlers":   {ownedHandlers, goPackage{path: "gallery", files: []goFile{blank}}},
		"comments":   {commentsAndLength, goPackage{path: "input"}},
		"notes":      {portingNotes, goPackage{path: "input"}},
	} {
		if got := grade(c.r, c.p); len(got) != 1 || !strings.Contains(got[0], "matched nothing") {
			t.Errorf("%s: got faults %q, want one for matching nothing", name, got)
		}
	}
}

func TestUnparsedFilesFail(t *testing.T) {
	f, err := parse("input/a.go", "package input")
	if err != nil {
		t.Fatal(err)
	}
	got := grade(commentsAndLength, goPackage{"input", []goFile{f}, []string{"input/b.go:1:1: expected 'package'"}})
	if len(got) != 1 || !strings.Contains(got[0], "input/b.go") {
		t.Errorf("got faults %q, want the unparsed file", got)
	}
}

func importsPointDown(p goPackage) (seen int, faults []string) {
	tier, ok := tiers[p.path]
	if !ok {
		faults = append(faults, fmt.Sprintf("package %q has no tier in AGENTS.md", p.path))
	}
	for _, f := range p.code().files {
		for _, im := range f.ast.Imports {
			seen++
			to, ours := strings.CutPrefix(importPath(im), module)
			if !ours || !ok {
				continue
			}
			if got, ok := tiers[to]; !ok || got >= tier {
				faults = append(faults, fmt.Sprintf("%s: %s (tier %d) imports %s (tier %d)", at(im), p.path, tier, to, got))
			}
		}
	}
	return seen, faults
}

func importPath(im *ast.ImportSpec) string {
	p, err := strconv.Unquote(im.Path.Value)
	if err != nil {
		panic(err)
	}
	return p
}

func TestImportsPointDown(t *testing.T) { sweep(t, importsPointDown, shipped) }

func TestImportCases(t *testing.T) {
	runCases(t, importsPointDown, []ruleCase{
		{"down", "input/a.go", `package input; import "` + module + `pixel"`, nil},
		{"same tier", "data/a.go", `package data; import "` + module + `overlay"`, []string{"data (tier 5) imports overlay (tier 5)"}},
		{"up", "input/a.go", `package input; import "` + module + `feedback"`, []string{"imports feedback (tier 4)"}},
		{"unknown target", "input/a.go", `package input; import "` + module + `extra"`, []string{"imports extra"}},
		{"unknown package", "extra/a.go", `package extra; import "` + module + `pixel"`, []string{`package "extra" has no tier`}},
	})
}

var directive = regexp.MustCompile(`^//(go:|line )`)

func commentsAndLength(p goPackage) (seen int, faults []string) {
	for _, f := range p.files {
		seen++
		if n := strings.Count(f.src, "\n"); n >= 500 {
			faults = append(faults, fmt.Sprintf("%s: %d lines, keep files under 500", f.path, n))
		}
		for _, g := range f.ast.Comments {
			lines := 0
			for _, c := range g.List {
				if directive.MatchString(c.Text) || c.Text == "//" {
					continue
				}
				lines++
				if words := len(strings.Fields(strings.TrimPrefix(c.Text, "//"))); words > 10 || strings.HasPrefix(c.Text, "/*") {
					faults = append(faults, fmt.Sprintf("%s: comment of %d words: %s", at(c), words, c.Text))
				}
			}
			if lines > 1 {
				faults = append(faults, fmt.Sprintf("%s: comment of %d lines", at(g), lines))
			}
		}
	}
	return seen, faults
}

func TestCommentsAndFileLength(t *testing.T) { sweep(t, commentsAndLength, everywhere) }

func TestCommentCases(t *testing.T) {
	runCases(t, commentsAndLength, []ruleCase{
		{"short", "input/a.go", "package input\n\n// One line of up to ten words is just fine.\nvar a int", nil},
		{"directive", "input/a.go", "//go:build js\n\npackage input", nil},
		{"long", "input/a.go", "package input\n\n// One two three four five six seven eight nine ten eleven.\nvar a int", []string{"a.go:3: comment of 11 words"}},
		{"two lines", "input/a.go", "package input\n\n// One.\n// Two.\nvar a int", []string{"comment of 2 lines"}},
		{"block", "input/a.go", "package input\n\n/* One. */\nvar a int", []string{"/* One. */"}},
		{"long file", "input/a.go", "package input" + strings.Repeat("\n", 500), []string{"500 lines"}},
	})
}

// portingNote is split so this file passes its own check.
const portingNote = "TODO" + "(mygo 1.0)"

func portingNotes(p goPackage) (seen int, faults []string) {
	for _, f := range p.files {
		seen++
		for i, l := range strings.Split(f.src, "\n") {
			if strings.Contains(l, portingNote) {
				faults = append(faults, fmt.Sprintf("%s:%d: %s", f.path, i+1, strings.TrimSpace(l)))
			}
		}
	}
	return seen, faults
}

func TestNoPortingNotes(t *testing.T) { sweep(t, portingNotes, everywhere) }

func TestPortingNoteCases(t *testing.T) {
	runCases(t, portingNotes, []ruleCase{
		{"clean", "input/a.go", "package input\n\n// TODO is another matter.\nvar a int", nil},
		{"left over", "input/a.go", "package input\n\n// " + portingNote + ": port\nvar a int", []string{"a.go:3: // " + portingNote}},
	})
}
