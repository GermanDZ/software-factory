package statustest

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// factory journeys with no product: (T-101): after the line saying none is
// declared, how to declare one, what factory study-design writes and what
// its session spends, read from the adapter at origin/main. The helpers
// here are prefixed hint*.

// hintBase is the adapter the fixture commits on origin/main: no product:,
// judges and forge as clone's, with more after it.
const hintBase = "items_dir: docs/work-items\nbase: origin/main\ntest_globs: [\"*_test.go\"]\norder: [priority, id]\nforge: none\n"

// hintRepo is a clone whose origin/main holds the adapter hintBase+more at
// .claude/factory.yml, and the product files of journeysBase when more
// declares product:.
func hintRepo(t *testing.T, more string) string {
	t.Helper()
	files := map[string]string{"docs/work-items/T-1.md": item("T-1", "pending")}
	if strings.Contains(more, "product:") {
		for p, b := range journeysBase() {
			files[p] = b
		}
	}
	dir := clone(t, files)
	write(t, dir, ".claude/factory.yml", hintBase+more)
	sh(t, dir, "git", "commit", "-qam", "adapter", "--allow-empty")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

// hintRun runs factory journeys with no --config, so the adapter read is
// the base's, and returns stdout; a non-zero exit or stderr fails the test.
func hintRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, append([]string{"--repo", dir, "--offline"}, args...)...)
	cmd.Dir = t.TempDir()
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil || errb.Len() != 0 {
		t.Fatalf("factory %v: %v, stderr %q", args, err, errb.String())
	}
	return out.String()
}

// hintLines are the lines of out after the not-declared line, which must
// come first.
func hintLines(t *testing.T, out string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if lines[0] != "no product directory is declared: the adapter has no product:" {
		t.Fatalf("first line %q, output:\n%s", lines[0], out)
	}
	return lines[1:]
}

// hintFind is the one line of lines holding every one of words.
func hintFind(t *testing.T, lines []string, words ...string) string {
	t.Helper()
	for _, l := range lines {
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(l, w)
		}
		if ok {
			return l
		}
	}
	t.Fatalf("no line holds all of %q:\n%s", words, strings.Join(lines, "\n"))
	return ""
}

// hintCost is the line about what factory study-design spends.
func hintCost(t *testing.T, lines []string) string {
	t.Helper()
	return hintFind(t, lines, "factory study-design", "one Claude session")
}

func TestJourneysHint(t *testing.T) {
	t.Parallel()

	t.Run("T-101 AC-1: with no product: at origin/main, factory journeys exits 0 and after the not-declared line says how to declare one in .claude/factory.yml and that factory study-design writes the personas and journeys onto docs/study-design-<date> for the owner to merge", func(t *testing.T) {
		t.Parallel()
		lines := hintLines(t, hintRun(t, hintRepo(t, ""), "journeys"))
		decl := hintFind(t, lines, "product: {dir: docs/product}", ".claude/factory.yml")
		write := hintFind(t, lines, "factory study-design", "writes the personas and journeys", "docs/study-design-<date>", "the owner merges")
		// The base is named as the owner writes it, never refs/remotes/…;
		// and the definition reaches the session only through read_first.
		if want := "declare one in .claude/factory.yml on origin/main: product: {dir: docs/product}, and name the product definition for the session under read_first: {study-design: [<its files>]}"; decl != want {
			t.Errorf("declare line %q, want %q", decl, want)
		}
		if decl == write {
			t.Errorf("one line does both: %q", decl)
		}
	})

	t.Run("T-101 AC-2: the output names the session's model, effort and cap from the base's adapter: opus, high, $7.00; a models: override; and no cap without session.max_budget_usd", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name, more string
			has        []string
			not        []string
		}{
			{"cap 7", "session: {max_budget_usd: 7}\n", []string{"model opus", "effort high", "capped at $7.00"}, []string{"no cap", "sonnet"}},
			{"sonnet override", "session: {max_budget_usd: 7}\nmodels: {study-design: {model: sonnet}}\n", []string{"model sonnet", "effort high", "capped at $7.00"}, []string{"opus", "no cap"}},
			{"effort override, fractional cap", "session: {max_budget_usd: 2.5}\nmodels: {study-design: {effort: low}}\n", []string{"model opus", "effort low", "capped at $2.50"}, []string{"effort high"}},
			{"no cap", "", []string{"model opus", "effort high", "no cap"}, []string{"capped at $"}},
			{"zero cap", "session: {max_budget_usd: 0}\n", []string{"no cap (session.max_budget_usd is not set above 0)"}, []string{"capped at $"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				line := hintCost(t, hintLines(t, hintRun(t, hintRepo(t, tc.more), "journeys")))
				for _, w := range tc.has {
					if !strings.Contains(line, w) {
						t.Errorf("cost line %q lacks %q", line, w)
					}
				}
				for _, w := range tc.not {
					if strings.Contains(line, w) {
						t.Errorf("cost line %q holds %q", line, w)
					}
				}
			})
		}
	})

	t.Run("T-101 AC-3: journeys --json with no product: keeps declared false, no journeys and walks 0 and adds a hint holding the printed lines; with product: declared neither output carries them", func(t *testing.T) {
		t.Parallel()
		dir := hintRepo(t, "session: {max_budget_usd: 7}\n")
		text := hintLines(t, hintRun(t, dir, "journeys"))
		var got struct {
			Declared *bool             `json:"declared"`
			Journeys []json.RawMessage `json:"journeys"`
			Walks    *int              `json:"walks"`
			Hint     []string          `json:"hint"`
		}
		out := hintRun(t, dir, "journeys", "--json")
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("%v:\n%s", err, out)
		}
		if got.Declared == nil || *got.Declared || got.Journeys == nil || len(got.Journeys) != 0 || got.Walks == nil || *got.Walks != 0 {
			t.Errorf("journeys --json: %s", out)
		}
		if strings.Join(got.Hint, "\n") != strings.Join(text, "\n") || len(text) < 3 {
			t.Errorf("hint %q, text lines %q", got.Hint, text)
		}

		with := hintRepo(t, "session: {max_budget_usd: 7}\nproduct: {dir: docs/product}\n")
		for _, args := range [][]string{{"journeys"}, {"journeys", "--json"}} {
			out := hintRun(t, with, args...)
			for _, w := range []string{"study-design", "product: {dir", "capped at", "hint", "no product directory"} {
				if strings.Contains(out, w) {
					t.Errorf("%v with product: holds %q:\n%s", args, w, out)
				}
			}
		}
	})
}
