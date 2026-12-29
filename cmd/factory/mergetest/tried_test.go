package mergetest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// triedItem is T-1 with AC-2 marked as tried by a person (T-037).
const triedItem = "---\nid: T-1\ntitle: \"Ship it\"\nstatus: pending\nkind: feature\npriority: high\nacceptance:\n  - \"AC-1 one works\"\n  - \"AC-2 [tried] drive it and say it feels right\"\n---\n\n# T-1\n"

// triedOnBranch makes the branch's T-1 the marked one and names AC-1 only.
var triedOnBranch = map[string]string{
	"docs/work-items/T-1.md": triedItem,
	"a/one_test.go":          "# T-1 AC-1: x\nexit 0\n",
}

func TestTried(t *testing.T) {
	t.Parallel()
	t.Run("T-037 AC-1: an item whose only unnamed criterion is marked [tried] reads built, and the same item unmarked reads building", func(t *testing.T) {
		for _, c := range []struct {
			item, want string
		}{
			{triedItem, "built"},
			{strings.Replace(triedItem, " [tried]", "", 1), "building"},
		} {
			w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", map[string]string{"docs/work-items/T-1.md": c.item, "a/one_test.go": "# T-1 AC-1: x\nexit 0\n"})
			out, errs, code := shipRun(t, w, nil, "--offline", "--json", "state", "T-1")
			var s struct {
				State   string   `json:"state"`
				Missing []string `json:"missing"`
				Tried   []string `json:"tried"`
			}
			if code != 0 || json.Unmarshal([]byte(out), &s) != nil {
				t.Fatalf("state exited %d:\n%s%s", code, out, errs)
			}
			if s.State != c.want {
				t.Errorf("T-1 reads %q, want %q: %s", s.State, c.want, out)
			}
			if c.want == "built" && (len(s.Missing) != 0 || len(s.Tried) != 1 || s.Tried[0] != "AC-2") {
				t.Errorf("missing %v tried %v, want none and [AC-2]", s.Missing, s.Tried)
			}
		}
	})

	t.Run("T-037 AC-2: factory evidence prints a marked criterion as waiting for a try, outside the exit code", func(t *testing.T) {
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", triedOnBranch)
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 0 {
			t.Errorf("evidence exited %d with every other row passing, want 0:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"| AC-1 one works | `a/one_test.go:1` | pass |", "| AC-2 [tried] drive it and say it feels right | none | waiting for a try | waiting for a try |"} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		// A failing unmarked row still fails the table.
		w, _ = shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", map[string]string{"docs/work-items/T-1.md": triedItem, "a/one_test.go": "# T-1 AC-1: x\nexit 1\n"})
		if out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1"); code != 1 || !strings.Contains(out, "waiting for a try") {
			t.Errorf("evidence with AC-1 failing exited %d, want 1:\n%s%s", code, out, errs)
		}
	})

	t.Run("T-037 AC-3: factory pr carries the waiting row and opens the pull request ready when everything else is green", func(t *testing.T) {
		w, _, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{"docs/work-items/T-1.md": triedItem})
		env, logFile, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		if calls := shipRead(t, logFile); !strings.Contains(calls, "pr create") || strings.Contains(calls, "--draft") {
			t.Errorf("want a ready pull request, gh got:\n%s", calls)
		}
		if body := shipRead(t, bodyFile); !strings.Contains(body, "| AC-2 [tried] drive it and say it feels right | none | waiting for a try |") {
			t.Errorf("the body lacks the waiting row:\n%s", body)
		}
	})
}

func TestTriedBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-037 AC-4: the tests judge's brief lists a marked criterion as left to a person and not among the criteria to refute", func(t *testing.T) {
		w, _ := shipEvidenceRepo(t, "commands:\n  test: sh {paths}\n", triedOnBranch)
		out, errs, code := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "judge-tests")
		if code != 0 {
			t.Fatalf("brief exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "- Left to a person's try, not to refute: AC-2\n") || strings.Contains(out, "Criteria no test names yet") {
			t.Errorf("the brief does not leave AC-2 to a person:\n%s", out[:min(len(out), 1500)])
		}
		if !strings.Contains(out, "For each AC-n of the item not marked `[tried]`, try to refute it") {
			t.Errorf("the step does not keep marked criteria out of the refutation")
		}
		// The build's brief does not carry the line: it is the judges'.
		if out, _, _ := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "build"); strings.Contains(out, "Left to a person's try") {
			t.Errorf("the build brief lists the marked criterion")
		}
	})
}

// tryRepo is a clone whose base holds T-1 done with AC-2 marked [tried]
// and T-2 pending, with a forge-less adapter.
func tryRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	plugGit(t, dir, "config", "user.name", "t")
	plugGit(t, dir, "config", "user.email", "t@example.com")
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), strings.Replace(triedItem, "status: pending", "status: done", 1))
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-2.md"), "---\nid: T-2\ntitle: T-2\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n")
	plugWrite(t, filepath.Join(dir, "a/one_test.go"), "# T-1 AC-1: x\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

// tryRecord commits and pushes a record of T-1's AC-2 on the base.
func tryRecord(t *testing.T, dir, body string) {
	t.Helper()
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1/tried/AC-2.md"), body)
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "tried")
	plugGit(t, dir, "push", "-q", "origin", "main")
}

func TestTryQueue(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	const line = "AC-2 [tried] drive it and say it feels right"

	t.Run("T-037 AC-5: factory status and status --json list a try row for a merged item's open marked criterion, until a record on the base closes it", func(t *testing.T) {
		repo := tryRepo(t)
		env := plugEnv(t.TempDir(), t.TempDir())
		out, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "status")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, stderr)
		}
		var row string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "T-1 ") {
				row = l
			}
		}
		if f := strings.Fields(row); len(f) < 3 || f[1] != "try" || f[2] != "person" || !strings.Contains(row, "try: "+line) {
			t.Fatalf("no try row for T-1:\n%s", out)
		}
		js, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "--json", "status")
		if err != nil {
			t.Fatalf("status --json: %v\n%s", err, stderr)
		}
		var rows []struct {
			ID, Title, State, Next, Criterion string
		}
		if strings.HasPrefix(strings.TrimSpace(js), "{") {
			js = "[" + js + "]" // one row prints as an object
		}
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, js)
		}
		found := false
		for _, r := range rows {
			if r.ID == "T-1" {
				found = r.State == "try" && r.Next == "person" && r.Criterion == line && r.Title == "Ship it"
			}
		}
		if !found {
			t.Errorf("status --json lacks T-1's try row:\n%s", js)
		}
		if out, _, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "state", "T-1"); !strings.Contains(out, "done") {
			t.Errorf("factory state T-1 no longer reads done:\n%s", out)
		}
		// A record that does not say accepted or rejected closes nothing.
		tryRecord(t, repo, "---\nverdict: maybe\n---\n")
		if out, _, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "status"); !strings.Contains(out, "try: "+line) || !strings.Contains(out, "closes nothing") {
			t.Errorf("a bad record closed the try:\n%s", out)
		}
		tryRecord(t, repo, "---\nverdict: accepted\nby: a person\ndate: 2026-11-18\n---\n\nfeels right\n")
		if out, _, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "status"); strings.Contains(out, "try:") {
			t.Errorf("an accepted record left the try row:\n%s", out)
		}
	})

	t.Run("T-037 AC-5: factory run starts no session for a try row", func(t *testing.T) {
		repo := tryRepo(t)
		fake, _ := plugFake(t)
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "run", "--max", "2"); err != nil {
			t.Fatalf("run: %v\n%s", err, stderr)
		}
		gitDir := strings.TrimSpace(sh(t, repo, "git", "rev-parse", "--absolute-git-dir"))
		log, err := os.ReadFile(filepath.Join(gitDir, "factory", "runs.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(log)), "\n")
		for _, l := range lines {
			var x struct{ Item string }
			if err := json.Unmarshal([]byte(l), &x); err != nil || x.Item != "T-2" {
				t.Fatalf("a session for another item: %s", log)
			}
		}
		if len(lines) == 0 {
			t.Fatal("no session ran")
		}
	})
}
