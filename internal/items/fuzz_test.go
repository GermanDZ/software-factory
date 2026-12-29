package items

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// seedFiles adds every file glob matches, relative to the repository's
// root, as a seed, and logs "seed <path>" for each: tools/process reads
// that line to hold that the seeds are this repository's files (T-136).
func seedFiles(f *testing.F, glob string, add func([]byte)) {
	f.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", glob))
	if err != nil || len(paths) == 0 {
		f.Fatalf("no file matches %s: %v", glob, err)
	}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			f.Fatal(err)
		}
		add(b)
		f.Logf("seed %s", strings.TrimPrefix(filepath.ToSlash(p), "../../"))
	}
}

// FuzzParse reads any text as an item file (T-136): Parse never panics, an
// item it returns with no error has one of the four statuses, and ParseAs
// under a file's id returns no item holding another id.
func FuzzParse(f *testing.F) {
	seedFiles(f, "docs/work-items/*.md", func(b []byte) { f.Add(b) })
	f.Add([]byte("---\nid: T-1\nstatus: pending\n---\n"))
	f.Add([]byte("---\r\nstatus: done\r\n---"))
	f.Add([]byte("---\nstatus: [\n---\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		it, err := Parse(b)
		if err == nil && !slices.Contains(Statuses, it.Status) {
			t.Errorf("Parse returned status %q with no error", it.Status)
		}
		got, err := ParseAs("T-1", b)
		if err == nil && got.ID != "T-1" {
			t.Errorf("ParseAs(T-1) returned id %q with no error", got.ID)
		}
	})
}
