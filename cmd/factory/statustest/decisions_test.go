package statustest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// judgedRepo is a clone whose base holds four decisions: D-1, D-2 and D-3
// each with an owner verdict committed on its own day (accept on
// 2026-11-10, supersede on 2026-11-19, person on 2026-11-25, in that
// commit order but not that id order of titles), and D-4 accepted by the
// owner with no verdict. Every git call carries the date it is given.
func judgedRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up := filepath.Join(root, "o.git")
	dir := filepath.Join(root, "repo")
	run := func(when string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if args[0] == "init" || args[0] == "clone" {
			cmd.Dir = root
		}
		cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+when, "GIT_AUTHOR_DATE="+when,
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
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
	commit := func(when, msg string) {
		t.Helper()
		run(when, "add", "-A")
		run(when, "commit", "-qm", msg)
	}
	const start = "2026-11-01T10:00:00+01:00"
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	write(".claude/factory.yml", "forge: none\ndecisions: docs/decisions\njudges: [owner]\ntest_globs: [\"*_test.go\"]\n")
	dec := func(id, title, status string) string {
		return "# " + id + " — " + title + "\n\n**Date**: 2026-11-01\n\n**status**: " + status + "\n\n**Decision**: something.\n"
	}
	write("docs/decisions/D-1.md", dec("D-1", "Gates are tests", "accepted"))
	write("docs/decisions/D-2.md", dec("D-2", "The base is main", "superseded"))
	write("docs/decisions/D-3.md", dec("D-3", "Deploys wait for a person", "proposed"))
	write("docs/decisions/D-4.md", dec("D-4", "The owner chose this", "accepted"))
	commit(start, "init")
	verdict := func(id, v, when string) {
		t.Helper()
		blob := run(when, "hash-object", "docs/decisions/"+id+".md")
		write("docs/decisions/judgments/"+id+".md", "---\njudge: owner\nverdict: "+v+"\nsha: "+blob+"\n---\n\n## Reasons\n\n- "+v+" because\n\n## Read\n\n- docs/decisions/"+id+".md\n")
		commit(when, "docs("+id+"): owner verdict")
	}
	verdict("D-1", "accept", "2026-11-10T09:00:00+01:00")
	verdict("D-2", "supersede", "2026-11-19T23:30:00+01:00") // late evening: the commit's own day
	verdict("D-3", "person", "2026-11-25T08:00:00+01:00")
	run("2026-11-26T08:00:00+01:00", "push", "-q", "origin", "main")
	return dir
}

func TestDecisions(t *testing.T) {
	t.Parallel()
	dir := judgedRepo(t)
	want := [][]string{
		{"D-3", "2026-11-25", "person", "Deploys wait for a person"},
		{"D-2", "2026-11-19", "supersede", "The base is main"},
		{"D-1", "2026-11-10", "accept", "Gates are tests"},
	}
	fields := func(out string) [][]string {
		var got [][]string
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			if strings.TrimSpace(l) == "" {
				continue
			}
			f := strings.Fields(l)
			if len(f) < 4 {
				t.Fatalf("line %q holds fewer than four fields", l)
			}
			got = append(got, []string{f[0], f[1], f[2], strings.Join(f[3:], " ")})
		}
		return got
	}
	t.Run("T-092 AC-1: factory decisions prints one line per judged decision, newest first, with id, title, verdict and date", func(t *testing.T) {
		t.Parallel()
		out := factory(t, dir, "decisions")
		if got := fields(out); !reflect.DeepEqual(got, want) {
			t.Fatalf("decisions printed\n%s\nwant rows %v", out, want)
		}
		if strings.Contains(out, "D-4") || strings.Contains(out, "owner chose") {
			t.Errorf("D-4 has no owner verdict and is listed:\n%s", out)
		}
	})
	t.Run("T-092 AC-2: --since lists only the decisions judged after the date, none after the last, and refuses a bad date with the usage", func(t *testing.T) {
		t.Parallel()
		out := factory(t, dir, "decisions", "--since", "2026-11-20")
		if got := fields(out); !reflect.DeepEqual(got, want[:1]) {
			t.Fatalf("--since 2026-11-20 printed\n%s\nwant rows %v", out, want[:1])
		}
		// Exclusive: the day itself is not after it.
		out = factory(t, dir, "decisions", "--since", "2026-11-19")
		if got := fields(out); !reflect.DeepEqual(got, want[:1]) {
			t.Fatalf("--since 2026-11-19 printed\n%s\nwant rows %v", out, want[:1])
		}
		out = factory(t, dir, "decisions", "--since", "2026-11-18")
		if got := fields(out); !reflect.DeepEqual(got, want[:2]) {
			t.Fatalf("--since 2026-11-18 printed\n%s\nwant rows %v", out, want[:2])
		}
		out, stderr, code := factorytest.ShipRun(t, "", nil, "--repo", dir, "--offline", "decisions", "--since", "2026-11-30")
		// No row: only the line saying so (BUG-029).
		if code != 0 || out != "no decision judged in the owner's place after 2026-11-30\n" {
			t.Fatalf("--since after every judgment: exit %d, stdout %q, stderr %s", code, out, stderr)
		}
		for _, bad := range []string{"20-11-2026", "yesterday", "2026-11-31"} {
			out, stderr, code := factorytest.ShipRun(t, "", nil, "--repo", dir, "--offline", "decisions", "--since", bad)
			if code == 0 {
				t.Errorf("--since %s exited 0: %s", bad, out)
			}
			if !strings.Contains(stderr, "usage: factory decisions") {
				t.Errorf("--since %s: stderr has no usage:\n%s", bad, stderr)
			}
		}
	})
	t.Run("T-092 AC-3: factory decisions --json prints the same list as objects with id, title, verdict and date", func(t *testing.T) {
		t.Parallel()
		for _, args := range [][]string{{"decisions", "--json"}, {"--json", "decisions"}} {
			out := factory(t, dir, args...)
			var raw []map[string]any
			if err := json.Unmarshal([]byte(out), &raw); err != nil {
				t.Fatalf("%v: not JSON: %v\n%s", args, err, out)
			}
			if len(raw) != len(want) {
				t.Fatalf("%v: %d objects, want %d:\n%s", args, len(raw), len(want), out)
			}
			for i, o := range raw {
				w := map[string]any{"id": want[i][0], "date": want[i][1], "verdict": want[i][2], "title": want[i][3]}
				if !reflect.DeepEqual(o, w) {
					t.Errorf("%v: object %d is %v, want %v", args, i, o, w)
				}
			}
		}
		out := factory(t, dir, "decisions", "--json", "--since", "2026-11-30")
		if strings.TrimSpace(out) != "[]" {
			t.Errorf("--json with none printed %q, want []", out)
		}
	})
}
