package prtest

import (
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// t086ToolBaseline holds how many git processes factory gate, evidence and
// pr started at 9d4a66f, run once each in that order from T-1's worktree
// on shipPRRepo(t, "forge: github\n") with shipGH's fake gh, online
// (T-086).
var t086ToolBaseline = map[string]int{
	"gate":     26,
	"evidence": 26,
	"pr":       34,
}

func TestToolGitStarts(t *testing.T) {
	t.Parallel()
	w, wt, _ := shipPRRepo(t, "forge: github\n")
	env, _, _ := shipGH(t)
	for _, name := range []string{"gate", "evidence", "pr"} {
		t.Run("T-086 AC-2: factory "+name+" T-1 starts at most half the git processes it started at 9d4a66f on the same fixture", func(t *testing.T) {
			out, errs, err, calls := factorytest.GitStarts(t, factorytest.Bin, wt, env, "--repo", w, name, "T-1")
			if err != nil {
				t.Fatalf("factory %s T-1: %v\n%s%s", name, err, out, errs)
			}
			n, was := len(calls), t086ToolBaseline[name]
			t.Logf("factory %s T-1: %d git processes (%d at 9d4a66f):\n%s", name, n, was, strings.Join(calls, "\n"))
			if n > was/2 {
				t.Errorf("factory %s T-1: %d git processes, want at most %d (half of %d at 9d4a66f)", name, n, was/2, was)
			}
		})
	}
}
