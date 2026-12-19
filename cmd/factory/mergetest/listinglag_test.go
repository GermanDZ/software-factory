package mergetest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lagFakeGH is headFakeGH whose one-command listing (pr list with no
// --head) does not hold the pull request yet, as right after factory pr
// opened it, while the lookup of the branch (--head) answers it.
var lagFakeGH = strings.Replace(headFakeGH,
	`"pr list") cat "$GH_DIR/prlist" ;;`,
	`"pr list") case " $* " in *" --head "*) cat "$GH_DIR/prlist" ;; *) echo '[]' ;; esac ;;`, 1)

func TestMergeReadsAPullRequestTheListingLacks(t *testing.T) {
	t.Parallel()
	t.Run("BUG-048 AC-3: right after factory pr, with a listing that does not hold the pull request yet and a branch lookup that answers it open, merge reads the item shipped and merges it", func(t *testing.T) {
		t.Parallel()
		if lagFakeGH == headFakeGH {
			t.Fatal("the fake's pr list line was not replaced")
		}
		m, dir, _ := headShipped(t)
		d := toolsPathDir(t, map[string]string{"gh": lagFakeGH})
		env := []string{"PATH=" + d + string(os.PathListSeparator) + os.Getenv("PATH"), "GH_DIR=" + dir}
		head := claimGit(m.W, "rev-parse", "origin/"+m.Branch)
		out, errs, code := shipRun(t, m.W, env, "merge", "T-1")
		if strings.Contains(out, "reads verified, not shipped") {
			t.Errorf("merge read the item verified: %q", out)
		}
		if code != 0 || out != "merge: merged pull request #7 of "+m.Branch+"\n" {
			t.Errorf("merge exited %d, printed %q, want the pull request merged (stderr %s)", code, out, errs)
		}
		if got := headMerged(dir); got != head {
			t.Errorf("the forge merged %q, want %s", got, head)
		}
		log := shipRead(t, filepath.Join(dir, "log"))
		if !strings.Contains(log, "--head "+m.Branch) {
			t.Errorf("the forge was not asked for the branch's pull request:\n%s", log)
		}
	})
}
