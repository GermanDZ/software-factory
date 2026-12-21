package process

import (
	"io/fs"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// treeTimes is each file under dir with when it was written.
func treeTimes(t *testing.T, dir string) map[string]time.Time {
	t.Helper()
	m := map[string]time.Time{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		m[p] = info.ModTime()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLintTreeShared(t *testing.T) {
	t.Parallel()
	t.Run("T-144 AC-2: a second asker of the lint tests' copy gets the same directory and the first's result, and creates no file", func(t *testing.T) {
		t.Parallel()
		out, err := lintThisTree(t, offlineGo())
		if err != nil {
			t.Fatalf("make lint on this tree: %v\n%s", err, out)
		}
		var first string
		var before map[string]time.Time
		lintEdited(t, nil, func(dir string) { first, before = dir, treeTimes(t, dir) })
		if len(before) == 0 {
			t.Fatal("the copy is empty")
		}

		// A second run of make lint would fail on this go.
		again, err := lintThisTree(t, append(offlineGo(), "GO=/nonexistent/go"))
		if err != nil || again != out {
			t.Errorf("the second asker ran make lint again: %v\n%s", err, again)
		}
		// An edited copy is the same directory, left as it was found.
		lintEdited(t, map[string]string{"internal/items/t144_edit.go": "package items\n"}, func(dir string) {
			if n := len(treeTimes(t, dir)); dir != first || n != len(before)+1 {
				t.Errorf("an edit is made in %s with %d files, want %s with %d", dir, n, first, len(before)+1)
			}
		})
		lintEdited(t, nil, func(dir string) {
			if after := treeTimes(t, dir); dir != first || !reflect.DeepEqual(after, before) {
				t.Errorf("the copy changed: %s with %d files, was %s with %d", dir, len(after), first, len(before))
			}
		})
	})
}
