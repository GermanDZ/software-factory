package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const ownerBase = "forge: none\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\nread_first: {all: [docs/rules.md], judge-owner: [docs/rules.md]}\n"

// ownerDecision cites an item in its Context, a decision, a file, a
// path#heading, a missing path, a heading that does not resolve, and a
// markdown link relative to the decisions directory.
const ownerDecision = "# D-3 — Read the thing from git\n\n**Date**: 2026-11-14\n\n**status**: proposed\n\n**Accepted by**: nobody yet.\n\n**Context**: T-1 found it (`docs/guide.md`).\n\n**Decision**:\n\n1. As D-2 says, see `docs/guide.md#the-part`, `docs/missing.md`, `docs/other.md#no-such-heading` and [the notes](../notes.md#notes).\n2. T-9 is not where it came from.\n"

// ownerRepo is a clone of a bare origin whose main holds a proposed D-3,
// an accepted D-2, an item T-1 with a plan, T-9, and the files D-3 cites.
func ownerRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, dir)
	files := map[string]string{
		".claude/factory.yml":         ownerBase,
		"docs/decisions/D-2.md":       "# D-2 — Earlier\n\n**status**: accepted\n\nSee `docs/rules.md`.\n",
		"docs/decisions/D-3.md":       ownerDecision,
		"docs/work-items/T-1.md":      "---\nid: T-1\ntitle: one\nstatus: done\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n",
		"docs/work-items/T-1/plan.md": "# plan\n",
		"docs/work-items/T-9.md":      "---\nid: T-9\ntitle: nine\nstatus: done\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n",
		"docs/guide.md":               "# Guide\n\n## The part\n\ntext\n",
		"docs/other.md":               "# Other\n",
		"docs/notes.md":               "# Notes\n\nn\n",
		"docs/rules.md":               "# Rules\n",
	}
	for p, b := range files {
		plugWrite(t, filepath.Join(dir, p), b)
	}
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}

func TestOwnerJudgeCommands(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	run := func(t *testing.T, repo string, args ...string) (string, string, error) {
		t.Helper()
		return plugRun(t, bin, plugEnv(t.TempDir(), t.TempDir()), append([]string{"--repo", repo, "--offline"}, args...)...)
	}
	row := func(t *testing.T, repo, id string) map[string]any {
		t.Helper()
		out, stderr, err := run(t, repo, "--json", "status")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, stderr)
		}
		dec := json.NewDecoder(strings.NewReader(out))
		for dec.More() {
			var r map[string]any
			if err := dec.Decode(&r); err != nil {
				t.Fatalf("status --json: %v\n%s", err, out)
			}
			if r["id"] == id {
				return r
			}
		}
		return nil
	}

	t.Run("T-031 AC-1: factory status and next list a proposed decision, next sf-judge-owner", func(t *testing.T) {
		repo := ownerRepo(t)
		if r := row(t, repo, "D-3"); r == nil || r["state"] != "proposed" || r["next"] != "sf-judge-owner" {
			t.Fatalf("status row: %v", r)
		}
		if r := row(t, repo, "D-2"); r != nil {
			t.Fatalf("an accepted decision is a row: %v", r)
		}
		if out, stderr, err := run(t, repo, "next"); err != nil || strings.TrimSpace(out) != "D-3" {
			t.Fatalf("next: %q %v\n%s", out, err, stderr)
		}
	})

	t.Run("T-031 AC-2: an accept verdict at the decision's blob on the base drops it from status and next", func(t *testing.T) {
		repo := ownerRepo(t)
		sha := strings.TrimSpace(sh(t, repo, "git", "hash-object", "docs/decisions/D-3.md"))
		plugWrite(t, filepath.Join(repo, "docs/decisions/judgments/D-3.md"), "---\njudge: owner\nverdict: accept\nsha: "+sha+"\n---\n\n- it stands\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "judged")
		plugGit(t, repo, "push", "-q", "origin", "main")
		if r := row(t, repo, "D-3"); r != nil {
			t.Fatalf("status row: %v", r)
		}
		if out, stderr, err := run(t, repo, "next"); err == nil || !strings.Contains(stderr, "no item or decision is ready") {
			t.Fatalf("next: %q %v\n%s", out, err, stderr)
		}
	})

	t.Run("T-031 AC-13: a verdict pushed on docs/D-NNN-judge reads judged, next merge, and next skips it", func(t *testing.T) {
		repo := ownerRepo(t)
		sha := strings.TrimSpace(sh(t, repo, "git", "hash-object", "docs/decisions/D-3.md"))
		plugGit(t, repo, "switch", "-q", "-c", "docs/D-3-judge")
		plugWrite(t, filepath.Join(repo, "docs/decisions/judgments/D-3.md"), "---\njudge: owner\nverdict: supersede\nsha: "+sha+"\n---\n\n- D-4 replaces it\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "docs(D-3): owner judged")
		plugGit(t, repo, "push", "-q", "-u", "origin", "docs/D-3-judge")
		if r := row(t, repo, "D-3"); r == nil || r["state"] != "judged" || r["next"] != "merge" {
			t.Fatalf("status row: %v", r)
		}
		if out, _, err := run(t, repo, "next"); err == nil {
			t.Fatalf("next named %q", out)
		}
	})

	t.Run("T-031 AC-5: brief names sf-judge-owner on the strongest model at high effort, and models: overrides it", func(t *testing.T) {
		repo := ownerRepo(t)
		out, stderr, err := run(t, repo, "brief", "D-3")
		if err != nil || !strings.HasPrefix(out, "# sf-judge-owner D-3: Read the thing from git") || !strings.Contains(out, "D-054 §2") {
			t.Fatalf("brief: %v\n%s\n%s", err, stderr, out)
		}
		check := func(cfg []string, model, effort string) {
			t.Helper()
			out, stderr, err := run(t, repo, append(cfg, "--json", "brief", "D-3")...)
			if err != nil {
				t.Fatalf("brief --json: %v\n%s", err, stderr)
			}
			var b struct{ Step, Skill, Model, Effort string }
			if err := json.Unmarshal([]byte(out), &b); err != nil {
				t.Fatal(err)
			}
			if b.Step != "judge-owner" || b.Skill != "sf-judge-owner" || b.Model != model || b.Effort != effort {
				t.Fatalf("brief --json: %+v, want %s %s", b, model, effort)
			}
		}
		check(nil, "opus", "high")
		cfg := filepath.Join(t.TempDir(), "factory.yml")
		plugWrite(t, cfg, ownerBase+"models: {judge-owner: {model: sonnet, effort: low}}\n")
		check([]string{"--config", cfg}, "sonnet", "low")
	})

	t.Run("T-031 AC-6: a decision's Read first is the decision, its item and plan, and what it cites on the base, and nothing else", func(t *testing.T) {
		repo := ownerRepo(t)
		out, stderr, err := run(t, repo, "--json", "brief", "D-3")
		if err != nil {
			t.Fatalf("brief: %v\n%s", err, stderr)
		}
		var b struct {
			ReadFirst []struct{ Path string } `json:"read_first"`
			Brief     string
		}
		if err := json.Unmarshal([]byte(out), &b); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, f := range b.ReadFirst {
			got = append(got, f.Path)
		}
		want := []string{"docs/decisions/D-3.md", "docs/work-items/T-1.md", "docs/work-items/T-1/plan.md", "docs/decisions/D-2.md", "docs/guide.md", "docs/guide.md#the-part", "docs/other.md", "docs/notes.md#notes"}
		if !slices.Equal(got, want) {
			t.Fatalf("read_first:\n got %q\nwant %q", got, want)
		}
		if !strings.Contains(b.Brief, "## The decision (`docs/decisions/D-3.md`") || strings.Contains(b.Brief, "docs/rules.md") {
			t.Fatalf("brief:\n%s", b.Brief)
		}
	})

	t.Run("T-031 AC-7: factory step on a decision logs a judge-owner line with its model and effort", func(t *testing.T) {
		repo := ownerRepo(t)
		fake, argsFile := plugFake(t)
		plugin := plugPlugin(t, t.TempDir())
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugin)
		if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "step", "D-3"); err != nil && !strings.Contains(stderr, "D-3") {
			t.Fatalf("step: %v\n%s", err, stderr)
		}
		if plugArgs(t, argsFile) == nil {
			t.Fatal("claude never ran")
		}
		gitDir, err := exec.Command("git", "-C", repo, "rev-parse", "--absolute-git-dir").Output()
		if err != nil {
			t.Fatal(err)
		}
		log, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(gitDir)), "factory", "runs.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		var line struct{ Item, Step, Model, Effort string }
		if err := json.Unmarshal([]byte(strings.SplitN(string(log), "\n", 2)[0]), &line); err != nil {
			t.Fatalf("%v: %s", err, log)
		}
		if line.Item != "D-3" || line.Step != "judge-owner" || line.Model != "opus" || line.Effort != "high" {
			t.Fatalf("log line: %+v\n%s", line, log)
		}
	})
}

// personRepo holds T-1, claimed with a plan whose question the questions
// judge kept and the owner judge passed to a person, and T-2, ready.
func personRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	plugGit(t, root, "init", "-q", "--bare", "-b", "main", up)
	plugGit(t, root, "clone", "-q", up, dir)
	plugGit(t, dir, "config", "user.name", "t")
	plugGit(t, dir, "config", "user.email", "t@example.com")
	it := func(id, status string) string {
		return "---\nid: " + id + "\ntitle: " + id + "\nstatus: " + status + "\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n"
	}
	plugWrite(t, filepath.Join(dir, ".claude/factory.yml"), "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), it("T-1", "pending"))
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-2.md"), it("T-2", "pending"))
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "init")
	plugGit(t, dir, "push", "-q", "origin", "main")
	plugGit(t, dir, "switch", "-q", "-c", "feat/T-1-x")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1.md"), it("T-1", "in-progress"))
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1/plan.md"), "# plan\n\n## Owner questions\n\n1. Deploy now?\n\n## Stages\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "plan")
	sha := strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/work-items/T-1/plan.md"))
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1/judgments/questions.md"), "---\njudge: questions\nverdict: owner\nsha: "+sha+"\n---\n")
	plugWrite(t, filepath.Join(dir, "docs/work-items/T-1/judgments/owner.md"), "---\njudge: owner\nverdict: person\nsha: "+sha+"\n---\n\n- deploying is a person's call\n")
	plugGit(t, dir, "add", "-A")
	plugGit(t, dir, "commit", "-qm", "judged")
	plugGit(t, dir, "push", "-q", "-u", "origin", "feat/T-1-x")
	plugGit(t, dir, "switch", "-q", "--detach")
	return dir
}

func TestOwnerJudgePerson(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)

	t.Run("T-031 AC-10: factory status lists a needs-person item with the verdict's findings", func(t *testing.T) {
		repo := personRepo(t)
		out, stderr, err := plugRun(t, bin, plugEnv(t.TempDir(), t.TempDir()), "--repo", repo, "--offline", "status")
		if err != nil {
			t.Fatalf("status: %v\n%s", err, stderr)
		}
		var line string
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, "T-1 ") {
				line = l
			}
		}
		if f := strings.Fields(line); len(f) < 3 || f[1] != "needs-person" || f[2] != "person" || !strings.Contains(out, "deploying is a person's call") {
			t.Fatalf("status:\n%s", out)
		}
	})

	t.Run("T-031 AC-11: factory run skips a needs-person item, runs the ready one and exits 0", func(t *testing.T) {
		repo := personRepo(t)
		fake, _ := plugFake(t)
		env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
		if out, _, _ := plugRun(t, bin, env, "--repo", repo, "--offline", "state", "T-1"); !strings.Contains(out, "needs-person") {
			t.Fatalf("T-1 is not needs-person:\n%s", out)
		}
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
