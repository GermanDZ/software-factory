package statustest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

const (
	// noteAdapterRun is the adapter origin/main holds in T-100's fixture.
	noteAdapterRun = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\njudges: []\ncommands:\n  test: sh tests/run.sh\n"
	noteAdapterNew = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\nforge: none\njudges: []\ncommands:\n  test: sh tests/new.sh\n"
	adapterNote    = "adapter: read at origin/main; the working copy's .claude/factory.yml differs from it, and that change is not in this brief until it is pushed and merged"
)

// noteRepo is a clone whose origin/main holds adapter (none when empty) and
// T-1, a ready feature.
func noteRepo(t *testing.T, adapter string) string {
	t.Helper()
	_, dir := gitfixture.Copy(t, t.TempDir(), "main", "origin.git", "work")
	if adapter != "" {
		write(t, dir, ".claude/factory.yml", adapter)
	}
	write(t, dir, "docs/work-items/T-1.md", item("T-1", "pending"))
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-qm", "items")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

// briefRun runs factory brief T-1 --step build in dir, offline, with the
// global flags given before the command.
func briefRun(t *testing.T, dir string, global ...string) (stdout, stderr string) {
	t.Helper()
	args := append([]string{"--repo", dir, "--offline"}, global...)
	args = append(args, "brief", "T-1", "--step", "build")
	out, errs, code := factorytest.Run(t.Context(), dir, nil, args...)
	if code != 0 {
		t.Fatalf("factory %v: exit %d\n%s", args, code, errs)
	}
	return out, errs
}

// adapterLines are stderr's lines that start factory: adapter:.
func adapterLines(stderr string) []string {
	var out []string
	for l := range strings.SplitSeq(stderr, "\n") {
		if strings.HasPrefix(l, "factory: adapter:") {
			out = append(out, l)
		}
	}
	return out
}

func TestBriefAdapterNote(t *testing.T) {
	t.Parallel()
	want := []string{"factory: " + adapterNote}

	t.Run("T-100 AC-1: factory brief, with the working copy's adapter edited and not committed, prints the brief from origin/main's adapter, exits 0, and says on stderr which ref it read and that the change is not in the brief; with the two equal it says nothing", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, noteAdapterRun)

		out, errs := briefRun(t, dir)
		if !strings.Contains(out, "sh tests/run.sh") {
			t.Errorf("the brief is not origin/main's adapter's:\n%s", out)
		}
		if got := adapterLines(errs); len(got) != 0 {
			t.Errorf("working copy equal to origin/main: adapter lines %q, want none", got)
		}

		write(t, dir, ".claude/factory.yml", noteAdapterNew)
		out, errs = briefRun(t, dir)
		if !strings.Contains(out, "sh tests/run.sh") || strings.Contains(out, "sh tests/new.sh") {
			t.Errorf("the brief is not origin/main's adapter's:\n%s", out)
		}
		if got := adapterLines(errs); !slices.Equal(got, want) {
			t.Errorf("adapter lines %q, want %q", got, want)
		}

		// A change to a comment alone is a change too: bytes, not the parse.
		write(t, dir, ".claude/factory.yml", noteAdapterRun+"# a comment\n")
		if _, errs = briefRun(t, dir); !slices.Equal(adapterLines(errs), want) {
			t.Errorf("comment-only edit: adapter lines %q, want %q", adapterLines(errs), want)
		}
	})

	t.Run("T-100 AC-1: factory brief says nothing about the adapter when origin/main holds none and it read the checkout's", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, "")
		write(t, dir, ".claude/factory.yml", noteAdapterNew)
		out, errs := briefRun(t, dir)
		if !strings.Contains(out, "sh tests/new.sh") {
			t.Fatalf("the brief did not read the checkout's adapter:\n%s", out)
		}
		if got := adapterLines(errs); len(got) != 0 {
			t.Errorf("adapter lines %q, want none", got)
		}
	})

	t.Run("T-100 AC-1: factory brief names the base's ref when origin/main's adapter names another base holding its own adapter, and says nothing for an unedited checkout of origin/main", func(t *testing.T) {
		t.Parallel()
		mainAdapter := strings.Replace(noteAdapterRun, "base: origin/main", "base: origin/dev", 1)
		dir := noteRepo(t, mainAdapter)
		sh(t, dir, "git", "switch", "-qc", "dev")
		write(t, dir, ".claude/factory.yml", noteAdapterNew)
		sh(t, dir, "git", "commit", "-qam", "dev's adapter")
		sh(t, dir, "git", "push", "-q", "origin", "dev")
		sh(t, dir, "git", "switch", "-q", "main")

		out, errs := briefRun(t, dir)
		if !strings.Contains(out, "sh tests/new.sh") {
			t.Fatalf("the brief is not origin/dev's adapter's:\n%s", out)
		}
		if got := adapterLines(errs); len(got) != 0 {
			t.Errorf("unedited checkout of origin/main: adapter lines %q, want none", got)
		}

		write(t, dir, ".claude/factory.yml", mainAdapter+"# edited\n")
		_, errs = briefRun(t, dir)
		hop := []string{"factory: " + strings.Replace(adapterNote, "origin/main", "origin/dev", 1)}
		if got := adapterLines(errs); !slices.Equal(got, hop) {
			t.Errorf("edited checkout: adapter lines %q, want %q", got, hop)
		}
	})

	t.Run("T-100 AC-1: factory brief says nothing when the working copy differs from origin/main's adapter only in CRLF line endings", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, noteAdapterRun)
		write(t, dir, ".claude/factory.yml", strings.ReplaceAll(noteAdapterRun, "\n", "\r\n"))
		if _, errs := briefRun(t, dir); len(adapterLines(errs)) != 0 {
			t.Errorf("CRLF checkout: adapter lines %q, want none", adapterLines(errs))
		}
	})

	t.Run("T-100 AC-2: factory brief, with the adapter's edit committed on local main and not pushed, prints the same adapter line: it reads origin/main, not the local branch", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, noteAdapterRun)
		write(t, dir, ".claude/factory.yml", noteAdapterNew)
		sh(t, dir, "git", "commit", "-qam", "edit the adapter")
		out, errs := briefRun(t, dir)
		if !strings.Contains(out, "sh tests/run.sh") || strings.Contains(out, "sh tests/new.sh") {
			t.Errorf("the brief is not origin/main's adapter's:\n%s", out)
		}
		if got := adapterLines(errs); !slices.Equal(got, want) {
			t.Errorf("adapter lines %q, want %q", got, want)
		}
	})

	t.Run("T-100 AC-3: factory --json brief lists the sentence in notes; with --config naming the edited file no adapter note is printed or listed", func(t *testing.T) {
		t.Parallel()
		dir := noteRepo(t, noteAdapterRun)
		write(t, dir, ".claude/factory.yml", noteAdapterNew)

		var got struct {
			Brief string   `json:"brief"`
			Notes []string `json:"notes"`
		}
		out, errs := briefRun(t, dir, "--json")
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		if !slices.Contains(got.Notes, adapterNote) {
			t.Errorf("notes %q lack %q", got.Notes, adapterNote)
		}
		if !slices.Equal(adapterLines(errs), want) {
			t.Errorf("adapter lines %q, want %q", adapterLines(errs), want)
		}

		cfg := filepath.Join(dir, ".claude", "factory.yml")
		got.Notes = nil
		out, errs = briefRun(t, dir, "--json", "--config", cfg)
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		if !strings.Contains(got.Brief, "sh tests/new.sh") {
			t.Errorf("--config's adapter is not in the brief:\n%s", got.Brief)
		}
		for _, n := range got.Notes {
			if strings.HasPrefix(n, "adapter:") {
				t.Errorf("--config: note %q listed", n)
			}
		}
		if l := adapterLines(errs); len(l) != 0 {
			t.Errorf("--config: adapter lines %q, want none", l)
		}
	})
}
