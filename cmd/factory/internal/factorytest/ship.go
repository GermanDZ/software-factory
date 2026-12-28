package factorytest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// ShipRun runs factory in-process (Run, T-064) in dir with the extra
// environment and returns stdout, stderr and the exit code.
func ShipRun(t *testing.T, dir string, env []string, args ...string) (string, string, int) {
	t.Helper()
	return Run(ctxOf(t), dir, env, args...)
}

// ShipAncestor reports whether a is an ancestor of b in dir.
func ShipAncestor(dir, a, b string) bool {
	cmd := exec.Command("git", "merge-base", "--is-ancestor", a, b)
	cmd.Dir = dir
	return cmd.Run() == nil
}

// ShipFakeGH is a gh that logs each call's arguments to $GH_LOG, copies
// the --body-file it is given to $GH_BODY, answers pr list with [] until
// pr create has run ($GH_STATE) and with one open pull request after,
// answers repo view with the repository's URL, and exits $GH_API_EXIT
// (default 0) on api, which posts the commit status.
const ShipFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
sub="$1 $2"
for a in "$@"; do
  if [ "$prev" = --body-file ]; then cp "$a" "$GH_BODY"; fi
  prev="$a"
done
case "$sub" in
"pr list") if [ -f "$GH_STATE" ]; then echo '[{"number":7,"url":"https://forge.test/pr/7","isDraft":false}]'; else echo '[]'; fi ;;
"pr create") touch "$GH_STATE"; echo https://forge.test/pr/7 ;;
"repo view") echo https://forge.test/o/r ;;
esac
if [ "$1" = api ]; then exit ${GH_API_EXIT:-0}; fi
`

// ShipPRRepo is a claimed T-1 whose worktree holds a pull request
// template, a passing test naming AC-1 and a passing gate.md from the real
// Factory gate; the base's adapter has the given extra lines.
func ShipPRRepo(t *testing.T, extra string) (w, wt, branch string) {
	t.Helper()
	return ShipPRRepoGate(t, "true", extra)
}

// ShipPRRepoGate is ShipPRRepo with the given gate command; the gate
// "false" is recorded red, any other must pass.
func ShipPRRepoGate(t *testing.T, gate, extra string) (w, wt, branch string) {
	t.Helper()
	return ShipPRRepoFiles(t, gate, extra, nil, nil)
}

// ShipPRRepoFiles is ShipPRRepoGate with files committed and pushed on
// main before the claim (onMain, deleted where the content is ""), and files the branch's work commit
// writes, or deletes where the content is "" (onBranch), all before the
// verdict and the gate.
//
// The fixture is built once per test process for each set of arguments and
// copied into each caller's directory (gitfixture.Built, T-086, D-158).
func ShipPRRepoFiles(t *testing.T, gate, extra string, onMain, onBranch map[string]string) (w, wt, branch string) {
	t.Helper()
	root := gitfixture.Built(t, fixtureKey("ShipPRRepoFiles", []string{gate, extra}, onMain, onBranch), func(tb testing.TB) string {
		w, _, _ := shipPRRepoFiles(tb.(*testing.T), gate, extra, onMain, onBranch)
		return filepath.Dir(w)
	})
	return filepath.Join(root, "w"), filepath.Join(root, "w-worktrees", "T-1"), "feat/T-1-ship-it"
}

// fixtureKey is the gitfixture.Built key of the helper named name: every
// argument that shapes its fixture, the files by name in sorted order.
func fixtureKey(name string, args []string, files ...map[string]string) string {
	var b strings.Builder
	b.WriteString(name)
	for _, a := range args {
		fmt.Fprintf(&b, "\x00%q", a)
	}
	for _, m := range files {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("\x00|")
		for _, k := range keys {
			fmt.Fprintf(&b, "%q=%q;", k, m[k])
		}
	}
	return b.String()
}

// shipPRRepoFiles builds ShipPRRepoFiles' fixture in a directory of t's.
func shipPRRepoFiles(t *testing.T, gate, extra string, onMain, onBranch map[string]string) (w, wt, branch string) {
	t.Helper()
	// Built directly, not through ClaimRepoFiles: ShipPRRepoFiles snapshots
	// the result, and a snapshot of this part too would only add files.
	w = filepath.Join(claimRepoFiles(t, "commands:\n  gate: \""+gate+"\"\n  test: sh {paths}\n"+extra, map[string]string{"T-1.md": ClaimItem("T-1", "Ship it", "pending", "feature")}), "w")
	if len(onMain) > 0 {
		for p, c := range onMain {
			if c == "" {
				ToolsGit(t, w, "rm", "-q", p)
				continue
			}
			ToolsWrite(t, w, p, c, 0o644)
		}
		ToolsGit(t, w, "add", "-A")
		ToolsGit(t, w, "commit", "-qm", "base files")
		ToolsGit(t, w, "push", "-q", "origin", "main")
	}
	if out, errs, err := ToolsRun(Bin, w, "--offline", "claim", "T-1"); err != nil {
		t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
	}
	branch = "feat/T-1-ship-it"
	wt = filepath.Join(filepath.Dir(w), "w-worktrees", "T-1")
	ToolsWrite(t, wt, ".github/pull_request_template.md", "TEMPLATE-MARKER\n", 0o644)
	ToolsWrite(t, wt, "a/one_test.go", "# T-1 AC-1: x\nexit 0\n", 0o644)
	ToolsWrite(t, wt, "docs/work-items/T-1/ship-notes.md", "## Summary\n\nNOTES-MARKER\n\n## Not checked\n\n- the colour of the button\n", 0o644)
	for p, c := range onBranch {
		if c == "" {
			ToolsGit(t, wt, "rm", "-q", p)
			continue
		}
		ToolsWrite(t, wt, p, c, 0o644)
	}
	ToolsGit(t, wt, "add", "-A")
	ToolsGit(t, wt, "commit", "-qm", "work")
	ShipVerdict(t, wt, "pass")
	if out, errs, code := ShipRun(t, w, nil, "--offline", "gate", "T-1"); (code != 0) != (gate == "false") {
		t.Fatalf("factory gate T-1 (%s) exited %d:\n%s%s", gate, code, out, errs)
	}
	return w, wt, branch
}

// ShipVerdict commits T-1's tests verdict, the given result at the
// worktree's head, as the tests judge would (D-017 §1, §6); it returns the
// sha the verdict names.
func ShipVerdict(t *testing.T, wt, verdict string) string {
	t.Helper()
	sha := ClaimGit(wt, "rev-parse", "HEAD")
	ToolsWrite(t, wt, "docs/work-items/T-1/judgments/tests.md", "---\njudge: tests\nverdict: "+verdict+"\nsha: "+sha+"\n---\n\n| Criterion | Test |\n|---|---|\n| AC-1 | a/one_test.go:1 |\n", 0o644)
	ToolsGit(t, wt, "add", "-A")
	ToolsGit(t, wt, "commit", "-qm", "docs(T-1): tests judged")
	return sha
}

// ShipStatusCalls are the gh api calls in the fake gh's log.
func ShipStatusCalls(t *testing.T, logFile string) []string {
	t.Helper()
	var calls []string
	for _, l := range strings.Split(ShipRead(t, logFile), "\n") {
		if strings.HasPrefix(l, "api ") {
			calls = append(calls, l)
		}
	}
	return calls
}

// ShipGH is the environment that puts the fake gh first on PATH, and its
// log, body and state files.
func ShipGH(t *testing.T) (env []string, logFile, bodyFile string) {
	t.Helper()
	d := ToolsPathDir(t, map[string]string{"gh": ShipFakeGH})
	s := t.TempDir()
	logFile, bodyFile = filepath.Join(s, "log"), filepath.Join(s, "body")
	return []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_LOG=" + logFile, "GH_BODY=" + bodyFile, "GH_STATE=" + filepath.Join(s, "state")}, logFile, bodyFile
}

func ShipRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
