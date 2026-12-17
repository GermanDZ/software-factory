package mergetest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mutantsScript is a commands.mutants stand-in: a shell script that logs
// its three arguments ({base}, {max}, {out}) to $SHIP_LOG when set and
// writes each patch, in order, as <out>/00<n>.patch.
func mutantsScript(patches ...string) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n[ -n \"$SHIP_LOG\" ] && echo \"$1 $2\" >> \"$SHIP_LOG\"\n")
	for i, p := range patches {
		fmt.Fprintf(&b, "cat > \"$3/%03d.patch\" <<'EOF'\n%sEOF\n", i+1, p)
	}
	return b.String()
}

// featureTo is a patch that changes the file feature, holding "on", to
// word.
func featureTo(word string) string {
	return "--- a/feature\n+++ b/feature\n@@ -1 +1 @@\n-on\n+" + word + "\n"
}

// deleteHelper is a patch that deletes helper.sh, which a test sourcing
// it needs: a mutant that "does not build" for that test.
const deleteHelper = "diff --git a/helper.sh b/helper.sh\ndeleted file mode 100644\n--- a/helper.sh\n+++ /dev/null\n@@ -1 +0,0 @@\n-true\n"

// mutantsFiles are T-1's files: feature holds "on"; AC-1's test fails on
// any change to it, AC-2's asserts nothing, AC-3's is unnamed.
func mutantsFiles(patches ...string) map[string]string {
	return map[string]string{
		"feature":       "on\n",
		"helper.sh":     "true\n",
		"mutate.sh":     mutantsScript(patches...),
		"a/one_test.go": "# T-1 AC-1\n. ./helper.sh\ngrep -qx on feature\n",
		"b/two_test.go": "# T-1 AC-2\nexit 0\n",
	}
}

const (
	mutantsTest  = "commands:\n  test: sh {paths}\n"
	mutantsBuild = "  test_build: test -f helper.sh || ! grep -q helper.sh {paths}\n"
	mutantsCmd   = "  mutants: sh mutate.sh {base} {max} {out}\n"
)

func TestMutants(t *testing.T) {
	t.Parallel()
	t.Run("T-120 AC-1: with commands.mutants unset, factory evidence prints today's table, with no Mutants column", func(t *testing.T) {
		t.Parallel()
		w, _ := shipEvidenceRepo(t, mutantsTest+mutantsBuild, mutantsFiles(featureTo("off")))
		out, errs, code := shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1 for the unnamed AC-3:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "| Criterion | Test | Result | On base |\n|---|---|---|---|\n") {
			t.Errorf("the header is not today's:\n%s", out)
		}
		for _, want := range []string{
			"| AC-1 one works | `a/one_test.go:1` | pass | red (does not build) |\n",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | green |\n",
			"| AC-3 three | none | none | none |\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks the row %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "Mutants") || strings.Contains(out, "mutant") {
			t.Errorf("evidence names mutants with commands.mutants unset:\n%s", out)
		}
	})

	threeMutants := func(t *testing.T) (out, log, mb string) {
		t.Helper()
		log = filepath.Join(t.TempDir(), "log")
		w, _ := shipEvidenceRepo(t, mutantsTest+mutantsBuild+mutantsCmd,
			mutantsFiles(featureTo("off"), featureTo("no"), featureTo("")))
		mb = claimGit(w, "rev-parse", "origin/main")
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1 for the unnamed AC-3 alone (the column never changes it):\n%s%s", code, out, errs)
		}
		return out, log, mb
	}

	t.Run("T-120 AC-2: with commands.mutants set, a Mutants column reads killed over tried for each criterion, from its tests run against each patch the command wrote against the merge base", func(t *testing.T) {
		t.Parallel()
		out, log, mb := threeMutants(t)
		for _, want := range []string{
			"| Criterion | Test | Result | On base | Mutants |\n|---|---|---|---|---|\n",
			"| AC-1 one works | `a/one_test.go:1` | pass | red (does not build) | 3/3 |\n",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | green | 0/3 |\n",
			"| AC-3 three | none | none | none | none |\n",
			"Mutants runs each criterion's lines against 3 mutants",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		if got, _ := os.ReadFile(log); string(got) != mb+" 10\n" {
			t.Errorf("the mutants command ran with %q, want once with the merge base %s and the default max 10", got, mb)
		}
	})

	t.Run("T-120 AC-3: a criterion whose test asserts nothing of the change reads 0/n, and one whose test fails on every mutant reads n/n", func(t *testing.T) {
		t.Parallel()
		out, _, _ := threeMutants(t)
		if !strings.Contains(out, "| pass | green | 0/3 |\n") || !strings.Contains(out, "| pass | red (does not build) | 3/3 |\n") {
			t.Errorf("the rows do not read 0/3 and 3/3:\n%s", out)
		}
	})

	t.Run("T-120 AC-4: at most mutants_max mutants are tried, a mutant that does not build is not counted, and with no commands.test_build the column does not run", func(t *testing.T) {
		t.Parallel()
		log := filepath.Join(t.TempDir(), "log")
		files := mutantsFiles(deleteHelper, featureTo("off"), featureTo("no"), featureTo("x"), featureTo("y"))
		w, _ := shipEvidenceRepo(t, "mutants_max: 3\n"+mutantsTest+mutantsBuild+mutantsCmd, files)
		out, errs, code := shipRun(t, w, []string{"SHIP_LOG=" + log}, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			// Three of five tried; for AC-1 the first does not build.
			"| AC-1 one works | `a/one_test.go:1` | pass | red (does not build) | 2/2 |\n",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | pass | green | 0/3 |\n",
			"against 3 mutants",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s", want, out)
			}
		}
		if got, _ := os.ReadFile(log); !strings.HasSuffix(string(got), " 3\n") {
			t.Errorf("the mutants command got max %q, want 3", got)
		}
		if !strings.Contains(errs, "5 mutants") {
			t.Errorf("stderr does not say the command wrote 5 mutants and 3 were taken:\n%s", errs)
		}

		w, _ = shipEvidenceRepo(t, mutantsTest+mutantsCmd, files)
		out, errs, _ = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		for _, want := range []string{
			"| AC-1 one works | `a/one_test.go:1` | pass | red (fails or does not build) | not run (no commands.test_build) |\n",
			"| AC-3 three | none | none | none | none |\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence with no test_build lacks %q:\n%s%s", want, out, errs)
			}
		}
	})

	t.Run("a failing head row, a failed command and a patch that does not apply keep the column a report", func(t *testing.T) {
		t.Parallel()
		files := mutantsFiles("--- a/nothing\n+++ b/nothing\n@@ -1 +1 @@\n-a\n+b\n", featureTo("off"))
		files["b/two_test.go"] = "# T-1 AC-2\nexit 1\n"
		w, wt := shipEvidenceRepo(t, mutantsTest+mutantsBuild+mutantsCmd, files)
		status := claimGit(wt, "status", "--porcelain=v1", "--untracked-files=all")
		tmp := t.TempDir()
		out, errs, code := shipRun(t, w, []string{"TMPDIR=" + tmp}, "--offline", "evidence", "T-1")
		if code != 1 {
			t.Errorf("exit %d, want 1:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			"| AC-1 one works | `a/one_test.go:1` | pass | red (does not build) | 1/1 |\n",
			"| AC-2 two \\| pipes | `b/two_test.go:1` | fail | red (fails) | not run (fails on the head) |\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("evidence lacks %q:\n%s%s", want, out, errs)
			}
		}
		if !strings.Contains(errs, "001.patch") {
			t.Errorf("stderr does not name the patch that does not apply:\n%s", errs)
		}
		if after := claimGit(wt, "status", "--porcelain=v1", "--untracked-files=all"); after != status {
			t.Errorf("the item's worktree changed: %q, was %q", after, status)
		}
		if left, _ := os.ReadDir(tmp); len(left) != 0 {
			t.Errorf("the temporary directory still holds %v", left)
		}

		// A test that passes only in the item's worktree (an ignored file
		// it reads) would fail on every mutant: it is not counted.
		files = mutantsFiles(featureTo("off"))
		files[".gitignore"] = "local\n"
		files["b/two_test.go"] = "# T-1 AC-2\ntest -f local\n"
		w, wt = shipEvidenceRepo(t, mutantsTest+mutantsBuild+mutantsCmd, files)
		toolsWrite(t, wt, "local", "x\n", 0o644)
		out, errs, _ = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if !strings.Contains(out, "| AC-2 two \\| pipes | `b/two_test.go:1` | pass | red (fails) | not run (fails in the scratch tree) |\n") ||
			!strings.Contains(out, "| pass | red (does not build) | 1/1 |\n") {
			t.Errorf("a row failing in the scratch tree is counted:\n%s%s", out, errs)
		}

		w, _ = shipEvidenceRepo(t, mutantsTest+mutantsBuild+"  mutants: exit 3\n", mutantsFiles())
		out, errs, _ = shipRun(t, w, nil, "--offline", "evidence", "T-1")
		if !strings.Contains(out, "| pass | red (does not build) | not run (mutants command failed) |\n") {
			t.Errorf("a failed command does not read in the column:\n%s%s", out, errs)
		}
	})
}

func TestMutantsBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-120 AC-6: with commands.mutants set, factory brief <ID> --step judge-tests carries the Mutants column and the command; without it, neither", func(t *testing.T) {
		t.Parallel()
		w, _ := shipEvidenceRepo(t, mutantsTest+mutantsBuild+mutantsCmd, mutantsFiles(featureTo("off")))
		out, errs, code := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "judge-tests")
		if code != 0 {
			t.Fatalf("brief exited %d:\n%s%s", code, out, errs)
		}
		for _, want := range []string{"`Mutants` column", "`sh mutate.sh {base} {max} {out}`"} {
			if !strings.Contains(out, want) {
				t.Errorf("the judge's brief lacks %q:\n%s", want, out)
			}
		}

		w, _ = shipEvidenceRepo(t, mutantsTest+mutantsBuild, mutantsFiles(featureTo("off")))
		out, errs, code = shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "judge-tests")
		if code != 0 || strings.Contains(out, "Mutants") || strings.Contains(out, "mutate.sh") {
			t.Errorf("exit %d; with no commands.mutants the brief names the column:\n%s%s", code, out, errs)
		}
	})
}
