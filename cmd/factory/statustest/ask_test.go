package statustest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// askSections is the four sections a person verdict carries (T-091).
const askSections = "## Doing\n\nwiring the deploy of %s\n\n## Options\n\n- deploy to prod now\n- wait for the freeze to end\n- drop the deploy\n\n## Recommendation\n\nwait for the freeze to end (%s)\nbecause a deploy now risks the release\n\n## Blocked\n\nthe %s release\nand its notes\n\n## Read\n\n- docs/x.md\n"

// askRepo is a clone whose base holds a proposed decision D-001 with a
// current person verdict carrying the four sections, an item T-3 whose
// spec judge kept it for the owner and whose owner verdict is a person with
// the four, and T-4 the same with a person verdict without them.
func askRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if args[0] == "init" || args[0] == "clone" {
			cmd.Dir = root
		}
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(path, body string) {
		t.Helper()
		p := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	write(".claude/factory.yml", "forge: none\njudges: [spec, owner]\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\n")
	write("docs/decisions/D-001.md", "# D-001 — deploy\n\n**status**: proposed\n\n**Decision**: deploy.\n")
	item := func(id string) string {
		return "---\nid: " + id + "\ntitle: \"" + id + " title\"\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n"
	}
	write("docs/work-items/T-3.md", item("T-3"))
	write("docs/work-items/T-4.md", item("T-4"))
	run("add", "-A")
	run("commit", "-qm", "init")
	person := func(sha, sections string) string {
		return "---\njudge: owner\nverdict: person\nsha: " + sha + "\n---\n\n## Reasons\n\n- deploying (case 1)\n\n" + sections
	}
	ask := func(of string) string { return strings.ReplaceAll(askSections, "%s", of) }
	write("docs/decisions/judgments/D-001.md", person(run("hash-object", "docs/decisions/D-001.md"), ask("D-001")))
	for id, sections := range map[string]string{"T-3": ask("T-3"), "T-4": "## Read\n\n- docs/x.md\n"} {
		blob := run("hash-object", "docs/work-items/"+id+".md")
		write("docs/work-items/"+id+"/judgments/spec.md", "---\njudge: spec\nverdict: owner\nsha: "+blob+"\n---\n\n- the owner decides\n")
		write("docs/work-items/"+id+"/judgments/owner.md", person(blob, sections))
	}
	run("add", "-A")
	run("commit", "-qm", "verdicts")
	run("push", "-q", "origin", "main")
	return dir
}

func TestPersonAsk(t *testing.T) {
	t.Parallel()
	t.Run("T-091 AC-2: factory status names the pick and the block on a needs-person row whose verdict carries the four sections, a decision's and an item's, and --json carries doing, options, recommendation and blocked; a person verdict without them reads as before", func(t *testing.T) {
		t.Parallel()
		dir := askRepo(t)
		out := factory(t, dir, "status")
		for _, id := range []string{"D-001", "T-3"} {
			_, row := lineOf(out, id, "needs-person")
			if row == "" {
				t.Fatalf("%s does not read needs-person:\n%s", id, out)
			}
			for _, want := range []string{"pick: wait for the freeze to end (" + id + ")", "blocks: the " + id + " release"} {
				if !strings.Contains(row, want) {
					t.Errorf("%s's row lacks %q:\n%s", id, want, row)
				}
			}
			if strings.Contains(row, "because a deploy now") || strings.Contains(row, "and its notes") {
				t.Errorf("%s's row shows more than the first lines:\n%s", id, row)
			}
		}
		_, row4 := lineOf(out, "T-4", "needs-person")
		if row4 == "" {
			t.Fatalf("T-4 does not read needs-person:\n%s", out)
		}
		if strings.Contains(row4, "pick:") || strings.Contains(row4, "blocks:") {
			t.Errorf("T-4's verdict has no sections, yet its row reads:\n%s", row4)
		}

		js := factory(t, dir, "--json", "status")
		var rows []map[string]any
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, js)
		}
		seen := map[string]bool{}
		for _, r := range rows {
			id := r["id"].(string)
			if r["state"] != "needs-person" {
				continue
			}
			seen[id] = true
			if id == "T-4" {
				for _, k := range []string{"doing", "options", "recommendation", "blocked"} {
					if _, has := r[k]; has {
						t.Errorf("T-4 carries %q though its verdict has no such section: %v", k, r[k])
					}
				}
				continue
			}
			if r["doing"] != "wiring the deploy of "+id {
				t.Errorf("%s doing = %v", id, r["doing"])
			}
			opts, _ := r["options"].([]any)
			if len(opts) != 3 || opts[0] != "deploy to prod now" || opts[2] != "drop the deploy" {
				t.Errorf("%s options = %v", id, r["options"])
			}
			if r["recommendation"] != "wait for the freeze to end ("+id+")\nbecause a deploy now risks the release" {
				t.Errorf("%s recommendation = %q", id, r["recommendation"])
			}
			if r["blocked"] != "the "+id+" release\nand its notes" {
				t.Errorf("%s blocked = %q", id, r["blocked"])
			}
		}
		for _, id := range []string{"D-001", "T-3", "T-4"} {
			if !seen[id] {
				t.Errorf("--json status has no needs-person row for %s:\n%s", id, js)
			}
		}
	})
}
