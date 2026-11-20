package state

import (
	"os/exec"
	"testing"
)

// TestBookkeeping is the engine's reading of an adapter's bookkeeping paths
// (T-042, D-109) where the binary tests do not reach: a merge whose only
// conflict is a bookkeeping file, and the tests judge's rounds.
func TestBookkeeping(t *testing.T) {
	t.Parallel()
	const bk = "bookkeeping: [docs/progress.md]\n"
	judge := func(r *repo, body string) {
		r.write(testsPath, body)
		r.git("add", testsPath)
		r.git("commit", "-qm", "docs(T-7): tests judged")
	}

	t.Run("a base merge whose only conflict outside items_dir is a bookkeeping path keeps a pass current; with no list it is stale", func(t *testing.T) {
		// The judged commit holds the branch's progress.md, and the base
		// writes another: the rebuilt merge conflicts there and only there.
		r := builtRepo(t)
		r.write("docs/progress.md", "the branch's\n")
		r.commit("docs(T-7): progress")
		judge(r, testsVerdict("pass", r.out("rev-parse", "HEAD")))
		r.git("switch", "-q", "main")
		r.write("docs/progress.md", "main's\n")
		r.write("new.go", "package x\n")
		r.commit("progress and code on main")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "feat/T-7-tested")
		cmd := exec.Command("git", "merge", "-q", "--no-edit", "origin/main")
		cmd.Dir = r.dir
		if err := cmd.Run(); err == nil {
			t.Fatal("docs/progress.md did not conflict")
		}
		r.write("docs/progress.md", "both\n")
		r.git("add", "docs/progress.md")
		r.git("commit", "-q", "--no-edit")
		if s := r.state(r.parsed(bk), "T-7"); s.State != Verified || s.Next != "sf-ship" {
			t.Fatalf("after a merge conflicting only in a bookkeeping path: %+v", s)
		}
		if s := r.state(r.parsed(""), "T-7"); s.State != Built || !hasNote(s, "the tests verdict is stale") {
			t.Fatalf("with no bookkeeping, the same branch: %+v", s)
		}
	})

	t.Run("a fail re-judged after only a bookkeeping commit is the same round", func(t *testing.T) {
		r := builtRepo(t)
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), "x.go:1: wrong"))
		r.write("docs/progress.md", "regenerated\n")
		r.commit("docs(T-7): progress")
		judge(r, testsVerdict("fail", r.out("rev-parse", "HEAD"), "x.go:1: still wrong"))
		if s := r.state(r.parsed(bk+"judge_rounds: 2\n"), "T-7"); s.State != Refuted {
			t.Fatalf("with bookkeeping, two fails over one subject: %+v", s)
		}
		if s := r.state(r.parsed("judge_rounds: 2\n"), "T-7"); s.State != NeedsOwner {
			t.Fatalf("with no bookkeeping, two fails over two subjects: %+v", s)
		}
	})
}
