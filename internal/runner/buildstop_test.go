package runner

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake build that finds the item does not match the code: it writes a
// current spec-mismatch stop at the item's blob after the claim, commits it
// and ends, as steps/build.md tells it to (T-070). Resumed, it does nothing.
const fakeBuildStop = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*) ;;
*)
  mkdir -p docs/work-items/BUG-1
  printf -- '---\nkind: spec-mismatch\nsha: %s\n---\n\n- AC-1 assumes an API that does not exist (x.go:1)\n' "$(git hash-object docs/work-items/BUG-1.md)" > docs/work-items/BUG-1/stop.md
  git add -A && git commit -qm "docs(BUG-1): build stopped" ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"stopped"}'
`

// A fake build loop that ends on its third stop with the criteria
// unchanged (T-076): it stands for three builds and the two revises between
// them, each revise a Notes line only, committed in one session so the
// runner reads the third stop as this session's end. Resumed, it does
// nothing.
const fakeBuildStopsThrice = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*) ;;
*)
  mkdir -p docs/work-items/BUG-1
  for n in 1 2 3; do
    if [ $n -gt 1 ]; then
      printf -- '\nRevise %s: the criteria stand.\n' $n >> docs/work-items/BUG-1.md
      git add -A && git commit -qm "docs(BUG-1): criteria revised"
    fi
    printf -- '---\nkind: spec-mismatch\nsha: %s\n---\n\n- AC-1 assumes an API that does not exist (x.go:1), stop %s\n' "$(git hash-object docs/work-items/BUG-1.md)" $n > docs/work-items/BUG-1/stop.md
    git add -A && git commit -qm "docs(BUG-1): build stopped"
  done ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"stopped"}'
`

func TestABuildThatStops(t *testing.T) {
	t.Parallel()
	t.Run("a build session that commits a current spec-mismatch stop is sent back to unready, next sf-revise-item, on its one attempt, not resumed", func(t *testing.T) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeBuildStop), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Judges = []string{} // a ready bug goes straight to sf-build
		r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		p, _ := r.LogPath()
		log, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if res.Step != "build" || res.To != state.Unready || !res.SentBack || !res.Advanced || res.Attempts != 1 {
			t.Fatalf("result %+v, want build sent back at unready on one attempt\n%s", res, log)
		}
		if !strings.Contains(string(log), `"outcome":"sent back"`) {
			t.Fatalf("run log:\n%s", log)
		}
		e, err := state.New(dir, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		if s, _ := e.Of("BUG-1"); s.Next != "sf-revise-item" {
			t.Fatalf("after the stop: %+v", s)
		}
	})
	t.Run("T-076: a build session whose third unchanged stop reads needs-owner is sent back, not resumed", func(t *testing.T) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeBuildStopsThrice), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults()
		a.Judges = []string{} // a ready bug goes straight to sf-build
		r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		p, _ := r.LogPath()
		log, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if res.Step != "build" || res.To != state.NeedsOwner || !res.SentBack || res.Attempts != 1 {
			t.Fatalf("result %+v, want build sent back at needs-owner on one attempt\n%s", res, log)
		}
		if !strings.Contains(string(log), `"outcome":"sent back"`) {
			t.Fatalf("run log:\n%s", log)
		}
	})
}
