package process

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
)

func TestThisRepositoryMergesItsOwnGreenWork(t *testing.T) {
	t.Parallel()
	t.Run("T-035 AC-9: this repository's adapter reads merge self, its ship brief carries the merge instruction, and the vision no longer keeps the merge decision for the owner", func(t *testing.T) {
		a, err := adapter.Load(filepath.Join(root, ".claude/factory.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if a.Merge != "self" || a.Forge != "github" {
			t.Fatalf("the adapter reads merge %q, forge %q; want self on github", a.Merge, a.Forge)
		}
		e, err := state.New(root, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := brief.Build(e, "T-031", "sf-ship")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"gh pr merge", "--merge", "the base's current tip", "`factory/gate` is `success`"} {
			if !strings.Contains(b.Text, want) {
				t.Errorf("the ship brief on this repository lacks %q", want)
			}
		}
		v, err := os.ReadFile(filepath.Join(root, "docs/vision.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, gone := range []string{"To keep the merge decision", "except the merge", "Owner time from a pull request opening"} {
			if strings.Contains(string(v), gone) {
				t.Errorf("docs/vision.md still reads %q", gone)
			}
		}
		for _, want := range []string{"| Time from a pull request opening to its merge | reported per item; no target; on a `merge: owner` repository it is owner time |", "with no stop for the owner;"} {
			if !strings.Contains(string(v), want) {
				t.Errorf("docs/vision.md lacks %q", want)
			}
		}
	})
}
