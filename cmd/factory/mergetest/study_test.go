package mergetest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/runner"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// studyFake is a fake session for factory study: a walk writes a record;
// the analyst, unless $STUDY_MODE is none, commits a report with the one
// row the fixture's product needs on docs/study-<date>.
const studyFake = `#!/bin/sh
cat > "$STUDY_OUT/in.md"
touch "$STUDY_OUT/ran"
if [ "$(head -n 1 "$STUDY_OUT/in.md")" = "# sf-walk" ]; then
	printf '## What I did\n\nI ran it.\n' > record.md
elif [ "$STUDY_MODE" != none ]; then
	date=$(sed -n 's/^.<date>. is \([0-9-]*\) .*/\1/p' "$STUDY_OUT/in.md" | head -n 1)
	wt="$STUDY_OUT/wt"
	git worktree add -q --no-track -B "docs/study-$date" "$wt" "origin/docs/study-$date" >/dev/null 2>&1
	mkdir -p "$wt/docs/product/studies/$date"
	printf '| Journey | Persona | Expectation |\n|---|---|---|\n| J-01 | owner | E-1 |\n' > "$wt/docs/product/studies/$date/report.md"
	git -C "$wt" add -A && git -C "$wt" -c user.name=a -c user.email=a@b commit -qm report
	git worktree remove --force "$wt"
fi
echo '{"session_id":"s","total_cost_usd":0.1,"num_turns":1,"is_error":false,"result":"ok"}'
`

func TestStudyCommand(t *testing.T) {
	t.Parallel()
	bin := plugBuild(t)
	studyEnv := func(t *testing.T, mode string) (out string, env []string) {
		t.Helper()
		fake := t.TempDir()
		out = t.TempDir()
		if err := testbin.WriteFile(filepath.Join(fake, "claude"), []byte(studyFake), 0o755); err != nil {
			t.Fatal(err)
		}
		return out, plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()), "STUDY_OUT="+out, "STUDY_MODE="+mode)
	}
	studyRepo := func(t *testing.T, product bool) string {
		t.Helper()
		repo := plugRepo(t)
		yml := "forge: none\ntest_globs: [\"*_test.go\"]\njudges: []\nsession: {retries: 1}\ncommands:\n  stage: 'echo run it here'\n  product_data: 'echo data'\n"
		if product {
			yml += "product: {dir: docs/product, repeats: 1}\n"
		}
		plugWrite(t, filepath.Join(repo, ".claude/factory.yml"), yml)
		plugWrite(t, filepath.Join(repo, "docs/product/personas/owner.md"), "---\nid: owner\nname: The owner\n---\n\nRuns the factory.\n")
		plugWrite(t, filepath.Join(repo, "docs/product/journeys/J-01.md"), "---\nid: J-01\ntitle: File an idea\npersonas: [owner]\nseed: empty\nexpectations:\n  - \"E-1 [outcome] an item exists\"\n---\n\nThe task.\n")
		plugGit(t, repo, "add", "-A")
		plugGit(t, repo, "commit", "-qm", "the product")
		plugGit(t, repo, "push", "-q", "origin", "main")
		return repo
	}
	ran := func(out string) bool {
		_, err := os.Stat(filepath.Join(out, "ran"))
		return err == nil
	}

	t.Run("T-080 AC-3: factory study prints the report's path and exits 0, and exits non-zero with the reason when the analyst leaves no report", func(t *testing.T) {
		repo := studyRepo(t, true)
		_, env := studyEnv(t, "report")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study")
		if err != nil {
			t.Fatalf("study: %v\n%s", err, stderr)
		}
		path := strings.TrimSpace(stdout)
		parts := strings.Split(path, "/")
		if len(parts) != 5 || parts[0]+"/"+parts[1]+"/"+parts[2] != "docs/product/studies" || parts[4] != "report.md" {
			t.Fatalf("study printed %q, want the report's path", stdout)
		}
		if got, err := exec.Command("git", "-C", repo, "show", "origin/docs/study-"+parts[3]+":"+path).Output(); err != nil || !strings.Contains(string(got), "| J-01 | owner | E-1 |") {
			t.Errorf("origin's report %q: %v", got, err)
		}

		repo = studyRepo(t, true)
		_, env = studyEnv(t, "none")
		_, stderr, err = plugRun(t, bin, env, "--repo", repo, "--offline", "study")
		if err == nil || !strings.Contains(stderr, "no new report at docs/product/studies/") {
			t.Errorf("study with no report: err %v, stderr:\n%s", err, stderr)
		}

		for _, c := range []struct {
			name    string
			args    []string
			product bool
			want    string
		}{
			{"a stray argument", []string{"J-01"}, true, "usage: factory study"},
			{"no product:", nil, false, runner.ErrNoProduct.Error()},
		} {
			repo := studyRepo(t, c.product)
			out, env := studyEnv(t, "report")
			_, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline", "study"}, c.args...)...)
			if err == nil || !strings.Contains(stderr, c.want) {
				t.Errorf("%s: err %v, want stderr holding %q:\n%s", c.name, err, c.want, stderr)
			}
			if ran(out) {
				t.Errorf("%s: a session started", c.name)
			}
		}
	})

	t.Run("T-080 AC-5: factory study rejects --journey with --analyze and a malformed date with the usage line, starting no session", func(t *testing.T) {
		for _, args := range [][]string{
			{"--journey", "J-01", "--analyze", "2026-11-23"},
			{"--analyze", "23-11-2026"},
			{"--analyze", "2026-11-23", "extra"},
		} {
			repo := studyRepo(t, true)
			out, env := studyEnv(t, "report")
			_, stderr, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--offline", "study"}, args...)...)
			if err == nil || !strings.Contains(stderr, "usage: factory study [--journey J-NN | --analyze YYYY-MM-DD]") {
				t.Errorf("study %q: err %v, stderr:\n%s", args, err, stderr)
			}
			if ran(out) {
				t.Errorf("study %q started a session", args)
			}
		}
		repo := studyRepo(t, true)
		out, env := studyEnv(t, "report")
		stdout, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "study", "--journey", "J-01")
		if err != nil || !strings.HasSuffix(strings.TrimSpace(stdout), "/report.md") || !ran(out) {
			t.Errorf("study --journey J-01: %v, %q\n%s", err, stdout, stderr)
		}
	})
}
