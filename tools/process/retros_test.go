package process

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

// retroName is a retrospective's file name as sf-retro writes it:
// docs/retros/<date>.md, or <date>-<n>.md for a second one that day.
var retroName = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:-\d+)?\.md$`)

// retroOnOrAfter returns the first of names that is a retrospective dated on
// or after since and whose content opens with "# Retrospective, <date>", the
// heading sf-retro writes. read gives a name's content.
func retroOnOrAfter(names []string, since time.Time, read func(string) ([]byte, error)) (string, bool) {
	for _, n := range names {
		m := retroName.FindStringSubmatch(n)
		if m == nil {
			continue
		}
		d, err := time.Parse("2006-01-02", m[1])
		if err != nil || d.Before(since) {
			continue
		}
		b, err := read(n)
		if err != nil || !regexp.MustCompile(`(?m)\A# Retrospective, `+regexp.QuoteMeta(m[1])+`\s*$`).Match(b) {
			continue
		}
		return n, true
	}
	return "", false
}

func TestRetroAfterV030(t *testing.T) {
	t.Parallel()
	since := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)

	t.Run("T-116 AC-3: docs/retros/ holds a retrospective dated 2026-12-06 or later", func(t *testing.T) {
		dir := filepath.Join(root, "docs", "retros")
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			if !e.IsDir() {
				names = append(names, e.Name())
			}
		}
		read := func(n string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, n)) }
		if n, ok := retroOnOrAfter(names, since, read); !ok {
			t.Errorf("docs/retros holds no retrospective dated 2026-12-06 or later (files: %v)", names)
		} else {
			t.Logf("found %s", n)
		}

		// The boundary: the day before does not count, the day itself and a
		// second retrospective of a later day do; a file that is not a dated
		// retrospective, or whose heading names another day, does not.
		body := func(n string) ([]byte, error) {
			m := retroName.FindStringSubmatch(n)
			if n == "2026-12-07.md" {
				return []byte("# Retrospective, 2026-11-13\n"), nil
			}
			if m == nil {
				return []byte("# Notes\n"), nil
			}
			return []byte("# Retrospective, " + m[1] + "\n\nbody\n"), nil
		}
		for _, c := range []struct {
			names []string
			want  bool
		}{
			{nil, false},
			{[]string{"2026-11-13.md", "2026-12-05.md"}, false},
			{[]string{"2026-12-06.md"}, true},
			{[]string{"2026-12-09-2.md"}, true},
			{[]string{"2026-12-07.md"}, false},
			{[]string{"2026-12-08.txt", "notes-2026-12-08.md", "2026-13-01.md"}, false},
		} {
			if _, ok := retroOnOrAfter(c.names, since, body); ok != c.want {
				t.Errorf("retroOnOrAfter(%v) = %v, want %v", c.names, ok, c.want)
			}
		}
	})
}
