package archtest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var scriptMarks = map[string]*regexp.Regexp{".js": regexp.MustCompile(`^\s*//\s?(.*)$`), ".sh": regexp.MustCompile(`^\s*#\s(.*)$`)}

// scriptFaults applies the comment and length rules to a script.
func scriptFaults(path, src string) (faults []string) {
	lines := strings.Split(src, "\n")
	if len(lines) > 500 {
		faults = append(faults, fmt.Sprintf("%s: %d lines, keep files under 500", path, len(lines)))
	}
	run := 0
	for i, l := range lines {
		if strings.Contains(l, portingNote) {
			faults = append(faults, fmt.Sprintf("%s:%d: %s", path, i+1, strings.TrimSpace(l)))
		}
		m := scriptMarks[filepath.Ext(path)].FindStringSubmatch(l)
		if m == nil {
			run = 0
			continue
		}
		if run++; run > 1 {
			faults = append(faults, fmt.Sprintf("%s:%d: comment of %d lines", path, i+1, run))
		}
		if words := len(strings.Fields(m[1])); words > 10 {
			faults = append(faults, fmt.Sprintf("%s:%d: comment of %d words: %s", path, i+1, words, strings.TrimSpace(l)))
		}
	}
	return faults
}

func TestWebScripts(t *testing.T) {
	seen := 0
	err := filepath.WalkDir("../../web", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{"node_modules", "dist", "test-results", "playwright-report"}, d.Name()) {
			return filepath.SkipDir
		}
		if d.IsDir() || scriptMarks[filepath.Ext(p)] == nil {
			return nil
		}
		seen++
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, f := range scriptFaults(p, string(src)) {
			t.Error(f)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 4 {
		t.Fatalf("found %d web scripts; the walk is broken", seen)
	}
}

func TestScriptCases(t *testing.T) {
	long := "one two three four five six seven eight nine ten eleven"
	type scriptCase struct {
		name, path, src string
		want            []string
	}
	each(t, []scriptCase{
		{"short", "a.js", "// Fine.\nlet a", nil},
		{"shebang", "a.sh", "#!/bin/sh\n# Fine.\nls", nil},
		{"long", "a.js", "  // " + long, []string{"a.js:1: comment of 11 words"}},
		{"long shell", "a.sh", "ls\n# " + long, []string{"a.sh:2: comment of 11 words"}},
		{"two lines", "a.js", "// One.\n// Two.", []string{"a.js:2: comment of 2 lines"}},
		{"left over", "a.js", "let a // " + portingNote, []string{"a.js:1: let a"}},
		{"long file", "a.js", strings.Repeat("\n", 500), []string{"501 lines"}},
	}, func(c scriptCase) string { return c.name }, func(t *testing.T, c scriptCase) {
		if got := scriptFaults(c.path, c.src); !slices.EqualFunc(got, c.want, strings.Contains) {
			t.Errorf("got faults %q, want %q", got, c.want)
		}
	})
}
