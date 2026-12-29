package runner

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake spec judge: it claims BUG-1, and writes a pass at the item's blob
// only when FAKE_VERDICT is set. Resumed, it does nothing.
const fakeSpecJudge = `#!/bin/sh
cat > /dev/null
case "$*" in
*--resume*) ;;
*)
  # The runner claimed it (before: [claim]) and pushes after (T-041).
  if [ -n "$FAKE_VERDICT" ]; then
    mkdir -p docs/work-items/BUG-1/judgments
    printf -- '---\njudge: spec\nverdict: pass\nsha: %s\n---\n' "$(git hash-object docs/work-items/BUG-1.md)" > docs/work-items/BUG-1/judgments/spec.md
    git add -A && git commit -qm "docs(BUG-1): spec judged"
  fi ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"judged"}'
`

func TestAJudgeThatLeavesItselfNextHasNotAdvanced(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, verdict string) (Result, string) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeSpecJudge), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults() // every judge, spec included
		a.Session.Retries = 1
		r := &Runner{Env: []string{"FAKE_VERDICT=" + verdict}, Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		res, err := r.Step("BUG-1", "")
		if err != nil {
			t.Fatal(err)
		}
		p, _ := r.LogPath()
		log, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return *res, string(log)
	}

	t.Run("a spec judge that only claims leaves the item claimed with sf-judge-spec next: retried, then stuck", func(t *testing.T) {
		res, log := run(t, "")
		if res.Step != "judge-spec" || res.Advanced || res.To != state.Claimed || res.Attempts != 2 {
			t.Fatalf("result %+v, want judge-spec not advanced at claimed after 2 attempts\n%s", res, log)
		}
		lines := strings.Split(strings.TrimSpace(log), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], `"outcome":"retry"`) || !strings.Contains(lines[1], `"outcome":"stuck"`) {
			t.Fatalf("run log:\n%s", log)
		}
	})

	t.Run("a spec judge that writes a current pass advances to claimed, next sf-build", func(t *testing.T) {
		res, log := run(t, "1")
		if res.Step != "judge-spec" || !res.Advanced || res.To != state.Claimed || res.Attempts != 1 {
			t.Fatalf("result %+v, want judge-spec advanced at claimed on the first attempt", res)
		}
		if !strings.Contains(log, `"outcome":"advanced"`) {
			t.Fatalf("run log:\n%s", log)
		}
	})
}
