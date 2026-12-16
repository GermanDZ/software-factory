package claimtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
	"github.com/GermanDZ/software-factory/internal/items"
)

// itemFileNew runs factory new item T-012 "Export orders as CSV" in a clone
// whose adapter adds yaml, and checks it writes want, which parses as
// T-012, and that a second new item T-012 is refused naming it.
func itemFileNew(t *testing.T, yaml, want string) {
	t.Helper()
	w, _ := factorytest.ClaimRepoFiles(t, yaml, map[string]string{"T-1.md": factorytest.ClaimItem("T-1", "one", "pending", "feature")})
	out, errs, err := newRun(w, "item", "T-012", "Export orders as CSV")
	if err != nil {
		t.Fatalf("factory new item: %v\n%s%s", err, out, errs)
	}
	if !strings.Contains(out, want) {
		t.Errorf("new item printed %q, want %s", out, want)
	}
	b, err := os.ReadFile(filepath.Join(w, want))
	if err != nil {
		t.Fatalf("%s not written: %v", want, err)
	}
	if _, err := items.ParseAs("T-012", b); err != nil {
		t.Errorf("%s does not parse as T-012: %v", want, err)
	}
	fs, _ := items.FileIn(filepath.Join(w, "docs/work-items"), "T-012")
	if len(fs) != 1 {
		t.Errorf("T-012 has files %v, want one", fs)
	}
	if out, errs, err := newRun(w, "item", "T-012", "Export orders as CSV, again"); err == nil || !strings.Contains(out+errs, filepath.Base(want)) {
		t.Errorf("a second new item T-012 did not refuse naming %s: %v\n%s%s", want, err, out, errs)
	}
}

func TestItemFileNew(t *testing.T) {
	t.Parallel()
	t.Run("T-141 AC-5: new item writes the file item_file names, with item_file {id}-{slug}", func(t *testing.T) {
		t.Parallel()
		itemFileNew(t, "item_file: \"{id}-{slug}\"\n", "docs/work-items/T-012-export-orders-as-csv.md")
	})
	t.Run("T-141 AC-5: new item writes the file item_file names, with no item_file", func(t *testing.T) {
		t.Parallel()
		itemFileNew(t, "", "docs/work-items/T-012.md")
	})

	t.Run("T-141 AC-5: an item_file other than {id} or {id}-{slug} fails the adapter's load", func(t *testing.T) {
		t.Parallel()
		w, _ := factorytest.ClaimRepoFiles(t, "item_file: \"{slug}\"\n", map[string]string{"T-1.md": factorytest.ClaimItem("T-1", "one", "pending", "feature")})
		out, errs, err := newRun(w, "item", "T-012", "Export orders as CSV")
		if err == nil || !strings.Contains(errs, "item_file") {
			t.Errorf("new item under item_file {slug}: %v\n%s%s", err, out, errs)
		}
		if _, err := os.Stat(filepath.Join(w, "docs/work-items/T-012.md")); err == nil {
			t.Errorf("an item was written under a refused adapter")
		}
	})
}
