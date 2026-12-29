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

// explainQuestions is T-5's plan section: two questions, each with its
// recommendation, one of them indented as a plan words it (T-096).
const explainQuestions = "1. Should T-5 ship behind a flag?\n   Recommendation: yes, behind `t5_flag`, so it can be turned off.\n2. Which region goes first?\n   Recommendation: eu-west, where the pilot users are."

// explainDecision is D-1's decision part: two lines, up to the next
// **Label**: line, which is not part of it.
const explainDecision = "Ship the pilot in eu-west first.\nThe other regions follow after a week."

// explainRepo is a clone whose base holds item T-5, needs-owner because its
// plan keeps two owner questions under a current questions verdict owner,
// and decision D-1, proposed, under an adapter whose judges are given.
func explainRepo(t *testing.T, judges string) string {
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
	write(".claude/factory.yml", "forge: none\njudges: "+judges+"\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\n")
	write("docs/decisions/D-1.md", "# D-1 — pilot region\n\n**Date**: 2026-12-07\n\n**status**: proposed\n\n**Context**: the pilot needs a region.\n\n**Decision**: "+explainDecision+"\n\n**Consequences**: the other regions wait.\n")
	write("docs/decisions/D-2.md", "# D-2: no part\n\n**status**: proposed\n\n**Context**: only context.\n")
	write("docs/work-items/T-5.md", "---\nid: T-5\ntitle: \"T-5 title\"\nstatus: pending\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n")
	write("docs/work-items/T-5/plan.md", "# T-5 plan\n\n## Owner questions\n\n"+explainQuestions+"\n\n## Answers taken\n\n- none yet\n")
	run("add", "-A")
	run("commit", "-qm", "init")
	write("docs/work-items/T-5/judgments/questions.md", "---\njudge: questions\nverdict: owner\nsha: "+run("hash-object", "docs/work-items/T-5/plan.md")+"\n---\n\n- both questions are the owner's\n")
	run("add", "-A")
	run("commit", "-qm", "verdict")
	run("push", "-q", "origin", "main")
	return dir
}

// indented is text as factory state prints it under a heading line: each
// line two spaces in.
func indented(text string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = "  " + l
	}
	return strings.Join(lines, "\n")
}

func TestStateExplains(t *testing.T) {
	t.Parallel()
	t.Run("T-096 AC-1: factory state prints a needs-owner item's kept owner questions and their recommendations after its row, as plan.md words them; factory status still prints it as one row", func(t *testing.T) {
		t.Parallel()
		dir := explainRepo(t, "[questions, owner]")
		out := factory(t, dir, "state", "T-5")
		n, row := lineOf(out, "T-5", "needs-owner")
		if row == "" {
			t.Fatalf("T-5 does not read needs-owner:\n%s", out)
		}
		rest := strings.Join(strings.Split(out, "\n")[n+1:], "\n")
		want := "owner questions:\n" + indented(explainQuestions) + "\n"
		if !strings.Contains(rest, want) {
			t.Errorf("factory state T-5 lacks, after its row,\n%s\ngot:\n%s", want, out)
		}

		for _, args := range [][]string{{"status"}, {"status", "--all"}} {
			st := factory(t, dir, args...)
			if c := strings.Count(st, "T-5"); c != 1 {
				t.Errorf("factory %v names T-5 %d times, want one row:\n%s", args, c, st)
			}
			if strings.Contains(st, "owner questions:") || strings.Contains(st, "Recommendation:") {
				t.Errorf("factory %v prints the questions:\n%s", args, st)
			}
		}
	})

	t.Run("T-096 AC-1: a questioned item, whose questions are still the judge's, prints no owner questions", func(t *testing.T) {
		t.Parallel()
		dir := explainRepo(t, "[questions, owner]")
		sh(t, dir, "git", "rm", "-q", "docs/work-items/T-5/judgments/questions.md")
		sh(t, dir, "git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "no verdict")
		sh(t, dir, "git", "push", "-q", "origin", "main")
		out := factory(t, dir, "state", "T-5")
		if _, row := lineOf(out, "T-5", "questioned"); row == "" {
			t.Fatalf("T-5 does not read questioned:\n%s", out)
		}
		if strings.Contains(out, "owner questions:") {
			t.Errorf("a questioned item prints its questions:\n%s", out)
		}
	})

	t.Run("T-096 AC-2: factory state on a proposed decision prints its title, its decision text, and that the owner judge decides it unless the owner sets its status on the base first", func(t *testing.T) {
		t.Parallel()
		dir := explainRepo(t, "[owner]")
		out := factory(t, dir, "state", "D-1")
		n, row := lineOf(out, "D-1", "proposed")
		if row == "" {
			t.Fatalf("D-1 does not read proposed:\n%s", out)
		}
		rest := strings.Join(strings.Split(out, "\n")[n+1:], "\n")
		for _, want := range []string{
			"D-1 — pilot region\n",
			"decision:\n" + indented(explainDecision) + "\n",
			"decided by:\n",
			"the owner judge (sf-judge-owner)",
			"unless the owner decides it first",
			"set D-1's **status** to something other than proposed on origin/main",
		} {
			if !strings.Contains(rest, want) {
				t.Errorf("factory state D-1 lacks %q after its row:\n%s", want, out)
			}
		}
		if strings.Contains(rest, "the other regions wait") {
			t.Errorf("the decision text runs past the next **Label**: line:\n%s", out)
		}
		if out2 := factory(t, dir, "state", "D-2"); !strings.Contains(out2, "\nD-2\ndecision:\n  docs/decisions/D-2.md has no decision part\n") {
			t.Errorf("a decision with no title and no decision part does not print its id alone and name its path:\n%s", out2)
		}
	})

	t.Run("T-096 AC-3: with no owner judge, factory state on a proposed decision prints its title and text and says it waits on the owner, with no line about the owner judge", func(t *testing.T) {
		t.Parallel()
		dir := explainRepo(t, "[questions]")
		out := factory(t, dir, "state", "D-1")
		n, row := lineOf(out, "D-1", "proposed")
		if row == "" {
			t.Fatalf("D-1 does not read proposed:\n%s", out)
		}
		rest := strings.Join(strings.Split(out, "\n")[n+1:], "\n")
		for _, want := range []string{
			"D-1 — pilot region\n",
			"decision:\n" + indented(explainDecision) + "\n",
			"decided by:\n  the owner",
			"set D-1's **status** to something other than proposed on origin/main",
		} {
			if !strings.Contains(rest, want) {
				t.Errorf("factory state D-1 lacks %q after its row:\n%s", want, out)
			}
		}
		if strings.Contains(rest, "owner judge") || strings.Contains(rest, "sf-judge-owner") || strings.Contains(rest, "in the owner's place") {
			t.Errorf("with no owner judge, factory state D-1 names it:\n%s", out)
		}
	})

	t.Run("T-096 AC-4: factory state --json carries the kept questions for T-5 and the decision text and who decides it for D-1 as fields of its one object; status --json rows carry none", func(t *testing.T) {
		t.Parallel()
		dir := explainRepo(t, "[questions, owner]")
		obj := func(id string) map[string]any {
			t.Helper()
			js := factory(t, dir, "state", id, "--json")
			var m map[string]any
			if err := json.Unmarshal([]byte(js), &m); err != nil {
				t.Fatalf("state %s --json is not one object: %v\n%s", id, err, js)
			}
			if global := factory(t, dir, "--json", "state", id); global != js {
				t.Errorf("--json state %s differs from state %s --json:\n%s\n%s", id, id, global, js)
			}
			return m
		}
		t5 := obj("T-5")
		if t5["owner_questions"] != explainQuestions {
			t.Errorf("T-5 owner_questions = %q, want %q", t5["owner_questions"], explainQuestions)
		}
		d1 := obj("D-1")
		if d1["decision"] != explainDecision {
			t.Errorf("D-1 decision = %q, want %q", d1["decision"], explainDecision)
		}
		by, _ := d1["decided_by"].(string)
		if !strings.Contains(by, "sf-judge-owner") || !strings.Contains(by, "on origin/main") {
			t.Errorf("D-1 decided_by = %q", by)
		}
		text := factory(t, dir, "state", "D-1")
		if !strings.Contains(text, indented(by)) {
			t.Errorf("the text's decided by differs from --json's %q:\n%s", by, text)
		}
		if _, has := t5["decision"]; has {
			t.Errorf("T-5 carries a decision: %v", t5)
		}
		if _, has := d1["owner_questions"]; has {
			t.Errorf("D-1 carries owner questions: %v", d1)
		}

		js := factory(t, dir, "--json", "status", "--all")
		var rows []map[string]any
		if err := json.Unmarshal([]byte(js), &rows); err != nil {
			t.Fatalf("%v:\n%s", err, js)
		}
		if len(rows) == 0 {
			t.Fatalf("status --json --all lists nothing:\n%s", js)
		}
		for _, r := range rows {
			for _, k := range []string{"owner_questions", "decision", "decided_by"} {
				if _, has := r[k]; has {
					t.Errorf("status --json's %v row carries %q", r["id"], k)
				}
			}
		}
	})
}
