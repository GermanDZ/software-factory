package sessiontest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// verdictJudgeFake is a fake claude for the tests judge: it writes answer
// as the judge's answer in the worktree it runs in, commits nothing, and
// keeps the head it saw in dir/head.
func verdictJudgeFake(t *testing.T, answer string) string {
	t.Helper()
	dir := t.TempDir()
	plugWrite(t, filepath.Join(dir, "answer.json"), answer)
	script := "#!/bin/sh\ncat > /dev/null\ngit rev-parse HEAD > '" + dir + "/head'\n" +
		"mkdir -p docs/work-items/T-1/judgments\ncp '" + dir + "/answer.json' docs/work-items/T-1/judgments/tests.answer.json\n" +
		`echo '{"session_id":"","total_cost_usd":0.1,"num_turns":2,"is_error":false,"result":"ok"}'` + "\n"
	plugWrite(t, filepath.Join(dir, "claude"), script)
	if err := os.Chmod(filepath.Join(dir, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// verdictGit runs git in dir and returns its output.
func verdictGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

func TestVerdictAfterTheJudge(t *testing.T) {
	t.Parallel()
	const branch = "feat/T-1-a-feature"
	for _, c := range []struct{ name, want, answer string }{
		{"T-112 AC-3: a tests judge session that writes only a pass answer moves a built item to verified, and the branch is pushed after it", "verified", `{"verdict":"pass","body":"## Criteria\n\n| AC | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |","findings":[]}`},
		{"T-112 AC-3: a tests judge session that writes only a fail answer moves a built item to refuted, and the branch is pushed after it", "refuted", `{"verdict":"fail","body":"## Criteria\n\n| AC | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |","findings":[{"severity":"Important","text":"a/one_test.go:1: asserts nothing; assert the output"}]}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := plugRepo(t)
			cfg := filepath.Join(t.TempDir(), "factory.yml")
			plugWrite(t, cfg, "forge: none\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\njudges: [tests]\n")
			fake := verdictJudgeFake(t, c.answer)
			env := plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir()))
			run := func(args ...string) string {
				t.Helper()
				out, errs, err := plugRun(t, bin, env, append([]string{"--repo", repo, "--config", cfg, "--offline"}, args...)...)
				if err != nil {
					t.Fatalf("factory %v: %v\n%s%s", args, err, out, errs)
				}
				return out + errs
			}
			run("claim", "T-1")
			wt := filepath.Join(filepath.Dir(repo), "repo-worktrees", "T-1")
			plugWrite(t, filepath.Join(wt, "a/one_test.go"), "package a\n\n// T-1 AC-1: it works\n")
			plugGit(t, wt, "add", "-A")
			plugGit(t, wt, "commit", "-qm", "work")
			built := strings.TrimSpace(verdictGit(t, wt, "rev-parse", "HEAD"))
			if got := run("state", "T-1"); !strings.Contains(got, "built") {
				t.Fatalf("the fixture's T-1 does not read built:\n%s", got)
			}

			report := run("step", "T-1")

			if got := strings.TrimSpace(readOr(t, filepath.Join(fake, "head"))); got != built {
				t.Fatalf("the judge session saw head %q, want %s", got, built)
			}
			if got := run("state", "T-1"); !strings.Contains(got, c.want) {
				t.Errorf("factory state T-1 after the judge reads, want %s:\n%s", c.want, got)
			}
			head := strings.TrimSpace(verdictGit(t, wt, "rev-parse", "HEAD"))
			if subj := strings.TrimSpace(verdictGit(t, wt, "log", "-1", "--format=%s")); subj != "docs(T-1): tests judged" {
				t.Errorf("the head's subject is %q, want the tool's docs(T-1): tests judged", subj)
			}
			if added := strings.Fields(verdictGit(t, wt, "rev-list", built+"..HEAD")); len(added) != 1 || added[0] != head {
				t.Errorf("the session added commits %v, want only the verdict's %s", added, head)
			}
			if files := strings.TrimSpace(verdictGit(t, wt, "show", "--name-only", "--format=", "HEAD")); files != "docs/work-items/T-1/judgments/tests.md" {
				t.Errorf("the verdict's commit touches %q, want the verdict alone", files)
			}
			if remote := verdictGit(t, repo, "ls-remote", "origin", "refs/heads/"+branch); !strings.HasPrefix(remote, head) {
				t.Errorf("origin's %s is %q, want the verdict's commit %s pushed after the judge", branch, remote, head)
			}
			if _, err := os.Stat(filepath.Join(wt, "docs/work-items/T-1/judgments/tests.answer.json")); !os.IsNotExist(err) {
				t.Errorf("the answer is still in the worktree (%v)", err)
			}
			for _, w := range []string{"tool verdict ok", "tool push ok"} {
				if !strings.Contains(report, w) {
					t.Errorf("factory step's output lacks %q:\n%s", w, report)
				}
			}
		})
	}
}
