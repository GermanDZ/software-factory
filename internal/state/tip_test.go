package state

import (
	"os/exec"
	"strings"
	"testing"
)

func TestTip(t *testing.T) {
	t.Parallel()

	t.Run("BUG-040 AC-3: a proposed decision with no judge branch stands at its file's blob on the base", func(t *testing.T) {
		t.Parallel()
		r := decRepo(t)
		e := r.parsed(decYml)
		want := "blob:" + blobAt(t, r, decPath)
		if got := e.Tip("D-1"); got != want {
			t.Fatalf("Tip(D-1) = %q, want %q", got, want)
		}
		if got := e.Tip("T-7"); got != "blob:"+blobAt(t, r, specItem) {
			t.Fatalf("Tip(T-7) = %q, want its item file's blob", got)
		}
	})
}

// blobAt is the blob of path on origin/main in r's clone.
func blobAt(t *testing.T, r *repo, path string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "origin/main:"+path)
	cmd.Dir = r.dir
	b, err := cmd.Output()
	if err != nil {
		t.Fatalf("rev-parse %s: %v", path, err)
	}
	return strings.TrimSpace(string(b))
}
