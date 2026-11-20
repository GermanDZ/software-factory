package statustest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// stopClone files T-7 on the base and pushes a branch feat/T-7-x that
// claims it (status in-progress) and adds the given files. It returns the
// clone and the item file's blob on the branch.
func stopClone(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	dir := clone(t, map[string]string{"docs/work-items/T-7.md": item("T-7", "pending")})
	sh(t, dir, "git", "switch", "-qc", "feat/T-7-x")
	write(t, dir, "docs/work-items/T-7.md", item("T-7", "in-progress"))
	for p, b := range files {
		write(t, dir, p, b)
	}
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "claim T-7")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "feat/T-7-x")
	return dir, strings.TrimSpace(sh(t, dir, "git", "hash-object", "docs/work-items/T-7.md"))
}

// commitPush writes path in dir, commits and pushes the branch.
func commitPush(t *testing.T, dir, path, body string) {
	t.Helper()
	write(t, dir, path, body)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "edit "+path)
	sh(t, dir, "git", "push", "-q")
}

func stopFile(kind, sha string) string {
	return "---\nkind: " + kind + "\nsha: " + sha + "\n---\n\n" +
		"- AC-1 assumes an Export API that does not exist (api.go:12)\n" +
		"- stopped: building it is out of the item's scope\n" +
		"- rewrite AC-1 to name the Report API instead\n"
}

const stopPath = "docs/work-items/T-7/stop.md"

func t7(t *testing.T, dir string) factorytest.St {
	t.Helper()
	return states(t, factory(t, dir, "--json", "status", "--all"))["T-7"]
}

func hasNote(notes []string, sub string) bool {
	for _, n := range notes {
		if strings.Contains(n, sub) {
			return true
		}
	}
	return false
}

func statusLine(t *testing.T, dir string) string {
	t.Helper()
	return factory(t, dir, "status", "--all")
}

func TestBuildStop(t *testing.T) {
	t.Parallel()
	t.Run("T-070 AC-1: a current spec-mismatch stop on a branch with work reads unready, next sf-revise-item, its findings the notes, in status and status --json", func(t *testing.T) {
		dir, sha := stopClone(t, map[string]string{"main.go": "package main\n"})
		if s := t7(t, dir); s.State != "building" || s.Next != "sf-build" {
			t.Fatalf("without a stop: %+v", s)
		}
		commitPush(t, dir, stopPath, stopFile("spec-mismatch", sha))
		s := t7(t, dir)
		if s.State != "unready" || s.Next != "sf-revise-item" {
			t.Fatalf("with a stop: %+v", s)
		}
		for _, f := range []string{"the build stopped", "AC-1 assumes an Export API that does not exist (api.go:12)", "rewrite AC-1 to name the Report API instead"} {
			if !hasNote(s.Notes, f) {
				t.Fatalf("notes lack %q: %q", f, s.Notes)
			}
		}
		text := statusLine(t, dir)
		var line string
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(l, "T-7 ") {
				line = l
			}
		}
		if !strings.Contains(line, "unready") || !strings.Contains(line, "sf-revise-item") || !strings.Contains(text, "api.go:12") {
			t.Fatalf("status:\n%s", text)
		}
	})
	t.Run("T-070 AC-1: a current spec-mismatch stop on a branch with only a plan reads unready, next sf-revise-item", func(t *testing.T) {
		dir, sha := stopClone(t, map[string]string{"docs/work-items/T-7/plan.md": "# plan\n\n## Owner questions\n\nNone.\n"})
		if s := t7(t, dir); s.State != "planned" || s.Next != "sf-build" {
			t.Fatalf("without a stop: %+v", s)
		}
		commitPush(t, dir, stopPath, stopFile("spec-mismatch", sha))
		if s := t7(t, dir); s.State != "unready" || s.Next != "sf-revise-item" || !hasNote(s.Notes, "api.go:12") {
			t.Fatalf("with a stop: %+v", s)
		}
	})
	t.Run("T-070 AC-2: after a commit that changes the item file the stop is stale: the item reads building, next sf-build, with a note saying the build stop is stale", func(t *testing.T) {
		dir, sha := stopClone(t, map[string]string{"main.go": "package main\n"})
		commitPush(t, dir, stopPath, stopFile("spec-mismatch", sha))
		if s := t7(t, dir); s.State != "unready" {
			t.Fatalf("with a current stop: %+v", s)
		}
		commitPush(t, dir, "docs/work-items/T-7.md", item("T-7", "in-progress")+"\nRewritten.\n")
		s := t7(t, dir)
		if s.State != "building" || s.Next != "sf-build" || !hasNote(s.Notes, "the build stop is stale") {
			t.Fatalf("after the rewrite: %+v", s)
		}
		if hasNote(s.Notes, "api.go:12") {
			t.Fatalf("a stale stop's findings are notes: %q", s.Notes)
		}
	})
	t.Run("T-070 AC-2: a stop of another kind, or one that does not parse, counts as none, with a note naming why", func(t *testing.T) {
		dir, sha := stopClone(t, map[string]string{"main.go": "package main\n"})
		commitPush(t, dir, stopPath, stopFile("needs-access", sha))
		s := t7(t, dir)
		if s.State != "building" || s.Next != "sf-build" || !hasNote(s.Notes, `kind "needs-access" is not spec-mismatch`) {
			t.Fatalf("another kind: %+v", s)
		}
		commitPush(t, dir, stopPath, "---\nkind: [spec-mismatch\nsha: "+sha+"\n---\n\n- x\n")
		s = t7(t, dir)
		if s.State != "building" || s.Next != "sf-build" || !hasNote(s.Notes, "stop.md does not parse") {
			t.Fatalf("unparsable: %+v", s)
		}
	})
}
