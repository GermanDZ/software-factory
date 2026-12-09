package claimtest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

func TestNewTemplatePlaceholderStatus(t *testing.T) {
	t.Parallel()
	t.Run("BUG-042: a template whose status is a placeholder still has its own id replaced in the new item", func(t *testing.T) {
		template := "---\nid: T-000\ntitle: One line\nstatus: pending | in-progress | done | parked\nkind: bug\npriority: low\nacceptance:\n  - \"AC-1 x\"\n---\n\n# T-000: title\n\nSee T-000.\n"
		dir := newRepo(t, "docs/decisions", template)
		if out, errs, err := newRun(dir, "item", "T-9", "Placeholder"); err != nil {
			t.Fatalf("factory new item: %v\n%s%s", err, out, errs)
		}
		item := toolsRead(t, filepath.Join(dir, "docs/work-items/T-9.md"))
		if strings.Contains(item, "T-000") || !strings.Contains(item, "# T-9: Placeholder\n") || !strings.Contains(item, "See T-9.") {
			t.Errorf("the template's id is left in the new item:\n%s", item)
		}
		if it, err := items.ParseAs("T-9", []byte(item)); err != nil || it.Status != "pending" {
			t.Errorf("the new item reads %+v, %v; want T-9 pending", it, err)
		}
	})
}
