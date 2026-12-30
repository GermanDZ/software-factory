package process

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/steps"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// TestReplayCasesPinned holds benchmarks/replay/cases.yml to this
// repository's history (T-128, D-223): each case's merge is a first-parent
// merge naming its item, the item reads pending at its first parent, its own
// files are files the merge added, its bugs are what decision §3's line
// rule gives up to until, and each of its item's criteria has a check, with
// its other correct build, or a reason it was dropped (T-148, D-273); every
// arm under benchmarks/replay/arms/ reads.
func TestReplayCasesPinned(t *testing.T) {
	t.Parallel()
	if strings.TrimSpace(strings.Join(gitLines(t, "rev-parse", "--is-shallow-repository"), "")) == "true" {
		t.Skip("a shallow clone holds no history to check the pins against")
	}
	dir := filepath.Join(root, "benchmarks", "replay")
	f, err := replaycase.Load(filepath.Join(dir, "cases.yml"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := replaycase.Resolve(f.Source, root)
	if err != nil {
		t.Fatal(err)
	}
	k, err := replaycase.NewChecker(src, f.Until)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) != 10 {
		t.Errorf("%d cases pinned, want the ten of D-223", len(f.Cases))
	}
	for _, c := range f.Cases {
		t.Run(c.Item, func(t *testing.T) {
			t.Parallel()
			if err := k.Check(c); err != nil {
				t.Error(err)
			}
		})
	}
	all, _ := os.ReadDir(filepath.Join(dir, evalcase.ArmsDir))
	var names []string
	for _, e := range all {
		names = append(names, e.Name())
	}
	every, err := steps.All()
	if err != nil {
		t.Fatal(err)
	}
	var stepsAll []string
	for _, s := range every {
		stepsAll = append(stepsAll, s.Step)
	}
	arms, problems := evalcase.LoadArmsFor(dir, stepsAll)
	if len(problems) > 0 || len(arms) != len(names) {
		t.Errorf("arms %v read as %d, problems %v", names, len(arms), problems)
	}
}
