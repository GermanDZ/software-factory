package claimtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
	"github.com/GermanDZ/software-factory/internal/adapter"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// overruleDecision is a decision file with the status given, whose body
// quotes a second status line that an overrule must leave alone.
func overruleDecision(id, status string) string {
	return "# " + id + " — Use SQLite\n\n**Date**: 2026-12-01\n\n**status**: " + status + "\n\n**Context**: a store is needed.\n\n**Decision**: Use SQLite.\n\nThe template reads:\n\n**status**: proposed\n\n**Supersedes**: nothing.\n"
}

// overruleRepo is a bare origin and a clone (user.name t) whose main holds
// an adapter with a decisions directory, forge none and judges unset (so
// the owner judge runs and a proposed decision is a row), one item and
// D-1 with the status given. It returns the clone and the origin.
func overruleRepo(t *testing.T, d1Status string) (w, origin string) {
	t.Helper()
	root := t.TempDir()
	origin, w = filepath.Join(root, "o.git"), filepath.Join(root, "w")
	gitfixture.Init(t, origin, "--bare", "-b", "main")
	nextidClone(t, origin, w)
	toolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\nforge: none\ntest_globs: [\"*_test.go\"]\n", 0o644)
	toolsWrite(t, w, "docs/work-items/T-1.md", nextidItem("T-1"), 0o644)
	toolsWrite(t, w, "docs/decisions/D-1.md", overruleDecision("D-1", d1Status), 0o644)
	toolsGit(t, w, "add", "-A")
	toolsGit(t, w, "commit", "-qm", "init")
	toolsGit(t, w, "push", "-q", "origin", "main")
	return w, origin
}

// overruleRun is factory --repo w --offline overrule <args>.
func overruleRun(w string, args ...string) (string, string, error) {
	return toolsRun(bin, w, append([]string{"--repo", w, "--offline", "overrule"}, args...)...)
}

// overruleHeads is the origin's branch names.
func overruleHeads(t *testing.T, w string) []string {
	t.Helper()
	var heads []string
	for _, l := range strings.Split(claimGit(w, "ls-remote", "--heads", "origin"), "\n") {
		if _, ref, ok := strings.Cut(l, "\trefs/heads/"); ok {
			heads = append(heads, ref)
		}
	}
	return heads
}

// overruleRows is the ids of factory status --all's rows.
func overruleRows(t *testing.T, w string) map[string]string {
	t.Helper()
	rows := map[string]string{}
	for id, s := range states(t, factory(t, w, "--json", "status", "--all")) {
		rows[id] = s.State
	}
	return rows
}

func TestOverrule(t *testing.T) {
	t.Parallel()
	const call = "Use Postgres, not SQLite."
	const branch = "docs/D-2-overrule-D-1"

	t.Run("T-097 AC-1: factory overrule D-1 pushes docs/D-2-overrule-D-1, one commit on origin/main adding D-2 accepted by the owner via factory overrule, superseding D-1, whose status line alone changes", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		out, errs, err := overruleRun(w, "D-1", call)
		if err != nil {
			t.Fatalf("overrule: %v\nstderr:\n%s", err, errs)
		}
		if first, _, _ := strings.Cut(out, "\n"); first != branch {
			t.Errorf("stdout %q, want the branch %s first", out, branch)
		}
		if heads := overruleHeads(t, w); len(heads) != 2 || heads[0] != branch || heads[1] != "main" {
			t.Fatalf("origin's branches %q, want %s and main", heads, branch)
		}
		toolsGit(t, w, "fetch", "-q", "origin")
		tip := "origin/" + branch
		if n := claimGit(w, "rev-list", "--count", "origin/main.."+tip); n != "1" {
			t.Errorf("%s is %s commits ahead of origin/main, want 1", tip, n)
		}
		if p, m := claimGit(w, "rev-parse", tip+"^"), claimGit(w, "rev-parse", "origin/main"); p != m {
			t.Errorf("%s's parent is %s, want origin/main's tip %s", tip, p, m)
		}
		if names := claimGit(w, "diff", "--name-status", "origin/main", tip); names != "M\tdocs/decisions/D-1.md\nA\tdocs/decisions/D-2.md" {
			t.Errorf("the commit's files:\n%s\nwant D-1 modified and D-2 added", names)
		}
		d2 := claimGit(w, "show", tip+":docs/decisions/D-2.md")
		for _, want := range []string{"**status**: accepted", "**Accepted by**: t (owner), ", ", via factory overrule", "**Decision**: " + call, "**Supersedes**: D-1."} {
			if !strings.Contains(d2, want) {
				t.Errorf("D-2 lacks %q:\n%s", want, d2)
			}
		}
		var changed []string
		for _, l := range strings.Split(claimGit(w, "diff", "-U0", "origin/main", tip, "--", "docs/decisions/D-1.md"), "\n") {
			if (strings.HasPrefix(l, "-") || strings.HasPrefix(l, "+")) && !strings.HasPrefix(l, "---") && !strings.HasPrefix(l, "+++") {
				changed = append(changed, l)
			}
		}
		if len(changed) != 2 || changed[0] != "-**status**: proposed" || changed[1] != "+**status**: superseded" {
			t.Errorf("D-1's changed lines %q, want its first status line alone, proposed to superseded", changed)
		}
		if got := claimGit(w, "show", tip+":docs/decisions/D-1.md"); got != strings.TrimSpace(strings.Replace(overruleDecision("D-1", "proposed"), "**status**: proposed", "**status**: superseded", 1)) {
			t.Errorf("D-1 on the branch:\n%s", got)
		}
	})

	t.Run("T-097 AC-2: once the overrule branch merges, factory status --all lists neither D-1 nor D-2, where before it listed D-1 proposed", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		if rows := overruleRows(t, w); rows["D-1"] != "proposed" {
			t.Fatalf("before the overrule: rows %v, want D-1 proposed", rows)
		}
		if _, errs, err := overruleRun(w, "D-1", call); err != nil {
			t.Fatalf("overrule: %v\n%s", err, errs)
		}
		if rows := overruleRows(t, w); rows["D-1"] != "proposed" {
			t.Errorf("before the merge: rows %v, want D-1 still proposed", rows)
		}
		toolsGit(t, w, "fetch", "-q", "origin")
		toolsGit(t, w, "merge", "-q", "--no-ff", "-m", "Merge "+branch, "origin/"+branch)
		toolsGit(t, w, "push", "-q", "origin", "main")
		rows := overruleRows(t, w)
		if _, ok := rows["D-1"]; ok {
			t.Errorf("after the merge: D-1 is a row (%s)", rows["D-1"])
		}
		if _, ok := rows["D-2"]; ok {
			t.Errorf("after the merge: D-2 is a row (%s)", rows["D-2"])
		}
		if _, ok := rows["T-1"]; !ok {
			t.Errorf("after the merge: rows %v, want T-1 still listed", rows)
		}
	})

	t.Run("T-097 AC-3: factory overrule with no sentence, an unknown decision or a superseded one exits non-zero saying which, and pushes no branch", func(t *testing.T) {
		t.Parallel()
		for _, c := range []struct {
			name, status string
			args         []string
			want         string
		}{
			{"no sentence", "proposed", []string{"D-1"}, "the owner's call"},
			{"a blank sentence", "proposed", []string{"D-1", "   "}, "the owner's call"},
			{"no such decision", "proposed", []string{"D-9", "x"}, "no decision D-9"},
			{"already superseded", "superseded", []string{"D-1", "x"}, "D-1 is already superseded"},
		} {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				w, _ := overruleRepo(t, c.status)
				out, errs, err := overruleRun(w, c.args...)
				if err == nil {
					t.Errorf("overrule %q exited 0:\n%s", c.args, out)
				}
				if !strings.Contains(errs, c.want) {
					t.Errorf("overrule %q: stderr %q, want it to say %q", c.args, errs, c.want)
				}
				if heads := overruleHeads(t, w); len(heads) != 1 || heads[0] != "main" {
					t.Errorf("overrule %q: origin's branches %q, want main alone", c.args, heads)
				}
			})
		}
	})

	t.Run("T-097 AC-4: factory --help names overrule as recording the owner's own call in place of a decision, and factory overrule --help prints its usage", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		out, errs, err := toolsRun(bin, w, "--help")
		if err != nil {
			t.Fatalf("factory --help: %v\n%s", err, errs)
		}
		found := false
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "overrule") && strings.Contains(l, "records the owner's own call in place of a decision") {
				found = true
			}
		}
		if !found || !strings.Contains(out, `overrule <D-n> "<the owner's call>"`) {
			t.Errorf("factory --help names no overrule:\n%s", out)
		}
		for _, f := range []string{"--help", "-h"} {
			out, errs, err = toolsRun(bin, w, "--repo", w, "overrule", f)
			// The usage line first; T-105 adds what it does after it.
			if first, _, _ := strings.Cut(out, "\n"); err != nil || first != `usage: factory overrule <D-n> "<the owner's call>"` {
				t.Errorf("factory overrule %s: %v, stdout %q\n%s", f, err, out, errs)
			}
		}
		if heads := overruleHeads(t, w); len(heads) != 1 {
			t.Errorf("a help request pushed: %q", heads)
		}
	})
	t.Run("T-097: online with forge github, factory overrule opens the branch's pull request through gh and prints its URL after the branch", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		toolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\nforge: github\ntest_globs: [\"*_test.go\"]\n", 0o644)
		toolsGit(t, w, "commit", "-qam", "forge github")
		toolsGit(t, w, "push", "-q", "origin", "main")
		ghLog := filepath.Join(t.TempDir(), "gh.log")
		fake := toolsPathDir(t, map[string]string{"gh": "#!/bin/sh\necho \"$*\" >> " + ghLog + "\ncase \"$1 $2\" in\n\"pr list\") echo '[]' ;;\n\"pr create\") echo https://github.com/o/r/pull/9 ;;\nesac\n"})
		out, errs, code := factorytest.Run(context.Background(), w, []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH")}, "--repo", w, "overrule", "D-1", call)
		if code != 0 || out != branch+"\nhttps://github.com/o/r/pull/9\n" {
			t.Fatalf("overrule: exit %d, stdout %q\n%s", code, out, errs)
		}
		gh, _ := os.ReadFile(ghLog)
		if !strings.Contains(string(gh), "pr create --head "+branch+" --base main --title docs(D-2): overrule D-1 with factory overrule") {
			t.Errorf("gh was called:\n%s", gh)
		}
	})
	t.Run("T-097: when gh fails after the push, factory overrule still prints the branch it pushed and exits non-zero", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		toolsWrite(t, w, adapter.DefaultPath, "items_dir: docs/work-items\nbase: origin/main\ndecisions: docs/decisions\nforge: github\ntest_globs: [\"*_test.go\"]\n", 0o644)
		toolsGit(t, w, "commit", "-qam", "forge github")
		toolsGit(t, w, "push", "-q", "origin", "main")
		fake := toolsPathDir(t, map[string]string{"gh": "#!/bin/sh\necho 'gh: not logged in' >&2\nexit 1\n"})
		out, errs, code := factorytest.Run(context.Background(), w, []string{"PATH=" + fake + string(os.PathListSeparator) + os.Getenv("PATH")}, "--repo", w, "overrule", "D-1", call)
		if code == 0 || out != branch+"\n" || !strings.Contains(errs, "pushed "+branch) {
			t.Errorf("overrule with a failing gh: exit %d, stdout %q, stderr %q; want the branch printed and named", code, out, errs)
		}
	})

	t.Run("T-097: a decision with CRLF line endings keeps its carriage return on the superseded status line", func(t *testing.T) {
		t.Parallel()
		w, _ := overruleRepo(t, "proposed")
		crlf := strings.ReplaceAll(overruleDecision("D-1", "proposed"), "\n", "\r\n")
		toolsWrite(t, w, "docs/decisions/D-1.md", crlf, 0o644)
		toolsGit(t, w, "commit", "-qam", "crlf")
		toolsGit(t, w, "push", "-q", "origin", "main")
		if _, errs, err := overruleRun(w, "D-1", call); err != nil {
			t.Fatalf("overrule: %v\n%s", err, errs)
		}
		toolsGit(t, w, "fetch", "-q", "origin")
		out, _, _ := toolsRun("git", w, "show", "origin/"+branch+":docs/decisions/D-1.md")
		if want := strings.Replace(crlf, "**status**: proposed\r\n", "**status**: superseded\r\n", 1); out != want {
			t.Errorf("D-1 on the branch:\n%q\nwant\n%q", out, want)
		}
	})
}
