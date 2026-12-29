package runner

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// A fake spec judge that writes a pass at the item's blob, copying the
// step_hash, release, model and effort lines from the brief on its stdin, as
// the judge step tells a session to.
const fakeCopyingJudge = `#!/bin/sh
prompt=$(cat)
case "$*" in
*--resume*) ;;
*)
  mkdir -p docs/work-items/BUG-1/judgments
  {
    printf -- '---\njudge: spec\nverdict: pass\nsha: %s\n' "$(git hash-object docs/work-items/BUG-1.md)"
    for k in step_hash release model effort; do
      printf '%s\n' "$prompt" | grep -m1 "^$k: "
    done
    printf -- '---\n'
  } > docs/work-items/BUG-1/judgments/spec.md
  git add -A && git commit -qm "docs(BUG-1): spec judged" ;;
esac
echo '{"session_id":"s1","total_cost_usd":0.25,"num_turns":2,"is_error":false,"result":"judged"}'
`

func TestAJudgesVerdictRecordsWhatItRanWith(t *testing.T) {
	t.Parallel()
	check := func(t *testing.T, viaRun bool) {
		root, dir := bugRepo(t)
		fake := filepath.Join(root, "claude")
		if err := testbin.WriteFile(fake, []byte(fakeCopyingJudge), 0o755); err != nil {
			t.Fatal(err)
		}
		a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self"}
		a.Defaults() // every judge, spec included
		a.Session.Retries = 1
		// The step file says opus at medium; the session runs at high.
		a.Models = map[string]adapter.ModelOverride{"judge-spec": {Effort: "high"}}
		r := &Runner{Root: dir, Claude: fake, Engine: func() (*state.Engine, error) { return state.New(dir, a, nil) }}
		if viaRun {
			res, err := r.Run(context.Background(), 1, 0)
			if err != nil || len(res) != 1 || res[0].Step != "judge-spec" || !res[0].Advanced {
				t.Fatalf("run: %+v, %v; want judge-spec advanced", res, err)
			}
		} else if res, err := r.Step("BUG-1", ""); err != nil || res.Step != "judge-spec" || !res.Advanced {
			t.Fatalf("step: %+v, %v; want judge-spec advanced", res, err)
		}

		// The verdict as the runner pushed it.
		e, err := state.New(dir, a, nil)
		if err != nil {
			t.Fatal(err)
		}
		ref, _ := e.Ref("BUG-1")
		out, err := exec.Command("git", "-C", dir, "show", ref+":docs/work-items/BUG-1/judgments/spec.md").Output()
		if err != nil {
			t.Fatalf("no verdict on %s: %v", ref, err)
		}
		var v map[string]string
		if _, err := items.Frontmatter(out, &v); err != nil {
			t.Fatalf("verdict: %v\n%s", err, out)
		}
		for _, k := range []string{"judge", "verdict", "sha", "step_hash", "release", "model", "effort"} {
			if v[k] == "" {
				t.Errorf("verdict has no %s:\n%s", k, out)
			}
		}

		p, _ := r.LogPath()
		log, err := readEndedFile(p)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(log)), "\n")
		var en Entry
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &en); err != nil || en.Step != "judge-spec" {
			t.Fatalf("run log's last line %q: %v", lines[len(lines)-1], err)
		}
		if v["model"] != en.Model || v["effort"] != en.Effort || en.Effort != "high" {
			t.Errorf("verdict's model/effort %s/%s, the run log's %s/%s; want equal, at effort high", v["model"], v["effort"], en.Model, en.Effort)
		}
	}
	t.Run("T-039 AC-2: a judge session run by factory step leaves a verdict with all seven fields, its model and effort the run log line's", func(t *testing.T) {
		check(t, false)
	})
	t.Run("T-039 AC-2: a judge session run by factory run leaves a verdict with all seven fields, its model and effort the run log line's", func(t *testing.T) {
		check(t, true)
	})
}
